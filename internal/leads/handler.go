package leads

import (
	"net/http"
	"strconv"

	"channel-gateway/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(router *gin.RouterGroup) {
	router.GET("/leads", h.list)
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
		Limit:     limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_leads_failed", err.Error())
		return
	}
	response.OK(c, items)
}
