package auth

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr, password string, db int) *RedisStore {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisStore{client: rdb}
}

// BlacklistToken 将 token 的 jti 加入黑名单，有效期与 token 剩余时间一致
func (r *RedisStore) BlacklistToken(ctx context.Context, jti string, ttl time.Duration) error {
	return r.client.Set(ctx, "blacklist:"+jti, "revoked", ttl).Err()
}

// IsRefreshTokenActive 检查 refresh token 是否存在，过期
func (r *RedisStore) IsRefreshTokenActive(ctx context.Context, userId string, jti string) (bool, error) {
	val, err := r.client.Exists(ctx, "refresh:"+userId+":"+jti).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// IsBlacklisted 检查 token 是否在黑名单中
func (r *RedisStore) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	val, err := r.client.Exists(ctx, "blacklist:"+jti).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// StoreRefreshToken 存储刷新令牌，用于轮换机制
func (r *RedisStore) StoreRefreshToken(ctx context.Context, userID string, jti string, ttl time.Duration) error {
	return r.client.Set(ctx, "refresh:"+userID+":"+jti, "valid", ttl).Err()
}

// DeleteRefreshToken 删除刷新令牌 (登出或轮换时使用)
func (r *RedisStore) DeleteRefreshToken(ctx context.Context, userID string, jti string) error {
	return r.client.Del(ctx, "refresh:"+userID+":"+jti).Err()
}
