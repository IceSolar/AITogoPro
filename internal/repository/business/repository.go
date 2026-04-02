package business

import (
	"go-tweets/pkg/internalgorm"

	"gorm.io/gorm"
)

// Repository 业务数据访问层，持有多个数据库连接
type Repository struct {
	defaultDB *gorm.DB
	orderDB   *gorm.DB
}

// NewRepository 从 DBMap 创建业务仓库
func NewRepository(dbMap internalgorm.DBMap) *Repository {
	return &Repository{
		defaultDB: dbMap["default"],
		orderDB:   dbMap["order"],
	}
}

// DefaultDB 获取默认数据库连接
func (r *Repository) DefaultDB() *gorm.DB {
	return r.defaultDB
}

// OrderDB 获取订单数据库连接
func (r *Repository) OrderDB() *gorm.DB {
	return r.orderDB
}
