package controllers

import (
	"music-player/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PlaylistController struct {
	PlaylistService *services.PlaylistService
}

func NewPlaylistController(playlistService *services.PlaylistService) *PlaylistController {
	return &PlaylistController{PlaylistService: playlistService}
}

// CreatePlaylist 创建播放列表
func (c *PlaylistController) CreatePlaylist(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	playlist, err := c.PlaylistService.CreatePlaylist(userID.(uint), req.Name, req.Description)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "Playlist created successfully", "playlist": playlist})
}

// GetPlaylist 获取播放列表详情
func (c *PlaylistController) GetPlaylist(ctx *gin.Context) {
	playlistIDStr := ctx.Param("id")
	playlistID, err := strconv.ParseUint(playlistIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid playlist ID"})
		return
	}

	playlist, err := c.PlaylistService.GetPlaylist(uint(playlistID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"playlist": playlist})
}

// GetUserPlaylists 获取当前用户的所有播放列表
func (c *PlaylistController) GetUserPlaylists(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	playlists, err := c.PlaylistService.GetUserPlaylists(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"playlists": playlists})
}

// AddMusicToPlaylist 添加音乐到播放列表
func (c *PlaylistController) AddMusicToPlaylist(ctx *gin.Context) {
	playlistIDStr := ctx.Param("id")
	playlistID, err := strconv.ParseUint(playlistIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid playlist ID"})
		return
	}

	var req struct {
		MusicID uint `json:"music_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.PlaylistService.AddMusicToPlaylist(uint(playlistID), req.MusicID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Music added to playlist successfully"})
}

// RemoveMusicFromPlaylist 从播放列表移除音乐
func (c *PlaylistController) RemoveMusicFromPlaylist(ctx *gin.Context) {
	playlistIDStr := ctx.Param("id")
	playlistID, err := strconv.ParseUint(playlistIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid playlist ID"})
		return
	}

	musicIDStr := ctx.Param("music_id")
	musicID, err := strconv.ParseUint(musicIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid music ID"})
		return
	}

	err = c.PlaylistService.RemoveMusicFromPlaylist(uint(playlistID), uint(musicID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Music removed from playlist successfully"})
}

// DeletePlaylist 删除播放列表
func (c *PlaylistController) DeletePlaylist(ctx *gin.Context) {
	playlistIDStr := ctx.Param("id")
	playlistID, err := strconv.ParseUint(playlistIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid playlist ID"})
		return
	}

	err = c.PlaylistService.DeletePlaylist(uint(playlistID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Playlist deleted successfully"})
}
