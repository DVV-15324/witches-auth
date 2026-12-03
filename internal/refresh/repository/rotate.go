package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	modelRefresh "github.com/DVV-15324/witches-auth/internal/refresh/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrRefreshTokenRevoked  = errors.New("refresh token already revoked")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
)

func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldToken, newToken string,
	userID int64,
	newExpiresAt time.Time,
) error {
	if newToken == "" {
		return fmt.Errorf("new token required")
	}

	var old modelRefresh.RefreshToken

	err := r.core.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token = ? AND user_id = ?", oldToken, userID).
			First(&old).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRefreshTokenNotFound
			}
			return err
		}

		if old.Revoked {
			return ErrRefreshTokenRevoked
		}

		result := tx.Model(&modelRefresh.RefreshToken{}).
			Where(
				"id = ? AND token = ? AND user_id = ? AND revoked = ?",
				old.ID,
				oldToken,
				userID,
				false,
			).
			Updates(map[string]interface{}{
				"token":          newToken,
				"expires_at":     newExpiresAt,
				"revoked":        false,
				"revoked_at":     nil,
				"revoked_reason": "",
			})

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected != 1 {
			return ErrRefreshTokenRevoked
		}

		return nil
	})

	if err != nil {
		return err
	}

	// DB đã rotate thành công -> invalidate cache cũ
	_ = r.deleteCacheSid(ctx, old.UserID, old.Sid)

	return nil
}
