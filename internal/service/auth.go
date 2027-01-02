package service

import (
	"errors"
	"fmt"
	"inventory-order-system/internal/model"
	"inventory-order-system/internal/repository"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	redis      *redis.Client
	router     *gin.Engine
	repository *repository.AuthRepo
	jwtSecret  []byte
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{
		repository: repository.NewAuthRepo(db),
		// jwtSecret: secret,
	}
}

func (as *AuthService) Register(req model.RegisterReq) (model.User, error) {
	fmt.Println("test3", req.Email)
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return model.User{}, err
	}

	user := model.User{
		Name:         req.Name,
		Email:        strings.ToLower(req.Email),
		PasswordHash: string(hash),
		Role:         "admin",
	}

	as.repository.Register(user)

	return user, nil
}

func (as *AuthService) Login(req model.LoginReq) bool {
	success := as.repository.Login(req)
	if !success {
		return false
	}
	return success
}

func (as *AuthService) ValidateToken(tokenString string) (uint, error) {

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {

		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}

		return as.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return 0, errors.New("invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}

	id, ok := claims["sub"].(float64)
	if !ok || id <= 0 {
		return 0, errors.New("invalid user ID")
	}

	return uint(id), nil
}
