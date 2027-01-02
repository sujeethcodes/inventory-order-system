package api

import (
	"net/http"

	"inventory-order-system/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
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
	orderHandler     *handler.OrderHandler
	// middlewareCheck  gin.HandlerFunc
}

func NewServer(db *gorm.DB,
	redisClient *redis.Client,
	jwtSecret string) *Server {

	router := gin.Default()

	authHandler := handler.NewAuthHandler(db)
	branchHandler := handler.NewBranchHandler(db)

	s := &Server{
		router:        router,
		authHandler:   authHandler,
		branchHandler: branchHandler,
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
	// protected.Use(s.middlewareCheck)
	protected.POST("/branches", s.branchHandler.CreateBranch)
	// protected.GET("/branches", s.branchHandler.ListBranches)
	protected.POST("/products", s.productHandler.CreateProduct)
	protected.GET("/products", s.productHandler.ListProducts)
	protected.POST("/inventory", s.inventoryHandler.SetInventory)
	protected.GET("/branches/:id/inventory", s.inventoryHandler.BranchInventory)
	protected.POST("/orders", s.orderHandler.CreateOrder)
	protected.GET("/orders", s.orderHandler.ListOrders)
	protected.GET("/orders/:id", s.orderHandler.GetOrder)
	protected.POST("/orders/:id/cancel", s.orderHandler.CancelOrder)
}
