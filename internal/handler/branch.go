package handler

import (
	"inventory-order-system/internal/model"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BranchHandler struct {
	db     *gorm.DB
	redis  *redis.Client
	router *gin.Engine
}

func (bh *BranchHandler) CreateBranch(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Code     string `json:"code" binding:"required"`
		Location string `json:"location"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	b := model.Branch{Name: req.Name, Code: strings.ToUpper(req.Code), Location: req.Location}
	if err := bh.db.Create(&b).Error; err != nil {
		fail(c, 409, "branch code already exists or data is invalid")
		return
	}
	c.JSON(201, b)
}

func (bh *BranchHandler) ListBranches(c *gin.Context) {
	var rows []model.Branch
	if err := bh.db.Order("id desc").Find(&rows).Error; err != nil {
		fail(c, 500, "could not load branches")
		return
	}
	c.JSON(200, gin.H{"data": rows})
}
