package comments

import (
	"net/http"
	"strconv"

	"channel-gateway/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
	repo    *Repository
}

func NewHandler(service *Service, repo *Repository) *Handler {
	return &Handler{service: service, repo: repo}
}

func (h *Handler) Register(router *gin.RouterGroup) {
	router.POST("/accounts/:account_id/sync-comments", h.syncComments)
	router.GET("/comments", h.list)
}

func (h *Handler) syncComments(c *gin.Context) {
	accountID, err := uuid.Parse(c.Param("account_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_account_id", err.Error())
		return
	}
	result, err := h.service.SyncComments(c.Request.Context(), accountID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "sync_comments_failed", err.Error())
		return
	}
	response.OK(c, result)
}

func (h *Handler) list(c *gin.Context) {
	var accountID *uuid.UUID
	if raw := c.Query("account_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_account_id", err.Error())
			return
		}
		accountID = &parsed
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	items, err := h.repo.List(c.Request.Context(), ListFilter{
		AccountID: accountID,
		Status:    c.Query("status"),
		Intent:    c.Query("intent"),
		Limit:     limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_comments_failed", err.Error())
		return
	}
	response.OK(c, items)
}
