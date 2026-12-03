package repository

import (
	"context"
	"errors"
	modelRefresh "github.com/DVV-15324/witches-auth/internal/refresh/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

func (r *RefreshTokenRepository) RevokeBySessionID(
	ctx context.Context, userID int64, sessionID string, reason string,
) error {
	var row modelRefresh.RefreshToken
	err := r.core.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("sid = ? AND user_id = ? AND revoked = ?", sessionID, userID, false).
			First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		return tx.Model(&modelRefresh.RefreshToken{}).
			Where("id = ?", row.ID).
			Updates(map[string]interface{}{
				"revoked":        true,
				"revoked_at":     time.Now(),
				"revoked_reason": reason,
			}).Error
	})
	if err != nil {
		return err
	}
	if row.ID != 0 {
		_ = r.deleteCacheSid(ctx, row.UserID, row.Sid)
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeAllByUser(ctx context.Context, userID int64, reason string) ([]string, error) {
	return r.collectTokensAndClearCache(ctx, userID, "", reason)
}

func (r *RefreshTokenRepository) collectTokensAndClearCache(
	ctx context.Context, userID int64, jkt, reason string,
) ([]string, error) {
	var rows []modelRefresh.RefreshToken
	err := r.core.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND revoked = ?", userID, false)
		if jkt != "" {
			q = q.Where("jkt = ?", jkt)
		}
		if err := q.Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return tx.Model(&modelRefresh.RefreshToken{}).
			Where("id IN ?", ids).
			Updates(map[string]interface{}{
				"revoked":        true,
				"revoked_at":     time.Now(),
				"revoked_reason": reason,
			}).Error
	})
	if err != nil {
		return nil, err
	}
	tokens := make([]string, 0, len(rows))
	for i := range rows {
		tokens = append(tokens, rows[i].Token)
		r.clearCache(ctx, userID, rows[i].Sid, rows[i].JKT)
	}
	return tokens, nil
}

func (r *RefreshTokenRepository) clearCache(ctx context.Context, userID int64, sid string, jkt string) {
	if sid != "" {
		_ = r.deleteCacheSid(ctx, userID, sid)
	}
}
