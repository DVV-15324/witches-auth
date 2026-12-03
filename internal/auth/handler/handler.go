package handler

import (
	"context"
	"github.com/DVV-15324/witches-auth/cmd/server/core"
	domainAuth "github.com/DVV-15324/witches-auth/internal/shared/domain"
	pkg "github.com/DVV-15324/witches-auth/pkg"
	pkg_dpop "github.com/DVV-15324/witches-auth/pkg/dpop"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
)

type IUsecaseAuth interface {
	LogoutBySessionID(ctx context.Context, userID int64, sessionID string) *w_resp.AppError
	Register(ctx context.Context, auth *domainAuth.Auth, name string) *w_resp.AppError
	Login(ctx context.Context, au *domainAuth.Auth, jwk *pkg_dpop.JWK, ipAddress string, userAgent string, timeZone string, locale string) (*pkg.TokenResponse, *w_resp.AppError)
}
type AuthHandle struct {
	Core        *core.CoreServices
	UsecaseAuth IUsecaseAuth
}

func NewAuthHandle(core *core.CoreServices, authUseCase IUsecaseAuth) *AuthHandle {
	return &AuthHandle{
		UsecaseAuth: authUseCase,
		Core:        core,
	}
}
