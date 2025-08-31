package models

import (
	"gorm.io/gorm"
)

type Music struct {
	gorm.Model
	Title    string `gorm:"not null" json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Duration int    `json:"duration"` // 歌曲时长，单位秒
	CoverURL string `json:"cover_url"`
	FileKey  string `gorm:"not null" json:"file_key"` // OSS 中的文件 Key
	FileURL  string `gorm:"-" json:"file_url"`        // 运行时生成，不存入数据库
	UserID   uint   `json:"user_id"`                  // 上传用户ID
	User     User   `gorm:"foreignKey:UserID"`
}
