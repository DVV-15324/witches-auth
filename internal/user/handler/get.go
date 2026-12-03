package handler

import (
	"errors"
	utils "github.com/DVV-15324/witches-auth/internal/shared/utils"
	mapping "github.com/DVV-15324/witches-auth/internal/user/mapping"
	"time"

	w_resp "github.com/DVV-15324/witches/pkg/core/response"
	w_utils "github.com/DVV-15324/witches/pkg/core/utils"
	"github.com/gin-gonic/gin"
)

func (h *UserHandle) HandleGetAllUser() func(c *gin.Context) {
	return func(c *gin.Context) {
		req := w_utils.PaginationRequest{}
		// Bind JSON first
		if err := c.ShouldBindJSON(&req); err != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, w_resp.NewAppError(400, errors.New("invalid request body"), time.Now()))
			return
		}
		user, total, resp := h.UserUseCase.GetAllUser(c.Request.Context(), &req)
		if resp != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, resp)
			return
		}
		//Chuyển user từ model -> dto
		dto := mapping.FromDomainToDtoUserList(user)
		paginationResp := req.ToPaginationResponse(total)
		w_resp.WriteSuccessWithPagination(c, dto, &paginationResp)
	}
}

func (h *UserHandle) HandleGetUserById() func(c *gin.Context) {
	return func(c *gin.Context) {
		//uid := shared.DecodeFromBase58(id)
		sub := w_utils.GetSub(c.Request.Context(), h.Core.Config)
		uid := utils.DecodeFromBase58(sub)
		user, resp := h.UserUseCase.GetUserById(c.Request.Context(), uid.LocalID)
		if resp != nil {
			w_resp.WriteErrorWithLog(c, h.Core.Logger, h.Core.Config, resp)
			return
		}
		dto := mapping.FromDomainToDtoUser(user)
		w_resp.WriteSuccess(c, dto)
	}
}
