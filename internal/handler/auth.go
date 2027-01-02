package handler

import (
	"fmt"
	"inventory-order-system/internal/model"
	"inventory-order-system/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(db),
	}
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"error": message,
	})
}

func (ah *AuthHandler) Register(c *gin.Context) {
	req := model.RegisterReq{}
	fmt.Println("test 1", req)
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	fmt.Println("test 2", req)

	user, err := ah.authService.Register(req)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}

	c.JSON(201, gin.H{"id": user.ID, "name": user.Name, "email": user.Email})
}

func (ah *AuthHandler) Login(c *gin.Context) {
	req := model.LoginReq{}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	success := ah.authService.Login(req)
	if !success {
		fail(c, 400, "login failed")
		return
	}

	c.JSON(200, gin.H{"access_token": "signed", "token_type": "Bearer", "expires_in": 86400})
}
