package handler

import (
	"errors"
	"github.com/DVV-15324/witches-auth/internal/auth/middleware"
	utils "github.com/DVV-15324/witches-auth/internal/shared/utils"
	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	w_utils "github.com/DVV-15324/witches/pkg/core/utils"
	"github.com/gin-gonic/gin"
	"time"
)

func (h *AuthHandle) HandleLogout() func(c *gin.Context) {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		reqCtx := w_utils.GetRequestContext(ctx, h.Core.Config)
		userID := utils.DecodeFromBase58(reqCtx.Sub).LocalID
		if userID == 0 {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
				w_resp.NewAppError(401, errors.New("invalid user"), time.Now()))
			return
		}
		extra, ok := w_utils.GetExtra[middleware.ExtraRQCxt](ctx, h.Core.Config)
		if !ok {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config,
				w_resp.NewAppError(401, errors.New("missing session context"), time.Now()))
			return
		}
		if err := h.UsecaseAuth.LogoutBySessionID(ctx, userID, extra.Sid); err != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, err)
			return
		}
		w_resp.WriteSuccess(c, gin.H{"message": "logout success"})
	}
}
