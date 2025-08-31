package services

import (
	"errors"
	"music-player/dao"
	"music-player/models"

	"gorm.io/gorm"
)

type PlaylistService struct {
	PlaylistDAO *dao.PlaylistDAO
	MusicDAO    *dao.MusicDAO // 需要 MusicDAO 来获取音乐信息
}

func NewPlaylistService(playlistDAO *dao.PlaylistDAO, musicDAO *dao.MusicDAO) *PlaylistService {
	return &PlaylistService{PlaylistDAO: playlistDAO, MusicDAO: musicDAO}
}

// CreatePlaylist 创建播放列表
func (s *PlaylistService) CreatePlaylist(userID uint, name, description string) (*models.Playlist, error) {
	playlist := &models.Playlist{
		UserID:      userID,
		Name:        name,
		Description: description,
	}
	err := s.PlaylistDAO.CreatePlaylist(playlist)
	if err != nil {
		return nil, errors.New("failed to create playlist")
	}
	return playlist, nil
}

// GetPlaylist 获取播放列表详情
func (s *PlaylistService) GetPlaylist(playlistID uint) (*models.Playlist, error) {
	playlist, err := s.PlaylistDAO.GetPlaylistByID(playlistID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("playlist not found")
		}
		return nil, err
	}
	return playlist, nil
}

// GetUserPlaylists 获取用户的所有播放列表
func (s *PlaylistService) GetUserPlaylists(userID uint) ([]models.Playlist, error) {
	playlists, err := s.PlaylistDAO.GetUserPlaylists(userID)
	if err != nil {
		return nil, err
	}
	return playlists, nil
}

// AddMusicToPlaylist 添加音乐到播放列表
func (s *PlaylistService) AddMusicToPlaylist(playlistID, musicID uint) error {
	playlist, err := s.PlaylistDAO.GetPlaylistByID(playlistID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("playlist not found")
		}
		return err
	}

	music, err := s.MusicDAO.GetMusicByID(musicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("music not found")
		}
		return err
	}

	// 检查是否已存在
	for _, m := range playlist.Musics {
		if m.ID == musicID {
			return errors.New("music already in playlist")
		}
	}

	return s.PlaylistDAO.AddMusicToPlaylist(playlist, music)
}

// RemoveMusicFromPlaylist 从播放列表移除音乐
func (s *PlaylistService) RemoveMusicFromPlaylist(playlistID, musicID uint) error {
	playlist, err := s.PlaylistDAO.GetPlaylistByID(playlistID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("playlist not found")
		}
		return err
	}

	music, err := s.MusicDAO.GetMusicByID(musicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("music not found")
		}
		return err
	}

	return s.PlaylistDAO.RemoveMusicFromPlaylist(playlist, music)
}

// DeletePlaylist 删除播放列表
func (s *PlaylistService) DeletePlaylist(playlistID uint) error {
	err := s.PlaylistDAO.DeletePlaylist(playlistID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("playlist not found")
		}
		return errors.New("failed to delete playlist")
	}
	return nil
}
