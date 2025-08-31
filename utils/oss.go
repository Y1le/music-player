package utils

import (
	"fmt"
	"log"
	"mime/multipart"
	"music-player/config"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

var OSSClient *oss.Client
var OSSBucket *oss.Bucket

func InitOSS() {
	var err error
	OSSClient, err = oss.New(config.AppConfig.OSSEndpoint, config.AppConfig.OSSAccessKeyID, config.AppConfig.OSSAccessKeySecret)
	if err != nil {
		log.Fatalf("Failed to create OSS client: %v", err)
	}

	OSSBucket, err = OSSClient.Bucket(config.AppConfig.OSSBucketName)
	if err != nil {
		log.Fatalf("Failed to get OSS bucket: %v", err)
	}

	log.Println("OSS initialized successfully.")
}

// UploadFile 上传文件到 OSS
func UploadFile(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// 生成唯一的 OSS 文件名
	fileKey := fmt.Sprintf("music/%d-%s", time.Now().UnixNano(), file.Filename)

	err = OSSBucket.PutObject(fileKey, src)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to OSS: %w", err)
	}

	return fileKey, nil
}

// GetSignedURL 获取文件的签名 URL，用于播放
func GetSignedURL(fileKey string) (string, error) {
	// 默认过期时间 1 小时
	signedURL, err := OSSBucket.SignURL(fileKey, oss.HTTPGet, 3600)
	if err != nil {
		return "", fmt.Errorf("failed to get signed URL from OSS: %w", err)
	}
	return signedURL, nil
}

// DeleteFile 从 OSS 删除文件
func DeleteFile(fileKey string) error {
	err := OSSBucket.DeleteObject(fileKey)
	if err != nil {
		return fmt.Errorf("failed to delete file from OSS: %w", err)
	}
	return nil
}
