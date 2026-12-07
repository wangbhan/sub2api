package handler

import (
	"context"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *APIKeyHandler) EnterpriseDashboard(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		before, err := strconv.ParseInt(c.DefaultQuery("before", "0"), 10, 64)
		if err != nil || before < 0 {
			return nil, service.ErrEnterpriseInput
		}
		return h.apiKeyService.EnterpriseDashboard(ctx, userID, before)
	})
}

func (h *APIKeyHandler) CreateEnterprise(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		var req struct {
			Name string `json:"name" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			return nil, service.ErrEnterpriseInput
		}
		return nil, h.apiKeyService.CreateEnterprise(ctx, userID, req.Name)
	})
}

func (h *APIKeyHandler) CreateEnterpriseInvite(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		var req struct {
			Email string `json:"email" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			return nil, service.ErrEnterpriseInput
		}
		token, err := h.apiKeyService.CreateEnterpriseInvite(ctx, userID, req.Email)
		return gin.H{"token": token}, err
	})
}

func (h *APIKeyHandler) AcceptEnterpriseInvite(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		var req struct {
			Token string `json:"token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			return nil, service.ErrEnterpriseInvite
		}
		return nil, h.apiKeyService.AcceptEnterpriseInvite(ctx, userID, req.Token)
	})
}

func (h *APIKeyHandler) SetEnterpriseMemberStatus(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		var req struct {
			Status string `json:"status" binding:"required"`
		}
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 || c.ShouldBindJSON(&req) != nil {
			return nil, service.ErrEnterpriseInput
		}
		return nil, h.apiKeyService.SetEnterpriseMemberStatus(ctx, userID, id, req.Status)
	})
}

func (h *APIKeyHandler) SetEnterpriseGroup(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		var req struct {
			Enabled *bool `json:"enabled" binding:"required"`
		}
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 || c.ShouldBindJSON(&req) != nil {
			return nil, service.ErrEnterpriseInput
		}
		return nil, h.apiKeyService.SetEnterpriseGroup(ctx, userID, id, *req.Enabled)
	})
}

func withEnterpriseSubject(c *gin.Context, action func(context.Context, int64) (any, error)) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	result, err := action(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}
