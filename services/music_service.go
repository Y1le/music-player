package services

import (
	"errors"
	"mime/multipart"
	"music-player/dao"
	"music-player/models"
	"music-player/utils"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type MusicService struct {
	MusicDAO *dao.MusicDAO
}

func NewMusicService(musicDAO *dao.MusicDAO) *MusicService {
	return &MusicService{MusicDAO: musicDAO}
}

// UploadMusic 上传音乐文件并保存到数据库
func (s *MusicService) UploadMusic(userID uint, title, artist, album string, duration int, coverURL string, file *multipart.FileHeader) (*models.Music, error) {
	fileKey, err := utils.UploadFile(file)
	if err != nil {
		return nil, err
	}

	music := &models.Music{
		UserID:   userID,
		Title:    title,
		Artist:   artist,
		Album:    album,
		Duration: duration,
		CoverURL: coverURL,
		FileKey:  fileKey,
	}

	err = s.MusicDAO.CreateMusic(music)
	if err != nil {
		// 如果数据库保存失败，尝试删除 OSS 上的文件
		_ = utils.DeleteFile(fileKey)
		return nil, errors.New("failed to save music to database")
	}
	return music, nil
}

// GetMusic 获取单首音乐信息，并生成播放 URL
func (s *MusicService) GetMusic(musicID uint) (*models.Music, error) {
	music, err := s.MusicDAO.GetMusicByID(musicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("music not found")
		}
		return nil, err
	}

	// 生成签名 URL
	signedURL, err := utils.GetSignedURL(music.FileKey)
	if err != nil {
		return nil, errors.New("failed to get music playback URL")
	}
	music.FileURL = signedURL

	return music, nil
}

// GetAllMusics 获取所有音乐列表
func (s *MusicService) GetAllMusics() ([]models.Music, error) {
	musics, err := s.MusicDAO.GetAllMusics()
	if err != nil {
		return nil, err
	}

	// 为每首音乐生成播放 URL
	for i := range musics {
		signedURL, urlErr := utils.GetSignedURL(musics[i].FileKey)
		if urlErr != nil {
			// 记录错误，但不阻止其他音乐的返回
			continue
		}
		musics[i].FileURL = signedURL
	}
	return musics, nil
}

// SearchMusics 搜索音乐
func (s *MusicService) SearchMusics(query string) ([]models.Music, error) {
	musics, err := s.MusicDAO.SearchMusics(query)
	if err != nil {
		return nil, err
	}

	// 为每首音乐生成播放 URL
	for i := range musics {
		signedURL, urlErr := utils.GetSignedURL(musics[i].FileKey)
		if urlErr != nil {
			continue
		}
		musics[i].FileURL = signedURL
	}
	return musics, nil
}

// DeleteMusic 删除音乐（同时删除 OSS 文件）
func (s *MusicService) DeleteMusic(musicID uint) error {
	music, err := s.MusicDAO.GetMusicByID(musicID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("music not found")
		}
		return err
	}

	// 先删除数据库记录
	err = s.MusicDAO.DeleteMusic(musicID)
	if err != nil {
		return errors.New("failed to delete music from database")
	}

	// 再删除 OSS 文件
	err = utils.DeleteFile(music.FileKey)
	if err != nil {
		// 记录错误，但数据库已删除，无法回滚
		return errors.New("failed to delete music file from OSS, but database record removed")
	}
	return nil
}

// RecordPlayCount 记录音乐播放次数（使用 Redis 有序集合）
func (s *MusicService) RecordPlayCount(musicID uint) error {
	key := "music:play_counts"
	score := float64(time.Now().UnixNano()) // 可以用时间戳作为分数，也可以用实际播放次数
	member := strconv.FormatUint(uint64(musicID), 10)
	return utils.ZAdd(key, score, member)
}

// GetHotMusics 获取热门音乐（根据播放次数）
func (s *MusicService) GetHotMusics(limit int64) ([]models.Music, error) {
	key := "music:play_counts"
	musicIDsStr, err := utils.ZRevRange(key, 0, limit-1)
	if err != nil {
		return nil, err
	}

	var hotMusics []models.Music
	for _, idStr := range musicIDsStr {
		id, parseErr := strconv.ParseUint(idStr, 10, 64)
		if parseErr != nil {
			continue
		}
		music, getErr := s.GetMusic(uint(id)) // 调用 GetMusic 获取完整信息和 URL
		if getErr != nil {
			continue
		}
		hotMusics = append(hotMusics, *music)
	}
	return hotMusics, nil
}
