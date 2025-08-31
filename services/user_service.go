package services

import (
	"errors"
	"music-player/config"
	"music-player/dao"
	"music-player/models"
	"time"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	UserDAO *dao.UserDAO
}

func NewUserService(userDAO *dao.UserDAO) *UserService {
	return &UserService{UserDAO: userDAO}
}

// RegisterUser 注册用户
func (s *UserService) RegisterUser(username, password, email string) (*models.User, error) {
	// 检查用户名是否已存在
	_, err := s.UserDAO.GetUserByUsername(username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err // 其他数据库错误
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &models.User{
		Username: username,
		Password: string(hashedPassword),
		Email:    email,
	}

	err = s.UserDAO.CreateUser(user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}
	return user, nil
}

// LoginUser 用户登录并生成 JWT Token
func (s *UserService) LoginUser(username, password string) (string, error) {
	user, err := s.UserDAO.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("invalid username or password")
		}
		return "", err
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	// 生成 JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // 24小时过期
	})

	tokenString, err := token.SignedString([]byte(config.AppConfig.JWTSecret))
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return tokenString, nil
}

// GetUserProfile 获取用户资料
func (s *UserService) GetUserProfile(userID uint) (*models.User, error) {
	user, err := s.UserDAO.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

// UpdateUserProfile 更新用户资料
func (s *UserService) UpdateUserProfile(userID uint, username, email, avatar string) (*models.User, error) {
	user, err := s.UserDAO.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	user.Username = username
	user.Email = email
	user.Avatar = avatar

	err = s.UserDAO.UpdateUser(user)
	if err != nil {
		return nil, errors.New("failed to update user profile")
	}
	return user, nil
}
