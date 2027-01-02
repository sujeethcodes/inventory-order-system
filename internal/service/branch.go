package service

import (
	"inventory-order-system/internal/model"
	"inventory-order-system/internal/repository"

	"gorm.io/gorm"
)

type BranchService struct {
	repository *repository.BranchRepo
}

func NewBranchService(db *gorm.DB) *BranchService {

	return &BranchService{
		repository: repository.NewBranchRepo(db),
	}

}

func (bs *BranchService) CreateBranch(req model.BranchCreateReq) (model.Branch, error) {

	b, err := bs.repository.CreateBranch(req)
	if err != nil {
		return b, nil
	}
	return b, nil
}
