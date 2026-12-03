package middleware

import (
	"context"
	"errors"
	"github.com/DVV-15324/witches-auth/cmd/server/core"
	utils "github.com/DVV-15324/witches-auth/internal/shared/utils"
	"net/url"
	"time"

	pkg "github.com/DVV-15324/witches-auth/pkg"
	w_dpop "github.com/DVV-15324/witches-auth/pkg/dpop"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"github.com/DVV-15324/witches/pkg/core/response/logger"
	w_utils "github.com/DVV-15324/witches/pkg/core/utils"
	"github.com/gin-gonic/gin"
)

type JWTService interface {
	ParseToken(ctx context.Context, token string) (*pkg.JwtClaims, error)
}

type SessionService interface {
	ValidateSession(ctx context.Context, userID int64, jkt string, sessionID string, accessToken string) (*pkg.SessionCache, error)
	UpdateLastActiveBySessionID(ctx context.Context, userID int64, sessionID string) error
}

type AuthDependencies struct {
	JWT            JWTService
	Session        SessionService
	Logger         *logger.ModelLogger
	Core           *core.CoreServices
	NonceValidator func(string) error
	ReplayCache    w_dpop.ReplayCache
}

func AuthMiddleware(deps AuthDependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var SessionID string
		var SessionJKT string
		accessToken, dpopProof, err := ExtractToken(c)
		if err != nil {
			resp := w_resp.NewAppError(401, err, time.Now())
			w_resp.WriteErrorWithLog(c, deps.Logger, deps.Core.Config, resp)
			c.Abort()
			return
		}
		claims, errResp := deps.JWT.ParseToken(c.Request.Context(), accessToken)
		if errResp != nil {
			resp := w_resp.NewAppError(401, errResp, time.Now())
			w_resp.WriteErrorWithLog(c, deps.Logger, deps.Core.Config, resp)
			c.Abort()
			return
		}
		UID := utils.DecodeFromBase58(claims.Subject)
		userID := UID.LocalID
		if userID == 0 {
			resp := w_resp.NewAppError(401, errors.New("Error: invalid user ID in token"), time.Now())
			w_resp.WriteErrorWithLog(c, deps.Logger, deps.Core.Config, resp)
			c.Abort()
			return
		}
		platform := c.GetHeader("X-Client-Platform")
		if platform != "web" {
			jkt := claims.GetJKT()
			if jkt == "" {
				resp := w_resp.NewAppError(401, errors.New("Token missing claim"), time.Now())
				w_resp.WriteErrorWithLog(c, deps.Logger, deps.Core.Config, resp)
				c.Abort()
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
			verified, errVerify := w_dpop.VerifyProof(
				c.Request.Context(),
				w_dpop.VerifyOptions{
					Proof:          dpopProof,
					AccessToken:    accessToken,
					Method:         c.Request.Method,
					URI:            htu,
					ExpectedJKT:    jkt,
					ClockSkew:      5 * time.Second,
					NonceValidator: deps.NonceValidator,
					ReplayCache:    deps.ReplayCache,
				},
			)
			if errVerify != nil {
				if errors.Is(errVerify, w_dpop.ErrNonceRequired) ||
					errors.Is(errVerify, w_dpop.ErrInvalidNonce) ||
					errors.Is(errVerify, w_dpop.ErrNonceExpired) {
					c.Header("DPoP-Nonce", w_dpop.GenerateSignedNonce([]byte(deps.Core.DPoPNonceSecret)))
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
			SessionJKT = verified.JKT
			SessionID = claims.GetSID()
		} else {
			sessionID := claims.GetSID()
			if sessionID == "" {
				resp := w_resp.NewAppError(401, errors.New("Token missing claim"), time.Now())
				w_resp.WriteErrorWithLog(c, deps.Logger, deps.Core.Config, resp)
				c.Abort()
				return
			}
			SessionID = sessionID
			SessionJKT = ""
		}
		if _, err := deps.Session.ValidateSession(c.Request.Context(), userID, SessionJKT, SessionID, accessToken); err != nil {
			resp := w_resp.NewAppError(401, err, time.Now())
			w_resp.WriteErrorWithLog(c, deps.Logger, deps.Core.Config, resp)
			c.Abort()
			return
		}
		go func() {
			ctxBg, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			deps.Session.UpdateLastActiveBySessionID(ctxBg, userID, SessionID)
		}()
		reqCtx := w_utils.NewRequestContext(claims.Subject, claims.ID)
		extraRQCxt := ExtraRQCxt{Sid: SessionID}
		reqCtx.SetExtra(extraRQCxt)
		ctx := w_utils.SaveRequestContext(c.Request.Context(), reqCtx, deps.Core.Config)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
