package dao

import (
	"music-player/models"

	"gorm.io/gorm"
)

type UserDAO struct {
	DB *gorm.DB
}

func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{DB: db}
}

func (dao *UserDAO) CreateUser(user *models.User) error {
	return dao.DB.Create(user).Error
}

func (dao *UserDAO) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := dao.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (dao *UserDAO) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := dao.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (dao *UserDAO) UpdateUser(user *models.User) error {
	return dao.DB.Save(user).Error
}
