package main

import (
	"fmt"
	"log"
	"music-player/config"
	"music-player/models"
	"music-player/routers"
	"music-player/utils"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func initDB() {
	dsn := config.AppConfig.DBUser + ":" + config.AppConfig.DBPassword + "@tcp(" + config.AppConfig.DBHost + ":" + config.AppConfig.DBPort + ")/" + config.AppConfig.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 自动迁移数据库表结构
	err = DB.AutoMigrate(&models.User{}, &models.Music{}, &models.Playlist{})
	if err != nil {
		log.Fatalf("Failed to auto migrate database: %v", err)
	}

	log.Println("Database connected and auto migrated successfully.")
}

func main() {
	// 1. 加载配置
	config.LoadConfig()

	// 2. 初始化数据库
	initDB()

	// 3. 初始化 OSS
	utils.InitOSS()

	// 4. 初始化 Redis
	utils.InitRedis()

	// 5. 设置 Gin 路由
	router := routers.SetupRouter(DB)

	// 6. 启动服务器
	addr := fmt.Sprintf(":%s", config.AppConfig.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
