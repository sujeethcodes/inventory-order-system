package repository

import (
	"inventory-order-system/internal/model"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthRepo struct {
	db        *gorm.DB
	jwtSecret []byte
}

func NewAuthRepo(db *gorm.DB) *AuthRepo {
	return &AuthRepo{
		db: db,
	}
}

func (ar *AuthRepo) Register(user model.User) (model.User, error) {

	if err := ar.db.Create(&user).Error; err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (ar *AuthRepo) Login(req model.LoginReq) bool {
	var user model.User
	if err := ar.db.Where("email = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {

		return false
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return false
	}
	claims := jwt.MapClaims{"sub": user.ID, "role": user.Role, "exp": time.Now().Add(24 * time.Hour).Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	_, err := token.SignedString(ar.jwtSecret)
	if err != nil {
		return false
	}
	return true
}
