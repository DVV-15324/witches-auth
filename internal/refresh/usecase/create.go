package usecase

import (
	"context"
	"errors"
	"time"

	domainRefresh "github.com/DVV-15324/witches-auth/internal/shared/domain"

	w_resp "github.com/DVV-15324/witches/pkg/core/response"
)

func (uc *RefreshUseCase) Create(
	ctx context.Context,
	token *domainRefresh.RefreshToken,
) *w_resp.AppError {
	if token == nil {
		return w_resp.NewAppError(400, errors.New("token cannot be nil"), time.Now())
	}
	if token.UserID == 0 {
		return w_resp.NewAppError(400, errors.New("user_id is required"), time.Now())
	}
	if token.Token == "" {
		return w_resp.NewAppError(400, errors.New("token is required"), time.Now())
	}
	if token.ExpiresAt.IsZero() {
		ttl := time.Duration(uc.Core.JWT.RefreshTokenExpiry) * time.Second
		token.ExpiresAt = time.Now().Add(ttl)
	}
	token.Revoked = false
	token.RevokedAt = nil
	token.RevokedReason = ""

	now := time.Now()
	if token.CreatedAt.IsZero() {
		token.CreatedAt = now
	}
	token.UpdatedAt = now

	if err := uc.RefreshTokenRepo.Create(ctx, token); err != nil {
		return w_resp.NewAppError(500, err, time.Now())
	}

	return nil
}
