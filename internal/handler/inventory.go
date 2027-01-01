package handler

import (
	"inventory-order-system/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type InventoryHandler struct {
	db     *gorm.DB
	redis  *redis.Client
	router *gin.Engine
}

func (ivh *InventoryHandler) SetInventory(c *gin.Context) {
	var req struct {
		BranchID  uint `json:"branch_id" binding:"required"`
		ProductID uint `json:"product_id" binding:"required"`
		Quantity  int  `json:"quantity" binding:"gte=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	var branch model.Branch
	var product model.Product

	if ivh.db.First(&branch, req.BranchID).Error != nil ||
		ivh.db.First(&product, req.ProductID).Error != nil {

		fail(c, 404, "branch or product not found")
		return
	}

	var inv model.Inventory
	err := ivh.db.Where("branch_id = ? AND product_id = ?", req.BranchID, req.ProductID).First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		inv = model.Inventory{BranchID: req.BranchID, ProductID: req.ProductID, Quantity: req.Quantity}
		err = ivh.db.Create(&inv).Error
	} else if err == nil {
		err = ivh.db.Model(&inv).Update("quantity", req.Quantity).Error
	}
	if err != nil {
		fail(c, 500, "could not update inventory")
		return
	}
	c.JSON(200, inv)
}

func (ivh *InventoryHandler) BranchInventory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		fail(c, 400, "invalid branch id")
		return
	}
	var rows []model.Inventory
	if err := ivh.db.Where("branch_id = ?", id).Preload("Product").Find(&rows).Error; err != nil {
		fail(c, 500, "could not load inventory")
		return
	}
	c.JSON(200, gin.H{"data": rows})
}
