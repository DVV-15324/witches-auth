package handler

import (
	"errors"
	dtoRefresh "github.com/DVV-15324/witches-auth/internal/refresh/dto/request"
	"github.com/DVV-15324/witches-auth/internal/shared/utils"
	pkg "github.com/DVV-15324/witches-auth/pkg"
	w_dpop "github.com/DVV-15324/witches-auth/pkg/dpop"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/url"
	"time"
)

func (h *RefreshHandle) HandleRefreshToken() func(c *gin.Context) {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(c)
		platform := c.GetHeader("X-Client-Platform")
		var refreshToken string
		if platform == "web" {
			cookieToken, _ := c.Cookie("refresh_token")
			refreshToken = cookieToken
		} else {
			var req dtoRefresh.RefreshTokenRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
					w_resp.NewAppError(400, errors.New("invalid request body"), time.Now()))
				return
			}
			if req.RefreshToken == "" {
				w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
					w_resp.NewAppError(400, errors.New("missing refresh token"), time.Now()))
				return
			}
			refreshToken = req.RefreshToken
		}
		claims, err := h.Core.JWT.ParseToken(c, refreshToken)
		if err != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
				w_resp.NewAppError(401, errors.New("invalid refresh token"), time.Now()))
			return
		}
		userID := utils.DecodeFromBase58(claims.Subject).LocalID
		if userID == 0 {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
				w_resp.NewAppError(401, errors.New("invalid subject"), time.Now()))
			return
		}
		var tokenResp *pkg.TokenResponse
		var appErr *w_resp.AppError
		if platform != "web" {
			dpopProof := c.GetHeader("DPoP")
			if dpopProof == "" {
				w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
					w_resp.NewAppError(401, errors.New("missing DPoP proof"), time.Now()))
				return
			}
			req := c.Request
			scheme := "http"
			if req.TLS != nil {
				scheme = "https"
			}
			htuURL := url.URL{
				Scheme: scheme,
				Host:   req.Host,
				Path:   req.URL.Path,
			}
			htu := htuURL.String()
			_, errVerify := w_dpop.VerifyProof(
				c.Request.Context(),
				w_dpop.VerifyOptions{
					Proof: dpopProof,
					//AccessToken:    accessToken,
					Method:      c.Request.Method,
					URI:         htu,
					ExpectedJKT: claims.GetJKT(),
					ClockSkew:   5 * time.Second,
					NonceValidator: func(nonce string) error {
						return w_dpop.VerifySignedNonce(
							[]byte(h.Core.DPoPNonceSecret),
							nonce,
							2*time.Minute,
						)
					},
					ReplayCache: h.Core.ReplayCache,
				},
			)
			if errVerify != nil {
				if errors.Is(errVerify, w_dpop.ErrNonceRequired) ||
					errors.Is(errVerify, w_dpop.ErrInvalidNonce) ||
					errors.Is(errVerify, w_dpop.ErrNonceExpired) {
					c.Header("DPoP-Nonce", w_dpop.GenerateSignedNonce([]byte(h.Core.DPoPNonceSecret)))
					c.AbortWithStatusJSON(401, gin.H{
						"error":             "use_dpop_nonce",
						"error_description": "authorization server requires nonce in DPoP proof",
					})
					return
				}
				c.AbortWithStatusJSON(401, gin.H{
					"error":             "invalid_dpop_proof",
					"error_description": errVerify.Error(),
				})
				return
			}

		}
		tokenResp, appErr = h.RefreshUsecase.RefreshBySessionID(c, userID, claims.GetSID())
		if appErr != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, appErr)
			return
		}
		if platform == "web" {
			isProd := h.Core.Config.Env == "production"
			c.SetSameSite(http.SameSiteLaxMode)
			c.SetCookie("access_token",
				tokenResp.AccessToken.Token,
				int(h.Core.JWT.AccessTokenExpiry),
				"/", "", isProd, true,
			)
			c.SetCookie("refresh_token",
				tokenResp.RefreshToken.Token,
				int(h.Core.JWT.RefreshTokenExpiry),
				"/v1/auth/refresh", "", isProd, true,
			)
			w_resp.WriteSuccess(c, gin.H{"message": "Token refreshed successfully"})
			return
		}
		w_resp.WriteSuccess(c, tokenResp)
	}
}
