package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *APIKeyHandler) AdminEnterpriseAccount(c *gin.Context) {
	if c.GetString("auth_method") != "jwt" {
		response.ErrorFrom(c, service.ErrEnterpriseAccess)
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, service.ErrEnterpriseInput)
		return
	}
	var enabled bool
	if c.Request.Method == http.MethodGet {
		enabled, err = h.apiKeyService.GetEnterpriseAccount(c.Request.Context(), id)
	} else {
		var req struct {
			Enabled *bool `json:"enabled" binding:"required"`
		}
		if c.ShouldBindJSON(&req) != nil {
			response.ErrorFrom(c, service.ErrEnterpriseInput)
			return
		}
		enabled = *req.Enabled
		err = h.apiKeyService.SetEnterpriseAccount(c.Request.Context(), id, enabled)
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"enabled": enabled})
}

func (h *APIKeyHandler) ListReceivedEnterpriseKeys(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		return h.apiKeyService.ListReceivedEnterpriseKeys(ctx, userID)
	})
}

func (h *APIKeyHandler) EnterpriseDashboard(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		before, err := strconv.ParseInt(c.DefaultQuery("before", "0"), 10, 64)
		if err != nil || before < 0 {
			return nil, service.ErrEnterpriseInput
		}
		return h.apiKeyService.EnterpriseDashboard(ctx, userID, before)
	})
}

func (h *APIKeyHandler) EnterpriseUsage(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		page, size := response.ParsePagination(c)
		filter := service.EnterpriseUsageFilter{Limit: size, Offset: (page - 1) * size}
		if ids := c.Query("user_ids"); ids != "" {
			for _, raw := range strings.Split(ids, ",") {
				id, err := strconv.ParseInt(raw, 10, 64)
				if err != nil || id <= 0 {
					return nil, service.ErrEnterpriseInput
				}
				filter.UserIDs = append(filter.UserIDs, id)
			}
		}
		userTZ := c.Query("timezone")
		if userTZ == "Local" {
			userTZ = ""
		}
		filter.Timezone = timezone.NowInUserLocation(userTZ).Location()
		if raw := c.Query("start_date"); raw != "" {
			start, err := timezone.ParseInUserLocation("2006-01-02", raw, userTZ)
			if err != nil {
				return nil, service.ErrEnterpriseInput
			}
			filter.Start = &start
		}
		if raw := c.Query("end_date"); raw != "" {
			end, err := timezone.ParseInUserLocation("2006-01-02", raw, userTZ)
			if err != nil || (filter.Start != nil && end.Before(*filter.Start)) {
				return nil, service.ErrEnterpriseInput
			}
			end = end.AddDate(0, 0, 1)
			filter.End = &end
		}
		return h.apiKeyService.EnterpriseUsage(ctx, userID, filter)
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
		return nil, h.apiKeyService.CreateEnterpriseInvite(ctx, userID, req.Email)
	})
}

func (h *APIKeyHandler) RespondToEnterpriseInvite(c *gin.Context) {
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		var req struct {
			Accept *bool `json:"accept" binding:"required"`
		}
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 || c.ShouldBindJSON(&req) != nil {
			return nil, service.ErrEnterpriseInvite
		}
		return nil, h.apiKeyService.RespondToEnterpriseInvite(ctx, userID, id, *req.Accept)
	})
}

func (h *APIKeyHandler) EnterpriseKeySecret(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	withEnterpriseSubject(c, func(ctx context.Context, userID int64) (any, error) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			return nil, service.ErrEnterpriseInput
		}
		key, err := h.apiKeyService.GetEnterpriseKeySecret(ctx, userID, id)
		return gin.H{"key": key}, err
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
