package handler

import (
	"inventory-order-system/internal/model"
	"inventory-order-system/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BranchHandler struct {
	redis         *redis.Client
	router        *gin.Engine
	branchService *service.BranchService
}

func NewBranchHandler(db *gorm.DB) *BranchHandler {
	return &BranchHandler{
		branchService: service.NewBranchService(db),
	}
}

func (bh *BranchHandler) CreateBranch(c *gin.Context) {
	var req model.BranchCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}

	b, err := bh.branchService.CreateBranch(req)
	if err != nil {
		fail(c, 409, "branch code already exists or data is invalid")
		return
	}
	c.JSON(201, b)
}

// test auto build

// func (bh *BranchHandler) ListBranches(c *gin.Context) {
// 	var rows []model.Branch
// 	if err := bh.db.Order("id desc").Find(&rows).Error; err != nil {
// 		fail(c, 500, "could not load branches")
// 		return
// 	}
// 	c.JSON(200, gin.H{"data": rows})
// }
