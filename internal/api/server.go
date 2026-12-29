package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"inventory-order-system/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Server struct {
	db        *gorm.DB
	redis     *redis.Client
	jwtSecret []byte
	router    *gin.Engine
}

func NewServer(db *gorm.DB, rdb *redis.Client, secret string) *Server {
	s := &Server{db: db, redis: rdb, jwtSecret: []byte(secret), router: gin.Default()}
	s.routes()
	return s
}

func (s *Server) Run(addr string) error { return s.router.Run(addr) }

func (s *Server) routes() {
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	v1 := s.router.Group("/api/v1")
	v1.POST("/auth/register", s.register)
	v1.POST("/auth/login", s.login)

	protected := v1.Group("/")
	protected.Use(s.authMiddleware())
	protected.POST("/branches", s.createBranch)
	protected.GET("/branches", s.listBranches)
	protected.POST("/products", s.createProduct)
	protected.GET("/products", s.listProducts)
	protected.POST("/inventory", s.setInventory)
	protected.GET("/branches/:id/inventory", s.branchInventory)
	protected.POST("/orders", s.createOrder)
	protected.GET("/orders", s.listOrders)
	protected.GET("/orders/:id", s.getOrder)
	protected.POST("/orders/:id/cancel", s.cancelOrder)
}

func (s *Server) register(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "could not secure password")
		return
	}
	user := model.User{Name: req.Name, Email: strings.ToLower(req.Email), PasswordHash: string(hash), Role: "admin"}
	if err := s.db.Create(&user).Error; err != nil {
		fail(c, 409, "email may already be registered")
		return
	}
	c.JSON(201, gin.H{"id": user.ID, "name": user.Name, "email": user.Email})
}

func (s *Server) login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, err.Error())
		return
	}
	var user model.User
	if err := s.db.Where("email = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
		fail(c, 401, "invalid email or password")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		fail(c, 401, "invalid email or password")
		return
	}
	claims := jwt.MapClaims{"sub": user.ID, "role": user.Role, "exp": time.Now().Add(24 * time.Hour).Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		fail(c, 500, "could not create token")
		return
	}
	c.JSON(200, gin.H{"access_token": signed, "token_type": "Bearer", "expires_in": 86400})
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			fail(c, 401, "missing bearer token")
			c.Abort()
			return
		}
		token, err := jwt.Parse(parts[1], func(t *jwt.Token) (interface{}, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return s.jwtSecret, nil
		})
		if err != nil || !token.Valid {
			fail(c, 401, "invalid or expired token")
			c.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			fail(c, 401, "invalid token claims")
			c.Abort()
			return
		}
		id, ok := claims["sub"].(float64)
		if !ok {
			fail(c, 401, "invalid user")
			c.Abort()
			return
		}
		c.Set("userID", uint(id))
		c.Next()
	}
}

func (s *Server) createBranch(c *gin.Context) {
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
	if err := s.db.Create(&b).Error; err != nil {
		fail(c, 409, "branch code already exists or data is invalid")
		return
	}
	c.JSON(201, b)
}

func (s *Server) listBranches(c *gin.Context) {
	var rows []model.Branch
	if err := s.db.Order("id desc").Find(&rows).Error; err != nil {
		fail(c, 500, "could not load branches")
		return
	}
	c.JSON(200, gin.H{"data": rows})
}

func (s *Server) createProduct(c *gin.Context) {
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
	if err := s.db.Create(&p).Error; err != nil {
		fail(c, 409, "SKU already exists or data is invalid")
		return
	}
	_ = s.redis.Del(c, "products:all").Err()
	c.JSON(201, p)
}

func (s *Server) listProducts(c *gin.Context) {
	ctx := c.Request.Context()
	cached, err := s.redis.Get(ctx, "products:all").Result()
	if err == nil {
		c.Data(200, "application/json; charset=utf-8", []byte(cached))
		return
	}
	var products []model.Product
	if err := s.db.Order("id desc").Find(&products).Error; err != nil {
		fail(c, 500, "could not load products")
		return
	}
	body := gin.H{"data": products}
	if raw, marshalErr := jsonMarshal(body); marshalErr == nil {
		_ = s.redis.Set(ctx, "products:all", raw, 60*time.Second).Err()
	}
	c.JSON(200, body)
}

func (s *Server) setInventory(c *gin.Context) {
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
	if s.db.First(&branch, req.BranchID).Error != nil || s.db.First(&product, req.ProductID).Error != nil {
		fail(c, 404, "branch or product not found")
		return
	}
	var inv model.Inventory
	err := s.db.Where("branch_id = ? AND product_id = ?", req.BranchID, req.ProductID).First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		inv = model.Inventory{BranchID: req.BranchID, ProductID: req.ProductID, Quantity: req.Quantity}
		err = s.db.Create(&inv).Error
	} else if err == nil {
		err = s.db.Model(&inv).Update("quantity", req.Quantity).Error
	}
	if err != nil {
		fail(c, 500, "could not update inventory")
		return
	}
	c.JSON(200, inv)
}

func (s *Server) branchInventory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		fail(c, 400, "invalid branch id")
		return
	}
	var rows []model.Inventory
	if err := s.db.Where("branch_id = ?", id).Preload("Product").Find(&rows).Error; err != nil {
		fail(c, 500, "could not load inventory")
		return
	}
	c.JSON(200, gin.H{"data": rows})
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
