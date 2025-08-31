package utils

import (
	"context"
	"log"
	"music-player/config"
	"time"

	"github.com/go-redis/redis/v8"
)

var RedisClient *redis.Client
var ctx = context.Background()

func InitRedis() {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     config.AppConfig.RedisAddr,
		Password: config.AppConfig.RedisPassword,
		DB:       config.AppConfig.RedisDB,
	})

	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Redis connected successfully.")
}

// Set 存储键值对到 Redis
func Set(key string, value interface{}, expiration time.Duration) error {
	return RedisClient.Set(ctx, key, value, expiration).Err()
}

// Get 从 Redis 获取值
func Get(key string) (string, error) {
	return RedisClient.Get(ctx, key).Result()
}

// Del 从 Redis 删除键
func Del(key string) error {
	return RedisClient.Del(ctx, key).Err()
}

// ZAdd 将成员添加到有序集合
func ZAdd(key string, score float64, member interface{}) error {
	return RedisClient.ZAdd(ctx, key, &redis.Z{Score: score, Member: member}).Err()
}

// ZRevRange 获取有序集合中指定范围的成员，按分数从高到低排序
func ZRevRange(key string, start, stop int64) ([]string, error) {
	return RedisClient.ZRevRange(ctx, key, start, stop).Result()
}
