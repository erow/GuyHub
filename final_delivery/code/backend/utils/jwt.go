package utils

import (
	"time"
	"github.com/golang-jwt/jwt/v4"
)

// JWT配置
var (
	JwtSecret = []byte("guyhub_jwt_secret_2026") // 实际生产环境应该从环境变量读取
	AccessTokenExpire  = time.Hour * 24          // 访问令牌有效期1天
	RefreshTokenExpire = time.Hour * 24 * 7      // 刷新令牌有效期7天
)

// Claims JWT自定义载荷
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 生成访问令牌和刷新令牌
func GenerateToken(userID uint, username string) (accessToken string, refreshToken string, err error) {
	// 生成访问令牌
	accessClaims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenExpire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "guyhub",
		},
	}
	accessToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(JwtSecret)
	if err != nil {
		return "", "", err
	}

	// 生成刷新令牌
	refreshClaims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenExpire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "guyhub",
		},
	}
	refreshToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(JwtSecret)
	return accessToken, refreshToken, err
}

// ParseToken 解析令牌
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return JwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}
