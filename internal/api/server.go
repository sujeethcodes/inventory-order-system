package api

import (
	"net/http"

	"inventory-order-system/internal/model"

	"inventory-order-system/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Server struct {
	db               *gorm.DB
	redis            *redis.Client
	jwtSecret        []byte
	router           *gin.Engine
	authHandler      *handler.AuthHandler
	productHandler   *handler.ProductHandler
	branchHandler    *handler.BranchHandler
	inventoryHandler *handler.InventoryHandler
}

func NewServer(db *gorm.DB,
	redisClient *redis.Client,
	jwtSecret string) *Server {

	router := gin.Default()

	authHandler := handler.NewAuthHandler(db)

	s := &Server{
		router:      router,
		authHandler: authHandler,
	}

	s.routes()

	return s
}

func (s *Server) Run(addr string) error { return s.router.Run(addr) }

func (s *Server) routes() {
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	v1 := s.router.Group("/api/v1")
	v1.POST("/auth/register", s.authHandler.Register)
	v1.POST("/auth/login", s.authHandler.Login)

	protected := v1.Group("/")
	protected.Use(s.authHandler.AuthMiddleware())
	protected.POST("/branches", s.branchHandler.CreateBranch)
	protected.GET("/branches", s.branchHandler.ListBranches)
	protected.POST("/products", s.productHandler.CreateProduct)
	protected.GET("/products", s.productHandler.ListProducts)
	protected.POST("/inventory", s.inventoryHandler.SetInventory)
	protected.GET("/branches/:id/inventory", s.inventoryHandler.BranchInventory)
	protected.POST("/orders", s.createOrder)
	protected.GET("/orders", s.listOrders)
	protected.GET("/orders/:id", s.getOrder)
	protected.POST("/orders/:id/cancel", s.cancelOrder)
}

func (s *Server) createOrder(c *gin.Context) {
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
	err := s.db.Transaction(func(tx *gorm.DB) error {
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
	_ = s.redis.LPush(c.Request.Context(), "notifications", "Order "+created.OrderNumber+" created").Err()
	c.JSON(201, created)
}

func (s *Server) listOrders(c *gin.Context) {
	var orders []model.Order
	if err := s.db.Preload("Items").Order("id desc").Limit(100).Find(&orders).Error; err != nil {
		fail(c, 500, "could not load orders")
		return
	}
	c.JSON(200, gin.H{"data": orders})
}

func (s *Server) getOrder(c *gin.Context) {
	var order model.Order
	if err := s.db.Preload("Items").First(&order, c.Param("id")).Error; err != nil {
		fail(c, 404, "order not found")
		return
	}
	c.JSON(200, order)
}

func (s *Server) cancelOrder(c *gin.Context) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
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

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

var _ = uuid.New
