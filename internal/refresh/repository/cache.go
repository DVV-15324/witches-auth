package repository

import (
	"context"
	"encoding/json"
	"errors"
	modelRefresh "github.com/DVV-15324/witches-auth/internal/refresh/model"
	"time"

	"github.com/redis/go-redis/v9"
)

func (r *RefreshTokenRepository) cacheSid(ctx context.Context, token *modelRefresh.RefreshToken) error {
	if token == nil {
		return nil
	}
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}
	key := r.cacheKeySid(token.UserID, token.Sid)
	if err := r.core.Redis.GetClient().Set(ctx, key, data, 5*time.Minute).Err(); err != nil {
		return err
	}
	return nil
}

func (r *RefreshTokenRepository) getCachedSid(ctx context.Context, userID int64, sid string) (*modelRefresh.RefreshToken, error) {
	key := r.cacheKeySid(userID, sid)
	data, err := r.core.Redis.GetClient().Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}
	var rt modelRefresh.RefreshToken
	if err := json.Unmarshal([]byte(data), &rt); err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *RefreshTokenRepository) deleteCacheSid(ctx context.Context, userID int64, sid string) error {
	key := r.cacheKeySid(userID, sid)
	return r.core.Redis.GetClient().Del(ctx, key).Err()
}
