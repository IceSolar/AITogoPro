package business

import (
	repo "go-tweets/internal/repository/business"
)

// IBusinessService 业务服务接口，后续按需扩展方法
type IBusinessService interface {
}

// businessService 业务服务实现
type businessService struct {
	businessRepo *repo.Repository
}

// NewService 创建业务服务实例
func NewService(businessRepo *repo.Repository) IBusinessService {
	return &businessService{
		businessRepo: businessRepo,
	}
}
