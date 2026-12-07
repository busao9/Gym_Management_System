package database

import (
	"context"
	"fmt"

	"github.com/gym-management-system/configs"
	"github.com/redis/go-redis/v9"
)

// InitRedis 初始化Redis连接并返回客户端实例
func InitRedis(config *configs.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Redis.Host, config.Redis.Port),
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})

	// 测试连接
	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}

	return client, nil
}
