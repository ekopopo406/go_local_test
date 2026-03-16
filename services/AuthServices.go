package services

import (
	"context"
	"go_web_test/auth"
)

type AuthServices interface {

	// Login 登录逻辑
	Login(ctx context.Context, userEmail string, password string) (*auth.TokenPair, error)

	// Logout 登出逻辑
	Logout(ctx context.Context, claims *auth.Claims) error

	// Refresh 刷新令牌
	Refresh(ctx context.Context, refreshToken string) (*auth.TokenPair, error)
}
