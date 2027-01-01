package handler

import (
	"inventory-order-system/internal/model"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db        *gorm.DB
	redis     *redis.Client
	jwtSecret []byte
	router    *gin.Engine
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{
		db: db,
	}
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"error": message,
	})
}

func (ah *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "could not secure password")
		return
	}
	user := model.User{Name: req.Name, Email: strings.ToLower(req.Email), PasswordHash: string(hash), Role: "admin"}
	if err := ah.db.Create(&user).Error; err != nil {
		fail(c, 409, "email may already be registered")
		return
	}
	c.JSON(201, gin.H{"id": user.ID, "name": user.Name, "email": user.Email})
}

func (ah *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	var user model.User
	if err := ah.db.Where("email = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
		fail(c, 401, "invalid email or password")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		fail(c, 401, "invalid email or password")
		return
	}
	claims := jwt.MapClaims{"sub": user.ID, "role": user.Role, "exp": time.Now().Add(24 * time.Hour).Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(ah.jwtSecret)
	if err != nil {
		fail(c, 500, "could not create token")
		return
	}
	c.JSON(200, gin.H{"access_token": signed, "token_type": "Bearer", "expires_in": 86400})
}

func (ah *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			fail(c, 401, "missing bearer token")
			c.Abort()
			return
		}
		token, err := jwt.Parse(parts[1], func(t *jwt.Token) (interface{}, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return ah.jwtSecret, nil
		})
		if err != nil || !token.Valid {
			fail(c, 401, "invalid or expired token")
			c.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			fail(c, 401, "invalid token claims")
			c.Abort()
			return
		}
		id, ok := claims["sub"].(float64)
		if !ok {
			fail(c, 401, "invalid user")
			c.Abort()
			return
		}
		c.Set("userID", uint(id))
		c.Next()
	}
}
