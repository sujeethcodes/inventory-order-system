package repository

import (
	"inventory-order-system/internal/model"

	"gorm.io/gorm"
)

type AuthRepo struct {
	db *gorm.DB
}

func NewAuthRepo(db *gorm.DB) *AuthRepo {
	return &AuthRepo{
		db: db,
	}
}

func (ar *AuthRepo) Register(user model.User) (model.User, error) {

	if err := ar.db.Create(&user).Error; err != nil {
		return model.User{}, err
	}

	return user, nil
}
