package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/DVV-15324/witches-auth/internal/refresh/repository" // ← để dùng sentinel error
	"github.com/DVV-15324/witches-auth/internal/shared/utils"

	pkg "github.com/DVV-15324/witches-auth/pkg"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"github.com/google/uuid"
)

func (uc *RefreshUseCase) RefreshBySessionID(
	ctx context.Context,
	userID int64,
	sessionID string,
) (*pkg.TokenResponse, *w_resp.AppError) {

	auth, errResp := uc.AuthUsecase.GetAuthByUserId(ctx, userID)
	if errResp != nil {
		return nil, errResp
	}
	if auth == nil {
		return nil, w_resp.NewAppError(404, errors.New("user not found"), time.Now())
	}
	if auth.Banned {
		return nil, w_resp.NewAppError(403, errors.New("user is banned"), time.Now())
	}

	sub := utils.NewUID(auth.UserId, utils.ObjectAuth).ToBase58()
	tid := uuid.New().String()
	sid := sessionID

	storedToken, err := uc.RefreshTokenRepo.GetBySessionID(ctx, userID, sessionID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		slog.Error("GetBySessionID failed", "err", err)
		return nil, w_resp.NewAppError(500, errors.New("internal server error"), time.Now())
	}
	fmt.Println(storedToken)
	if storedToken == nil {
		return nil, w_resp.NewAppError(401, errors.New("refresh token không hợp lệ"), time.Now())
	}

	if storedToken.Revoked {
		if _, err := uc.RefreshTokenRepo.RevokeAllByUser(ctx, storedToken.UserID, "replay_detected"); err != nil {
			slog.Error("RevokeAllByUser failed", "err", err, "userID", storedToken.UserID)
		}
		return nil, w_resp.NewAppError(401, errors.New("refresh token đã bị thu hồi"), time.Now())
	}
	if time.Now().After(storedToken.ExpiresAt) {
		return nil, w_resp.NewAppError(401, errors.New("refresh token đã hết hạn"), time.Now())
	}

	accessToken, err := uc.Core.JWT.IssueAccessToken(ctx, sub, tid, storedToken.JKT, sid)
	if err != nil {
		slog.Error("IssueAccessToken failed", "err", err, "userID", auth.UserId)
		return nil, w_resp.NewAppError(500, errors.New("internal server error"), time.Now())
	}

	newRT, err := uc.Core.JWT.IssueRefreshToken(ctx, sub, tid, storedToken.JKT, sid)
	if err != nil {
		slog.Error("IssueRefreshToken failed", "err", err, "userID", auth.UserId)
		return nil, w_resp.NewAppError(500, errors.New("internal server error"), time.Now())
	}
	newExpiresAt := time.Now().Add(time.Duration(uc.Core.JWT.RefreshTokenExpiry) * time.Second)
	if err := uc.RefreshTokenRepo.Rotate(ctx, storedToken.Token, newRT.Token, auth.UserId, newExpiresAt); err != nil {
		switch {
		case errors.Is(err, repository.ErrRefreshTokenRevoked):
			prefix := storedToken.Token
			if len(prefix) > 8 {
				prefix = prefix[:8]
			}
			slog.Warn("refresh race/replay detected", "userID", auth.UserId, "rt_prefix", prefix)
			return nil, w_resp.NewAppError(401, errors.New("refresh token đã bị thu hồi"), time.Now())
		case errors.Is(err, repository.ErrRefreshTokenNotFound):
			return nil, w_resp.NewAppError(401, errors.New("refresh token không hợp lệ"), time.Now())
		default:
			slog.Error("Rotate failed", "err", err, "userID", auth.UserId)
			return nil, w_resp.NewAppError(500, errors.New("internal server error"), time.Now())
		}
	}
	if err := uc.Core.Session.UpdateSessionBySessionID(ctx, auth.UserId, sid, accessToken.Token); err != nil {
		slog.Error("CreateSession failed", "err", err, "userID", auth.UserId)
		return nil, w_resp.NewAppError(500, errors.New("session create failed, please retry"), time.Now())
	}

	return &pkg.TokenResponse{
		AccessToken:  *accessToken,
		RefreshToken: *newRT,
	}, nil
}
