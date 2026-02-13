package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	// ClaimsKey 在 context 中存储 JWT claims 的 key
	ClaimsKey contextKey = "jwt_claims"
	// UserIDKey 在 context 中存储用户 ID 的 key
	UserIDKey contextKey = "user_id"
)

// CustomClaims 自定义 JWT Claims
type CustomClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// JWTAuth JWT 认证中间件
func JWTAuth(secret string, _ time.Duration) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 从传输层获取 token
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, fmt.Errorf("no transport in context")
			}

			tokenStr := extractToken(tr.RequestHeader())
			if tokenStr == "" {
				return nil, fmt.Errorf("missing authorization token")
			}

			// 解析并验证 token
			claims := &CustomClaims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				return nil, fmt.Errorf("invalid or expired token: %v", err)
			}

			// 将 claims 注入 context
			ctx = context.WithValue(ctx, ClaimsKey, claims)
			ctx = context.WithValue(ctx, UserIDKey, claims.UserID)

			return handler(ctx, req)
		}
	}
}

// GenerateToken 生成 JWT Token
func GenerateToken(secret string, expire time.Duration, userID int64, username string) (string, error) {
	claims := CustomClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GetUserID 从 context 中获取用户 ID
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}

// GetClaims 从 context 中获取 JWT Claims
func GetClaims(ctx context.Context) (*CustomClaims, bool) {
	claims, ok := ctx.Value(ClaimsKey).(*CustomClaims)
	return claims, ok
}

// extractToken 从请求头中提取 token
func extractToken(header transport.Header) string {
	auth := header.Get("Authorization")
	if auth == "" {
		return ""
	}
	// Bearer token
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return auth
}
