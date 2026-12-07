package database

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache Redis缓存服务
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache 创建Redis缓存服务实例
func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{
		client: client,
	}
}

// Set 设置缓存
func (c *RedisCache) Set(key string, value interface{}, expiration time.Duration) error {
	if c == nil || c.client == nil {
		return nil
	}
	ctx := context.Background()
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, expiration).Err()
}

// Get 获取缓存
func (c *RedisCache) Get(key string, dest interface{}) error {
	if c == nil || c.client == nil {
		return redis.Nil
	}
	ctx := context.Background()
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete 删除缓存
func (c *RedisCache) Delete(key string) error {
	if c == nil || c.client == nil {
		return nil
	}
	ctx := context.Background()
	return c.client.Del(ctx, key).Err()
}

// Exists 检查缓存是否存在
func (c *RedisCache) Exists(key string) (bool, error) {
	if c == nil || c.client == nil {
		return false, nil
	}
	ctx := context.Background()
	result, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// ClearByPattern 根据模式清除缓存
func (c *RedisCache) ClearByPattern(pattern string) error {
	if c == nil || c.client == nil {
		return nil
	}
	ctx := context.Background()
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}
	return nil
}
