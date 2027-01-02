package repository

import (
	"inventory-order-system/internal/model"
	"strings"

	"gorm.io/gorm"
)

type BranchRepo struct {
	db *gorm.DB
}

func NewBranchRepo(db *gorm.DB) *BranchRepo {

	return &BranchRepo{
		db: db,
	}
}

func (br *BranchRepo) CreateBranch(req model.BranchCreateReq) (model.Branch, error) {

	b := model.Branch{Name: req.Name, Code: strings.ToUpper(req.Code), Location: req.Location}
	if err := br.db.Create(&b).Error; err != nil {
		return b, err
	}
	return b, nil
}
