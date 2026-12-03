package handler

import (
	"context"
	core "github.com/DVV-15324/witches-auth/cmd/server/core"
	pkg "github.com/DVV-15324/witches-auth/pkg"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
)

type IRefreshUseCase interface {
	RefreshBySessionID(
		ctx context.Context,
		userID int64,
		sessionID string,
	) (*pkg.TokenResponse, *w_resp.AppError)
}
type RefreshHandle struct {
	RefreshUsecase IRefreshUseCase
	Core           *core.CoreServices
}

func NewRefreshHandle(core *core.CoreServices, refreshseCase IRefreshUseCase) *RefreshHandle {
	return &RefreshHandle{
		RefreshUsecase: refreshseCase,
		Core:           core,
	}
}
