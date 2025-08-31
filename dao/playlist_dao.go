package dao

import (
	"music-player/models"

	"gorm.io/gorm"
)

type PlaylistDAO struct {
	DB *gorm.DB
}

func NewPlaylistDAO(db *gorm.DB) *PlaylistDAO {
	return &PlaylistDAO{DB: db}
}

func (dao *PlaylistDAO) CreatePlaylist(playlist *models.Playlist) error {
	return dao.DB.Create(playlist).Error
}

func (dao *PlaylistDAO) GetPlaylistByID(id uint) (*models.Playlist, error) {
	var playlist models.Playlist
	err := dao.DB.Preload("Musics").First(&playlist, id).Error // 预加载 Musics
	if err != nil {
		return nil, err
	}
	return &playlist, nil
}

func (dao *PlaylistDAO) GetUserPlaylists(userID uint) ([]models.Playlist, error) {
	var playlists []models.Playlist
	err := dao.DB.Where("user_id = ?", userID).Find(&playlists).Error
	if err != nil {
		return nil, err
	}
	return playlists, nil
}

func (dao *PlaylistDAO) AddMusicToPlaylist(playlist *models.Playlist, music *models.Music) error {
	return dao.DB.Model(playlist).Association("Musics").Append(music)
}

func (dao *PlaylistDAO) RemoveMusicFromPlaylist(playlist *models.Playlist, music *models.Music) error {
	return dao.DB.Model(playlist).Association("Musics").Delete(music)
}

func (dao *PlaylistDAO) DeletePlaylist(id uint) error {
	return dao.DB.Delete(&models.Playlist{}, id).Error
}
