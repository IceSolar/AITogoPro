package member

import "time"

type Member struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Cellphone string    `gorm:"column:cellphone" json:"cellphone"`
	Name      string    `gorm:"column:name" json:"name"`
	Alias     string    `gorm:"column:alias" json:"alias"`
	Enabled   int       `gorm:"column:enabled" json:"enabled"`
	Destroy   int       `gorm:"column:destroy" json:"destroy"`
	Remark    string    `gorm:"column:remark" json:"remark"`
	UserName  string    `gorm:"column:user_name" json:"user_name"`
	Password  string    `gorm:"column:password" json:"-"`
	Email     string    `gorm:"column:email" json:"email"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Member) TableName() string { return "member" }
