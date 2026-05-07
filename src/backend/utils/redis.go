package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

var RedisClient *redis.Client
var ctx = context.Background()

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

func InitRedis(config RedisConfig) error {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Host, config.Port),
		Password: config.Password,
		DB:       config.DB,
	})

	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		RedisClient = nil
		return err
	}

	return nil
}

// AddTokenToBlacklist 将令牌加入黑名单，过期时间和JWT过期时间一致
func AddTokenToBlacklist(token string, expireHours int) error {
	if RedisClient == nil {
		return nil
	}
	key := fmt.Sprintf("blacklist:token:%s", token)
	err := RedisClient.Set(ctx, key, "1", time.Duration(expireHours)*time.Hour).Err()
	return err
}

// IsTokenInBlacklist 检查令牌是否在黑名单中
func IsTokenInBlacklist(token string) (bool, error) {
	if RedisClient == nil {
		return false, nil
	}
	key := fmt.Sprintf("blacklist:token:%s", token)
	exists, err := RedisClient.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists == 1, nil
}

// SaveVerifyCode 保存邮箱验证码
func SaveVerifyCode(email string, code string, expireMinutes int) error {
	if RedisClient == nil {
		return nil
	}
	key := fmt.Sprintf("verify:code:%s", email)
	err := RedisClient.Set(ctx, key, code, time.Duration(expireMinutes)*time.Minute).Err()
	return err
}

// GetVerifyCode 获取邮箱验证码
func GetVerifyCode(email string) (string, error) {
	if RedisClient == nil {
		return "", nil
	}
	key := fmt.Sprintf("verify:code:%s", email)
	code, err := RedisClient.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return code, nil
}

// DeleteVerifyCode 删除邮箱验证码
func DeleteVerifyCode(email string) error {
	if RedisClient == nil {
		return nil
	}
	key := fmt.Sprintf("verify:code:%s", email)
	err := RedisClient.Del(ctx, key).Err()
	return err
}
