package database

import (
	"context"
	"time"

	"inventory-order-system/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Context() context.Context {
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
	return ctx
}

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	if err := db.AutoMigrate(
		&model.User{},
		&model.Branch{},
		&model.Product{},
		&model.Inventory{},
		&model.Order{},
		&model.OrderItem{},
	); err != nil {
		return nil, err
	}
	return db, nil
}

func ConnectRedis(addr, password string, dbIndex int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: addr, Password: password, DB: dbIndex,
		DialTimeout: 5 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second,
	})
}
