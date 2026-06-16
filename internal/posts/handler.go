package posts

import (
	"net/http"

	"channel-gateway/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(router *gin.RouterGroup) {
	router.POST("/accounts/:account_id/sync-posts", h.syncPosts)
}

func (h *Handler) syncPosts(c *gin.Context) {
	accountID, err := uuid.Parse(c.Param("account_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_account_id", err.Error())
		return
	}
	result, err := h.service.SyncPosts(c.Request.Context(), accountID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "sync_posts_failed", err.Error())
		return
	}
	response.OK(c, result)
}
