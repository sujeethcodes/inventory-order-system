package handler

import (
	"inventory-order-system/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderHandler struct {
	db     *gorm.DB
	redis  *redis.Client
	router *gin.Engine
}

func (oh *OrderHandler) CreateOrder(c *gin.Context) {
	var req struct {
		BranchID uint `json:"branch_id" binding:"required"`
		Items    []struct {
			ProductID uint `json:"product_id" binding:"required"`
			Quantity  int  `json:"quantity" binding:"required,gt=0"`
		} `json:"items" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	userID := c.GetUint("userID")
	var created model.Order
	err := oh.db.Transaction(func(tx *gorm.DB) error {
		var branch model.Branch
		if err := tx.First(&branch, req.BranchID).Error; err != nil {
			return err
		}
		order := model.Order{OrderNumber: model.NewOrderNumber(), UserID: userID, BranchID: req.BranchID, Status: "confirmed"}
		for _, item := range req.Items {
			var inv model.Inventory
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("branch_id = ? AND product_id = ?", req.BranchID, item.ProductID).First(&inv).Error
			if err != nil {
				return err
			}
			if inv.Quantity < item.Quantity {
				return gorm.ErrInvalidData
			}
			var product model.Product
			if err := tx.First(&product, item.ProductID).Error; err != nil {
				return err
			}
			inv.Quantity -= item.Quantity
			if err := tx.Save(&inv).Error; err != nil {
				return err
			}
			order.TotalAmount += product.Price * float64(item.Quantity)
			order.Items = append(order.Items, model.OrderItem{ProductID: item.ProductID, Quantity: item.Quantity, UnitPrice: product.Price})
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		created = order
		return nil
	})
	if err != nil {
		if err == gorm.ErrInvalidData {
			fail(c, 409, "insufficient stock")
			return
		}
		if err == gorm.ErrRecordNotFound {
			fail(c, 404, "branch, product or inventory not found")
			return
		}
		fail(c, 500, "could not create order")
		return
	}
	_ = oh.redis.LPush(c.Request.Context(), "notifications", "Order "+created.OrderNumber+" created").Err()
	c.JSON(201, created)
}

func (oh *OrderHandler) ListOrders(c *gin.Context) {
	var orders []model.Order
	if err := oh.db.Preload("Items").Order("id desc").Limit(100).Find(&orders).Error; err != nil {
		fail(c, 500, "could not load orders")
		return
	}
	c.JSON(200, gin.H{"data": orders})
}

func (oh *OrderHandler) GetOrder(c *gin.Context) {
	var order model.Order
	if err := oh.db.Preload("Items").First(&order, c.Param("id")).Error; err != nil {
		fail(c, 404, "order not found")
		return
	}
	c.JSON(200, order)
}

func (oh *OrderHandler) CancelOrder(c *gin.Context) {
	err := oh.db.Transaction(func(tx *gorm.DB) error {
		var order model.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&order, c.Param("id")).Error; err != nil {
			return err
		}
		if order.Status != "confirmed" {
			return gorm.ErrInvalidTransaction
		}
		for _, item := range order.Items {
			var inv model.Inventory
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("branch_id = ? AND product_id = ?", order.BranchID, item.ProductID).First(&inv).Error; err != nil {
				return err
			}
			inv.Quantity += item.Quantity
			if err := tx.Save(&inv).Error; err != nil {
				return err
			}
		}
		order.Status = "cancelled"
		return tx.Save(&order).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			fail(c, 404, "order not found")
			return
		}
		if err == gorm.ErrInvalidTransaction {
			fail(c, 409, "order cannot be cancelled in its current state")
			return
		}
		fail(c, 500, "could not cancel order")
		return
	}
	c.JSON(200, gin.H{"message": "order cancelled and stock restored"})
}
