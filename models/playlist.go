package models

import (
	"gorm.io/gorm"
)

type Playlist struct {
	gorm.Model
	Name        string  `gorm:"not null" json:"name"`
	Description string  `json:"description"`
	UserID      uint    `gorm:"not null" json:"user_id"` // 播放列表所属用户
	User        User    `gorm:"foreignKey:UserID"`
	Musics      []Music `gorm:"many2many:playlist_musics;" json:"musics"` // 多对多关系
}
