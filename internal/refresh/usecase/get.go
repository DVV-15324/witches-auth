package usecase

import (
	"context"
	"errors"
	domainRefresh "github.com/DVV-15324/witches-auth/internal/shared/domain"
	"time"

	w_resp "github.com/DVV-15324/witches/pkg/core/response"
)

func (uc *RefreshUseCase) GetBySessionID(ctx context.Context, userID int64, SessionID string) (*domainRefresh.RefreshToken, *w_resp.AppError) {
	if SessionID == "" {
		return nil, w_resp.NewAppError(400, errors.New("SessionID cannot be empty"), time.Now())
	}
	// Get from repository (có cache)
	storedToken, err := uc.RefreshTokenRepo.GetBySessionID(ctx, userID, SessionID)
	if err != nil {
		return nil, w_resp.NewAppError(500, err, time.Now())
	}
	if storedToken == nil {
		return nil, w_resp.NewAppError(404, errors.New("SessionID not found"), time.Now())
	}

	return storedToken, nil
}
