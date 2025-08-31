package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"` // 密码不序列化到 JSON
	Email    string `gorm:"unique" json:"email"`
	Avatar   string `json:"avatar"`
}
