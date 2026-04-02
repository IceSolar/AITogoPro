package business

import (
	"time"
)

// BaseModel GORM 基础模型，所有业务表继承
type BaseModel struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
