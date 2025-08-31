package dao

import (
	"music-player/models"

	"gorm.io/gorm"
)

type MusicDAO struct {
	DB *gorm.DB
}

func NewMusicDAO(db *gorm.DB) *MusicDAO {
	return &MusicDAO{DB: db}
}

func (dao *MusicDAO) CreateMusic(music *models.Music) error {
	return dao.DB.Create(music).Error
}

func (dao *MusicDAO) GetMusicByID(id uint) (*models.Music, error) {
	var music models.Music
	err := dao.DB.First(&music, id).Error
	if err != nil {
		return nil, err
	}
	return &music, nil
}

func (dao *MusicDAO) GetAllMusics() ([]models.Music, error) {
	var musics []models.Music
	err := dao.DB.Find(&musics).Error
	if err != nil {
		return nil, err
	}
	return musics, nil
}

func (dao *MusicDAO) SearchMusics(query string) ([]models.Music, error) {
	var musics []models.Music
	err := dao.DB.Where("title LIKE ? OR artist LIKE ? OR album LIKE ?", "%"+query+"%", "%"+query+"%", "%"+query+"%").Find(&musics).Error
	if err != nil {
		return nil, err
	}
	return musics, nil
}

func (dao *MusicDAO) DeleteMusic(id uint) error {
	return dao.DB.Delete(&models.Music{}, id).Error
}
