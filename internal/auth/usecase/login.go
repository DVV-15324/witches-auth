package usecase

import (
	"context"
	"errors"
	"fmt"
	domainAuth "github.com/DVV-15324/witches-auth/internal/shared/domain"
	domainToken "github.com/DVV-15324/witches-auth/internal/shared/domain"
	utils "github.com/DVV-15324/witches-auth/internal/shared/utils"
	pkg "github.com/DVV-15324/witches-auth/pkg"
	pkg_dpop "github.com/DVV-15324/witches-auth/pkg/dpop"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"github.com/google/uuid"
	"log"
	"time"
)

func (a *AuthUseCase) Login(ctx context.Context, au *domainAuth.Auth, jwk *pkg_dpop.JWK, ipAddress string, userAgent string, timeZone string, locale string) (*pkg.TokenResponse, *w_resp.AppError) {
	auth, err := a.AuthReponsitory.GetAuthByEmail(ctx, au.Email)
	if err != nil {
		return nil, w_resp.NewAppError(500, err, time.Now())
	}
	if auth == nil {
		return nil, w_resp.NewAppError(401, errors.New("email hoặc mật khẩu không đúng"), time.Now())
	}
	if auth.Banned {
		return nil, w_resp.NewAppError(403, errors.New("tài khoản đã bị khóa"), time.Now())
	}
	if !a.Core.Hash.CompareHashAndPassword(auth.Password, au.Password, auth.Salt) {
		return nil, w_resp.NewAppError(401, errors.New("email hoặc mật khẩu không đúng"), time.Now())
	}
	user, err_u := a.UserUseCase.GetUserById(ctx, auth.UserId)
	if err_u != nil {
		return nil, w_resp.NewAppError(500, err, time.Now())
	}
	var jkt string
	if jwk != nil && jwk.Kty != "" {
		var err_jkt error
		jkt, err_jkt = pkg_dpop.JWKThumbprint(jwk)
		if err_jkt != nil {
			e := fmt.Sprintf("JWKThumbprint error: %v", err_jkt)
			return nil, w_resp.NewAppError(500, errors.New(e), time.Now())
		}
	}

	s := utils.NewUID(auth.UserId, utils.ObjectAuth)
	sub := s.ToBase58()
	tid := uuid.New().String()
	sid := uuid.NewString()

	accessToken, err_access_token := a.Core.JWT.IssueAccessToken(ctx, sub, tid, jkt, sid)
	if err_access_token != nil {
		return nil, w_resp.NewAppError(500, err_access_token, time.Now())
	}
	refreshTokenStr, err_refresh_token := a.Core.JWT.IssueRefreshToken(ctx, sub, tid, jkt, sid)
	if err_refresh_token != nil {
		return nil, w_resp.NewAppError(500, err_refresh_token, time.Now())
	}
	refreshToken := &domainToken.RefreshToken{
		UserID:    auth.UserId,
		Token:     refreshTokenStr.Token,
		JKT:       jkt,
		Sid:       sid,
		UserAgent: userAgent,
		IPAddress: ipAddress,
		Locale:    locale,
		Timezone:  timeZone,
		ExpiresAt: time.Now().Add(time.Duration(a.Core.JWT.RefreshTokenExpiry) * time.Second),
	}

	if err := a.RefreshTokenUseCase.Create(ctx, refreshToken); err != nil {
		return nil, w_resp.NewAppError(500, err, time.Now())
	}
	session := &pkg.SessionCache{
		SessionID:   sid,
		UserID:      auth.UserId,
		JKT:         jkt,
		Role:        user.Role,
		LastActive:  time.Now().Unix(),
		AccessToken: accessToken.Token,
	}

	if err := a.Core.Session.CreateSession(ctx, session); err != nil {
		log.Printf("Không thể tạo Session Cache cho UserID %d: %v", auth.UserId, err)
	}
	return &pkg.TokenResponse{
		AccessToken:  *accessToken,
		RefreshToken: *refreshTokenStr,
	}, nil
}
