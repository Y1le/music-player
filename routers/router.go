package routers

import (
	"music-player/controllers"
	"music-player/dao"
	"music-player/middlewares"
	"music-player/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.Default()

	// 初始化 DAO
	userDAO := dao.NewUserDAO(db)
	musicDAO := dao.NewMusicDAO(db)
	playlistDAO := dao.NewPlaylistDAO(db)

	// 初始化 Service
	userService := services.NewUserService(userDAO)
	musicService := services.NewMusicService(musicDAO)
	playlistService := services.NewPlaylistService(playlistDAO, musicDAO)

	// 初始化 Controller
	userController := controllers.NewUserController(userService)
	musicController := controllers.NewMusicController(musicService)
	playlistController := controllers.NewPlaylistController(playlistService)

	// 公开路由
	public := router.Group("/api/v1")
	{
		public.POST("/register", userController.Register)
		public.POST("/login", userController.Login)
		public.GET("/musics", musicController.GetAllMusics)
		public.GET("/musics/search", musicController.SearchMusics)
		public.GET("/musics/hot", musicController.GetHotMusics)
		public.GET("/musics/:id", musicController.GetMusic)
	}

	// 需要认证的路由
	authorized := router.Group("/api/v1")
	authorized.Use(middlewares.JWTAuthMiddleware())
	{
		// 用户相关
		authorized.GET("/profile", userController.GetProfile)
		authorized.PUT("/profile", userController.UpdateProfile)

		// 音乐相关
		authorized.POST("/musics", musicController.UploadMusic)
		authorized.DELETE("/musics/:id", musicController.DeleteMusic)

		// 播放列表相关
		authorized.POST("/playlists", playlistController.CreatePlaylist)
		authorized.GET("/playlists", playlistController.GetUserPlaylists)
		authorized.GET("/playlists/:id", playlistController.GetPlaylist)
		authorized.POST("/playlists/:id/add_music", playlistController.AddMusicToPlaylist)
		authorized.DELETE("/playlists/:id/remove_music/:music_id", playlistController.RemoveMusicFromPlaylist)
		authorized.DELETE("/playlists/:id", playlistController.DeletePlaylist)
	}

	return router
}
