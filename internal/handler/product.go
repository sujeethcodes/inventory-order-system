package handler

import (
	"encoding/json"
	"inventory-order-system/internal/model"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ProductHandler struct {
	db        *gorm.DB
	redis     *redis.Client
	jwtSecret []byte
	router    *gin.Engine
}

func (ph *ProductHandler) CreateProduct(c *gin.Context) {
	var req struct {
		SKU         string  `json:"sku" binding:"required"`
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"gte=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	p := model.Product{SKU: strings.ToUpper(req.SKU), Name: req.Name, Description: req.Description, Price: req.Price}
	if err := ph.db.Create(&p).Error; err != nil {
		fail(c, 409, "SKU already exists or data is invalid")
		return
	}
	_ = ph.redis.Del(c, "products:all").Err()
	c.JSON(201, p)
}

func (ph *ProductHandler) ListProducts(c *gin.Context) {
	ctx := c.Request.Context()
	cached, err := ph.redis.Get(ctx, "products:all").Result()
	if err == nil {
		c.Data(200, "application/json; charset=utf-8", []byte(cached))
		return
	}
	var products []model.Product
	if err := ph.db.Order("id desc").Find(&products).Error; err != nil {
		fail(c, 500, "could not load products")
		return
	}
	body := gin.H{"data": products}
	if raw, marshalErr := json.Marshal(body); marshalErr == nil {
		_ = ph.redis.Set(ctx, "products:all", raw, 60*time.Second).Err()
	}
	c.JSON(200, body)
}
