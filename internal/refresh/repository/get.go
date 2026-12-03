package repository

import (
	"context"
	"errors"
	mapping "github.com/DVV-15324/witches-auth/internal/refresh/mapping"
	modelRefresh "github.com/DVV-15324/witches-auth/internal/refresh/model"
	domainRefresh "github.com/DVV-15324/witches-auth/internal/shared/domain"
	"gorm.io/gorm"
	"time"
)

func (r *RefreshTokenRepository) GetBySessionID(ctx context.Context, userID int64, sessionID string) (*domainRefresh.RefreshToken, error) {
	if sessionID == "" {
		return nil, nil
	}
	if cached, err := r.getCachedSid(ctx, userID, sessionID); err == nil && cached != nil {
		return mapping.FromModelToDomainRefresh(cached), nil
	}
	var rt modelRefresh.RefreshToken
	err := r.core.DB.WithContext(ctx).
		Where("sid = ? AND user_id = ? AND revoked = ? AND expires_at > ?",
			sessionID, userID, false, time.Now()).
		Order("created_at DESC").
		First(&rt).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	_ = r.cacheSid(ctx, &rt)
	return mapping.FromModelToDomainRefresh(&rt), nil
}
