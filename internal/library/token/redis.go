package token

import (
	"context"
	"fmt"
	"time"

	"github.com/click33/sa-token-go/core/adapter"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	goredis "github.com/redis/go-redis/v9"
)

const RedisGroupName = "token"

type RedisStorage struct {
	ctx       context.Context
	client    goredis.UniversalClient
	cache     *gcache.Cache
	opTimeout time.Duration
}

func NewRedisStorage(opTimeout time.Duration) adapter.Storage {
	redis := g.Redis(RedisGroupName)

	// get raw
	client := redis.Client()
	raw := client.(goredis.UniversalClient)

	cache := gcache.NewWithAdapter(gcache.NewAdapterRedis(redis))
	return &RedisStorage{
		ctx:       context.Background(),
		client:    raw,
		cache:     cache,
		opTimeout: opTimeout,
	}
}

func (s *RedisStorage) withTimeout() (context.Context, context.CancelFunc) {
	if s.opTimeout > 0 {
		return context.WithTimeout(s.ctx, s.opTimeout)
	}
	return context.WithCancel(s.ctx)
}

// Set sets key-value pair with optional expiration time (0 means never expire) | 设置键值对，可选过期时间（0表示永不过期）
func (s *RedisStorage) Set(key string, value any, expiration time.Duration) error {
	ctx, cancel := s.withTimeout()
	defer cancel()
	return s.client.Set(ctx, key, value, expiration).Err()
}

// SetKeepTTL sets key-value pair but keeps the original TTL unchanged | 设置键值但保持原有TTL不变
func (s *RedisStorage) SetKeepTTL(key string, value any) error {
	ctx, cancel := s.withTimeout()
	defer cancel()

	// 先检查键是否存在，不存在则返回错误（与Memory实现保持一致）
	exists, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("key not found: %s", key)
	}

	// Use SET key value KeepTTL | 使用 SET key value KeepTTL
	return s.client.SetArgs(ctx, key, value, goredis.SetArgs{
		KeepTTL: true, // Keep original TTL | 保留原有TTL
	}).Err()
}

// Get gets value by key, returns nil if key doesn't exist | 获取键对应的值，键不存在时返回nil
func (s *RedisStorage) Get(key string) (res any, err error) {
	ctx, cancel := s.withTimeout()
	defer cancel()
	val, err := s.client.Get(ctx, key).Result()
	if err == goredis.Nil {
		return nil, fmt.Errorf("key not found: %s", key)
	}
	if err != nil {
		return nil, err
	}
	return val, nil
}

// Delete deletes one or more keys | 删除一个或多个键
func (s *RedisStorage) Delete(keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	ctx, cancel := s.withTimeout()
	defer cancel()

	fullKeys := make([]string, len(keys))
	copy(fullKeys, keys)

	// for i, key := range keys {
	// 	fullKeys[i] = key
	// }

	return s.client.Del(ctx, fullKeys...).Err()
}

// Exists checks if key exists | 检查键是否存在
func (s *RedisStorage) Exists(key string) bool {
	ctx, cancel := s.withTimeout()
	defer cancel()
	result, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false
	}
	return result > 0
}

// ============== Key Management | 键管理 ==============

// Keys gets all keys matching pattern (e.g., "user:*") | 获取匹配模式的所有键（如："user:*"）
func (s *RedisStorage) Keys(pattern string) (res []string, err error) {
	ctx, cancel := s.withTimeout()
	defer cancel()

	var (
		cursor uint64
		result []string
	)

	for {
		keys, next, err := s.client.Scan(ctx, cursor, pattern, 1000).Result()
		if err != nil {
			return nil, err
		}
		if len(keys) > 0 {
			result = append(result, keys...)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return result, nil
}

// Expire sets expiration time for key | 设置键的过期时间
func (s *RedisStorage) Expire(key string, expiration time.Duration) error {
	ctx, cancel := s.withTimeout()
	defer cancel()
	return s.client.Expire(ctx, key, expiration).Err()
}

// TTL gets remaining time to live (-1 if no expiration, -2 if key doesn't exist) | 获取键的剩余生存时间（-1表示永不过期，-2表示键不存在）
func (s *RedisStorage) TTL(key string) (res time.Duration, err error) {
	ctx, cancel := s.withTimeout()
	defer cancel()
	return s.client.TTL(ctx, key).Result()
}

// ============== Utility Methods | 工具方法 ==============

// Clear clears all data (use with caution, mainly for testing) | 清空所有数据（谨慎使用，主要用于测试）
func (s *RedisStorage) Clear() error {
	ctx, cancel := s.withTimeout()
	defer cancel()

	var cursor uint64
	for {
		keys, next, err := s.client.Scan(ctx, cursor, "*", 1000).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			// Use UNLINK for async non-blocking deletion
			if err := s.client.Unlink(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}

// Ping checks if storage is accessible | 检查存储是否可访问
func (s *RedisStorage) Ping() error {
	ctx, cancel := s.withTimeout()
	defer cancel()
	return s.client.Ping(ctx).Err()
}
