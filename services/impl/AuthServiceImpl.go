package impl

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go_web_test/auth"
	"go_web_test/exceptions"
	initconfig "go_web_test/initConfig"
	"go_web_test/middlewares"
	"go_web_test/repositories"
	"go_web_test/services"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthServiceImpl struct {
	userRepo      *repositories.UserRepository
	redisService  services.RedisServices
	accessSecret  string
	refreshSecret string
	accessTTL     time.Duration // 例如: 15 * time.Minute
	refreshTTL    time.Duration // 例如: 7 * 24 * time.Hour
}

func NewAuthServiceImpl(userRepo *repositories.UserRepository, redisService services.RedisServices,
	jwtConfig initconfig.JwtConfig) services.AuthServices {
	return &AuthServiceImpl{
		userRepo:      userRepo,
		redisService:  redisService,
		accessSecret:  jwtConfig.AccessSecret,
		refreshSecret: jwtConfig.RefreshSecret,
		accessTTL:     jwtConfig.AccessTTL,
		refreshTTL:    jwtConfig.RefreshTTL,
	}
}

// Login 登录逻辑
func (s *AuthServiceImpl) Login(ctx context.Context, userEmail string, password string) (*auth.TokenPair, error) {
	// 1. 查询用户
	user, err := s.userRepo.FindByEmail(userEmail)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, exceptions.ErrUserNotFound // 返回自定义错误
		}
		return nil, errors.New("invalid credentials")
	}

	// 2. 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 3. 生成 Token 对
	tokens, err := auth.GenerateTokens(user.ID, s.accessSecret, s.refreshSecret, s.accessTTL, s.refreshTTL)
	if err != nil {
		return nil, err
	}

	// 4. 存储 Refresh Token 到 Redis
	claims, _ := auth.ParseToken(tokens.RefreshToken, s.refreshSecret) // 提取 jti
	s.redisService.StoreRefreshToken(ctx, strconv.FormatUint(uint64(user.ID), 10), claims.ID, s.refreshTTL)

	return tokens, nil
}

// Logout 登出逻辑
func (s *AuthServiceImpl) Logout(ctx context.Context, claims *auth.Claims) error {
	// 将 Access Token 的 jti 加入黑名单，直到它过期
	ttl := time.Until(claims.ExpiresAt.Time)
	return s.redisService.BlacklistToken(ctx, claims.ID, ttl)
}

// Refresh 刷新令牌
func (s *AuthServiceImpl) Refresh(ctx context.Context, refreshToken string) (*auth.TokenPair, error) {
	// 1. 验证 Refresh Token
	claims, err := auth.ParseToken(refreshToken, s.refreshSecret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// 2. 检查 Redis 中是否存在 (确保是有效的)
	// 这里为了简洁，假设 Refresh Token 有效。完整实现应严格校验
	if claims != nil {
		var isActive, err = s.redisService.IsRefreshTokenActive(ctx, strconv.FormatUint(uint64(claims.UserID), 10), claims.ID)
		//log.Printf("%s %s", err.Error(), time.Now())
		middlewares.SafeLogError(err)
		if !isActive {
			return nil, exceptions.ErrUserAlreadyLogout
		}
		var isBlacked, _ = s.redisService.IsBlacklisted(ctx, claims.ID)
		if isBlacked {
			return nil, exceptions.ErrUserDisabled
		}
	}

	// 3. 生成新的 Token 对 (轮换)
	newTokens, err := auth.GenerateTokens(claims.UserID, s.accessSecret, s.refreshSecret, s.accessTTL, s.refreshTTL)
	if err != nil {
		return nil, err
	}

	// 4. (关键) 删除旧的 Refresh Token，存储新的 [citation:3]
	s.redisService.DeleteRefreshToken(ctx, strconv.FormatUint(uint64(claims.UserID), 10), claims.ID)
	newClaims, _ := auth.ParseToken(newTokens.RefreshToken, s.refreshSecret)
	s.redisService.StoreRefreshToken(ctx, strconv.FormatUint(uint64(claims.UserID), 10), newClaims.ID, s.refreshTTL)

	return newTokens, nil
}
