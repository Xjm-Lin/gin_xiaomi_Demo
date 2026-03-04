package models

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var redisCoretxt = context.Background()
var (
	RedisDb *redis.Client
)

func init() {
	// 从环境变量获取Redis配置
	host := GetEnv("REDIS_HOST", "localhost")
	port := GetEnv("REDIS_PORT", "6379")
	password := GetEnv("REDIS_PASSWORD", "")
	db := GetEnvInt("REDIS_DB", 0)

	RedisDb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	_, err := RedisDb.Ping(redisCoretxt).Result()

	if err != nil {
		fmt.Println(err)
	}

}
