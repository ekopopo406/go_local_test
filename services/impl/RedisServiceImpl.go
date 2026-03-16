package impl

import (
	"context"
	"fmt"
	apptypes "go_web_test/appTypes"
	"go_web_test/services"
	"reflect"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore 封装 redis 客户端，方便以后加方法
type RedisServiceImpl struct {
	mainRedis apptypes.MainRedis
}

// NewRedisStore 创建 redis 客户端
func NewRedisServiceImpl(mainRedis apptypes.MainRedis) services.RedisServices {
	return &RedisServiceImpl{mainRedis: mainRedis}
}

// 接口实现
func (s *RedisServiceImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return s.mainRedis.Set(ctx, key, value, expiration).Err()
}

func (s *RedisServiceImpl) Get(ctx context.Context, key string) (any, error) {
	return s.mainRedis.Get(ctx, key).Result()
}

func (s *RedisServiceImpl) Delete(ctx context.Context, key string) error {
	return s.mainRedis.Del(ctx, key).Err()
}

// Any Key Exist Check
func (r *RedisServiceImpl) IsExistKeyValue(ctx context.Context, key string, expected interface{}) (bool, error) {
	// 检查 key 是否存在
	exists, err := r.mainRedis.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	if exists == 0 {
		return false, nil
	}

	// 获取 Redis 中的值（总是字符串）
	redisVal, err := r.mainRedis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}

	// 根据期望值的类型进行转换和比较
	switch v := expected.(type) {
	case string:
		return redisVal == v, nil
	case int, int8, int16, int32, int64:
		// 将 Redis 字符串转为 int 比较
		redisInt, err := strconv.ParseInt(redisVal, 10, 64)
		if err != nil {
			return false, nil
		}
		return redisInt == reflect.ValueOf(v).Int(), nil
	case float32, float64:
		redisFloat, err := strconv.ParseFloat(redisVal, 64)
		if err != nil {
			return false, nil
		}
		return redisFloat == reflect.ValueOf(v).Float(), nil
	case bool:
		redisBool, err := strconv.ParseBool(redisVal)
		if err != nil {
			return false, nil
		}
		return redisBool == v, nil
	default:
		// 默认转为字符串比较
		return redisVal == fmt.Sprint(v), nil
	}

}

// BlacklistToken 将 token 的 jti 加入黑名单，有效期与 token 剩余时间一致
func (r *RedisServiceImpl) BlacklistToken(ctx context.Context, jti string, ttl time.Duration) error {
	return r.mainRedis.Set(ctx, "blacklist:"+jti, "revoked", ttl).Err()
}

// IsRefreshTokenActive 检查 refresh token 是否存在，过期
func (r *RedisServiceImpl) IsRefreshTokenActive(ctx context.Context, userId string, jti string) (bool, error) {
	val, err := r.mainRedis.Exists(ctx, "refresh:"+userId+":"+jti).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// IsBlacklisted 检查 token 是否在黑名单中
func (r *RedisServiceImpl) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	val, err := r.mainRedis.Exists(ctx, "blacklist:"+jti).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

// StoreRefreshToken 存储刷新令牌，用于轮换机制
func (r *RedisServiceImpl) StoreRefreshToken(ctx context.Context, userID string, jti string, ttl time.Duration) error {
	return r.mainRedis.Set(ctx, "refresh:"+userID+":"+jti, "valid", ttl).Err()
}

// DeleteRefreshToken 删除刷新令牌 (登出或轮换时使用)
func (r *RedisServiceImpl) DeleteRefreshToken(ctx context.Context, userID string, jti string) error {
	return r.mainRedis.Del(ctx, "refresh:"+userID+":"+jti).Err()
}
