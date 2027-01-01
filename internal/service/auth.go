package service

import (
	"fmt"
	"inventory-order-system/internal/model"
	"inventory-order-system/internal/repository"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	redis      *redis.Client
	router     *gin.Engine
	repository *repository.AuthRepo
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{
		repository: repository.NewAuthRepo(db),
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
