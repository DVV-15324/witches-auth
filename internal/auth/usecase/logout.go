package usecase

import (
	"context"
	"errors"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"time"
)

func (a *AuthUseCase) LogoutBySessionID(ctx context.Context, userID int64, sessionID string) *w_resp.AppError {

	token, err := a.RefreshTokenUseCase.GetBySessionID(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	if token == nil {
		return w_resp.NewAppError(500, errors.New("refresh token không hợp lệ"), time.Now())
	}
	if err := a.RefreshTokenUseCase.RevokeBySessionID(ctx, token.UserID, token.JKT, "user logout"); err != nil {
		return err
	}
	a.Core.Session.DeleteSessionBySessionID(ctx, token.UserID, token.Token)
	return nil
}
