package controllers

import (
	"music-player/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MusicController struct {
	MusicService *services.MusicService
}

func NewMusicController(musicService *services.MusicService) *MusicController {
	return &MusicController{MusicService: musicService}
}

// UploadMusic 处理音乐上传请求
func (c *MusicController) UploadMusic(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	title := ctx.PostForm("title")
	artist := ctx.PostForm("artist")
	album := ctx.PostForm("album")
	durationStr := ctx.PostForm("duration")
	coverURL := ctx.PostForm("cover_url")

	file, err := ctx.FormFile("music_file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Missing music file"})
		return
	}

	duration, err := strconv.Atoi(durationStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid duration format"})
		return
	}

	music, err := c.MusicService.UploadMusic(userID.(uint), title, artist, album, duration, coverURL, file)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "Music uploaded successfully", "music": music})
}

// GetMusic 获取单首音乐详情
func (c *MusicController) GetMusic(ctx *gin.Context) {
	musicIDStr := ctx.Param("id")
	musicID, err := strconv.ParseUint(musicIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid music ID"})
		return
	}

	music, err := c.MusicService.GetMusic(uint(musicID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 记录播放次数
	go c.MusicService.RecordPlayCount(uint(musicID))

	ctx.JSON(http.StatusOK, gin.H{"music": music})
}

// GetAllMusics 获取所有音乐列表
func (c *MusicController) GetAllMusics(ctx *gin.Context) {
	musics, err := c.MusicService.GetAllMusics()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"musics": musics})
}

// SearchMusics 搜索音乐
func (c *MusicController) SearchMusics(ctx *gin.Context) {
	query := ctx.Query("q")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Search query cannot be empty"})
		return
	}

	musics, err := c.MusicService.SearchMusics(query)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"musics": musics})
}

// DeleteMusic 删除音乐
func (c *MusicController) DeleteMusic(ctx *gin.Context) {
	musicIDStr := ctx.Param("id")
	musicID, err := strconv.ParseUint(musicIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid music ID"})
		return
	}

	err = c.MusicService.DeleteMusic(uint(musicID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Music deleted successfully"})
}

// GetHotMusics 获取热门音乐
func (c *MusicController) GetHotMusics(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter"})
		return
	}

	hotMusics, err := c.MusicService.GetHotMusics(limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"hot_musics": hotMusics})
}
