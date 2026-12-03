package usecase

import (
	"context"
	"errors"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"time"
)

var (
	ErrTokenEmpty     = errors.New("sessionID required")
	ErrJKTRequired    = errors.New("jkt required")
	ErrUserIDRequired = errors.New("user_id required")
	ErrForbidden      = errors.New("forbidden")
	ErrTokenNotFound  = errors.New("token not found")
)

func (uc *RefreshUseCase) RevokeBySessionID(ctx context.Context, userID int64, sessionID, reason string) *w_resp.AppError {
	if sessionID == "" {
		return w_resp.NewAppError(400, ErrTokenEmpty, time.Now())
	}
	storedToken, err := uc.RefreshTokenRepo.GetBySessionID(ctx, userID, sessionID)
	if err != nil {
		return w_resp.NewAppError(500, err, time.Now())
	}
	if storedToken == nil {
		return w_resp.NewAppError(404, ErrTokenNotFound, time.Now())
	}
	if storedToken.UserID != userID {
		return w_resp.NewAppError(403, ErrForbidden, time.Now())
	}
	if !storedToken.Revoked {
		if err := uc.RefreshTokenRepo.RevokeBySessionID(ctx, userID, sessionID, reason); err != nil {
			return w_resp.NewAppError(500, err, time.Now())
		}
	}
	if err := uc.Core.Session.DeleteSessionBySessionID(ctx, storedToken.UserID, sessionID); err != nil {
		uc.Core.Logger.Warn("revoke: delete session failed")
	}
	return nil
}
