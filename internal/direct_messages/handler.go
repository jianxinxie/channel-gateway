package direct_messages

import (
	"io"
	"net/http"
	"strconv"

	"channel-gateway/internal/adapters"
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
	router.POST("/webhooks/douyin", h.douyinWebhook)
	router.POST("/mock/direct-messages", h.mockDirectMessage)
	router.GET("/direct-message-sessions", h.listSessions)
	router.GET("/direct-message-sessions/:session_id/messages", h.listMessages)
	router.GET("/direct-message-reply-tasks", h.listReplyTasks)
	router.POST("/direct-message-sessions/:session_id/handoff", h.handoff)
	router.POST("/direct-message-sessions/:session_id/enable-bot", h.enableBot)
}

func (h *Handler) douyinWebhook(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "read_webhook_body_failed", err.Error())
		return
	}
	headers := map[string]string{}
	for key, values := range c.Request.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	result, err := h.service.HandleProviderWebhook(c.Request.Context(), adapters.ProviderDouyin, headers, body)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "handle_douyin_webhook_failed", err.Error())
		return
	}
	response.OK(c, result)
}

func (h *Handler) mockDirectMessage(c *gin.Context) {
	var req MockDirectMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	result, err := h.service.HandleMockDirectMessage(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "handle_mock_direct_message_failed", err.Error())
		return
	}
	response.Created(c, result)
}

func (h *Handler) listSessions(c *gin.Context) {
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
	items, err := h.service.ListSessions(c.Request.Context(), SessionListFilter{
		AccountID: accountID,
		Status:    c.Query("status"),
		Limit:     limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_direct_message_sessions_failed", err.Error())
		return
	}
	response.OK(c, items)
}

func (h *Handler) listMessages(c *gin.Context) {
	sessionID, err := uuid.Parse(c.Param("session_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_session_id", err.Error())
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	items, err := h.service.ListMessages(c.Request.Context(), sessionID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_direct_messages_failed", err.Error())
		return
	}
	response.OK(c, items)
}

func (h *Handler) listReplyTasks(c *gin.Context) {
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
	items, err := h.service.ListReplyTasks(c.Request.Context(), ReplyTaskListFilter{
		AccountID: accountID,
		Status:    c.Query("status"),
		Limit:     limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_direct_message_reply_tasks_failed", err.Error())
		return
	}
	response.OK(c, items)
}

func (h *Handler) handoff(c *gin.Context) {
	sessionID, err := uuid.Parse(c.Param("session_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_session_id", err.Error())
		return
	}
	if err := h.service.Handoff(c.Request.Context(), sessionID, "已人工接管当前会话"); err != nil {
		response.Error(c, http.StatusInternalServerError, "handoff_session_failed", err.Error())
		return
	}
	response.OK(c, gin.H{"session_id": sessionID.String(), "status": SessionStatusHandoff})
}

func (h *Handler) enableBot(c *gin.Context) {
	sessionID, err := uuid.Parse(c.Param("session_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_session_id", err.Error())
		return
	}
	if err := h.service.EnableBot(c.Request.Context(), sessionID); err != nil {
		response.Error(c, http.StatusInternalServerError, "enable_bot_failed", err.Error())
		return
	}
	response.OK(c, gin.H{"session_id": sessionID.String(), "bot_enabled": true})
}
