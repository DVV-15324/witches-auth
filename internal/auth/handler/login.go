package handler

import (
	"errors"
	dtoAuth "github.com/DVV-15324/witches-auth/internal/auth/dto/request"
	mapping "github.com/DVV-15324/witches-auth/internal/auth/mapping"
	w_easyjson "github.com/DVV-15324/witches/pkg/core/easyjson"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

func (h *AuthHandle) HandleLogin() func(c *gin.Context) {
	return func(c *gin.Context) {
		var data dtoAuth.Login
		if err := w_easyjson.BindJSON(c, &data); err != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, w_resp.NewAppError(400, errors.New("invalid request body"), time.Now()))
			return
		}
		err_valid := data.Validate()
		if err_valid != nil {
			resq := w_resp.NewAppError(401, err_valid, time.Now())
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, resq)
			return
		}
		domain, jwk := mapping.FromLoginToDomainAuth(&data)
		ipAddress, userAgent, locale, timeZone := h.Core.Helper.GetInfo(c)
		claims, resq := h.UsecaseAuth.Login(c.Request.Context(), domain, jwk, ipAddress, userAgent, locale, timeZone)
		if resq != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, resq)
			return
		}
		platform := c.GetHeader("X-Client-Platform")
		if platform == "web" {
			// Với Web: Set HttpOnly Cookie cho cả Access và Refresh Token
			// Nếu chạy localhost không có HTTPS, cờ Secure phải để là false)
			isProduction := h.Core.Config.Env == "production"
			c.SetSameSite(http.SameSiteStrictMode)
			c.SetCookie("access_token", claims.AccessToken.Token,
				int(h.Core.JWT.AccessTokenExpiry), "/", "", // Domain ("localhost")
				isProduction, // Secure (true nếu là HTTPS/Production)
				true,         // HttpOnly
			)
			c.SetCookie("refresh_token", claims.RefreshToken.Token,
				int(h.Core.JWT.RefreshTokenExpiry),
				"/v1/auth/refresh", "",
				isProduction,
				true,
			)
			w_resp.WriteSuccess(c, gin.H{"message": "Login successful"})
			return
		}
		w_resp.WriteSuccess(c, claims)
	}
}
