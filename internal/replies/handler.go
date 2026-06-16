package replies

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"channel-gateway/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	repo   *Repository
	outbox ReplyOutboxCreator
}

type ReplyOutboxCreator interface {
	CreateReplyCommentJob(ctx context.Context, replyTaskID uuid.UUID) error
}

func NewHandler(repo *Repository, outbox ReplyOutboxCreator) *Handler {
	return &Handler{repo: repo, outbox: outbox}
}

func (h *Handler) Register(router *gin.RouterGroup) {
	router.GET("/reply-rules", h.listRules)
	router.POST("/reply-rules", h.createRule)
	router.PUT("/reply-rules/:id", h.updateRule)
	router.POST("/reply-rules/:id/enable", h.enableRule)
	router.POST("/reply-rules/:id/disable", h.disableRule)

	router.GET("/reply-tasks", h.listTasks)
	router.POST("/reply-tasks/:id/approve", h.approve)
	router.POST("/reply-tasks/:id/skip", h.skip)
}

type ruleRequest struct {
	TenantID      string `json:"tenant_id"`
	Name          string `json:"name"`
	Provider      string `json:"provider"`
	Keywords      string `json:"keywords"`
	Intent        string `json:"intent"`
	ReplyTemplate string `json:"reply_template"`
	Priority      int    `json:"priority"`
	Enabled       *bool  `json:"enabled"`
}

func (h *Handler) listRules(c *gin.Context) {
	var tenantID *uuid.UUID
	if raw := c.Query("tenant_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_tenant_id", err.Error())
			return
		}
		tenantID = &parsed
	}
	var enabled *bool
	if raw := c.Query("enabled"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "invalid_enabled", err.Error())
			return
		}
		enabled = &parsed
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	items, err := h.repo.ListRules(c.Request.Context(), RuleListFilter{
		TenantID: tenantID,
		Provider: strings.TrimSpace(c.Query("provider")),
		Intent:   strings.TrimSpace(c.Query("intent")),
		Enabled:  enabled,
		Limit:    limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_reply_rules_failed", err.Error())
		return
	}
	response.OK(c, items)
}

func (h *Handler) createRule(c *gin.Context) {
	var req ruleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_rule", err.Error())
		return
	}
	rule, err := req.toCreateRule()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_rule", err.Error())
		return
	}
	if err := h.repo.CreateRule(c.Request.Context(), rule); err != nil {
		response.Error(c, http.StatusInternalServerError, "create_reply_rule_failed", err.Error())
		return
	}
	response.Created(c, rule)
}

func (h *Handler) updateRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_rule_id", err.Error())
		return
	}
	existing, err := h.repo.GetRuleByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "reply_rule_not_found", err.Error())
		return
	}
	var req ruleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_rule", err.Error())
		return
	}
	if err := req.applyUpdate(existing); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_rule", err.Error())
		return
	}
	if err := h.repo.UpdateRule(c.Request.Context(), existing); err != nil {
		response.Error(c, http.StatusInternalServerError, "update_reply_rule_failed", err.Error())
		return
	}
	updated, err := h.repo.GetRuleByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get_reply_rule_failed", err.Error())
		return
	}
	response.OK(c, updated)
}

func (h *Handler) enableRule(c *gin.Context) {
	h.setRuleEnabled(c, true)
}

func (h *Handler) disableRule(c *gin.Context) {
	h.setRuleEnabled(c, false)
}

func (h *Handler) setRuleEnabled(c *gin.Context, enabled bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_rule_id", err.Error())
		return
	}
	if _, err := h.repo.GetRuleByID(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusNotFound, "reply_rule_not_found", err.Error())
		return
	}
	if err := h.repo.SetRuleEnabled(c.Request.Context(), id, enabled); err != nil {
		response.Error(c, http.StatusInternalServerError, "set_reply_rule_enabled_failed", err.Error())
		return
	}
	updated, err := h.repo.GetRuleByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get_reply_rule_failed", err.Error())
		return
	}
	response.OK(c, updated)
}

func (req ruleRequest) toCreateRule() (*ReplyRule, error) {
	tenantID, err := uuid.Parse(strings.TrimSpace(req.TenantID))
	if err != nil {
		return nil, err
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	rule := &ReplyRule{
		TenantID:      tenantID,
		Name:          strings.TrimSpace(req.Name),
		Provider:      strings.TrimSpace(req.Provider),
		Keywords:      strings.TrimSpace(req.Keywords),
		Intent:        strings.TrimSpace(req.Intent),
		ReplyTemplate: strings.TrimSpace(req.ReplyTemplate),
		Priority:      req.Priority,
		Enabled:       enabled,
	}
	if err := validateRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (req ruleRequest) applyUpdate(rule *ReplyRule) error {
	rule.Name = strings.TrimSpace(req.Name)
	rule.Provider = strings.TrimSpace(req.Provider)
	rule.Keywords = strings.TrimSpace(req.Keywords)
	rule.Intent = strings.TrimSpace(req.Intent)
	rule.ReplyTemplate = strings.TrimSpace(req.ReplyTemplate)
	rule.Priority = req.Priority
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}
	return validateRule(rule)
}

func validateRule(rule *ReplyRule) error {
	if rule.Name == "" {
		return errRuleValidation("rule name is required")
	}
	if rule.ReplyTemplate == "" {
		return errRuleValidation("reply template is required")
	}
	if rule.Priority <= 0 {
		rule.Priority = 100
	}
	return nil
}

type errRuleValidation string

func (e errRuleValidation) Error() string {
	return string(e)
}

func (h *Handler) listTasks(c *gin.Context) {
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
	items, err := h.repo.ListTasks(c.Request.Context(), ListFilter{
		AccountID: accountID,
		Status:    c.Query("status"),
		Limit:     limit,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_reply_tasks_failed", err.Error())
		return
	}
	response.OK(c, items)
}

func (h *Handler) approve(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_task_id", err.Error())
		return
	}
	task, err := h.repo.GetTaskByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "reply_task_not_found", err.Error())
		return
	}
	if task.RiskLevel != RiskLevelLow {
		response.Error(c, http.StatusBadRequest, "reply_task_requires_manual_review", "risk level is not low")
		return
	}
	if err := h.repo.ApproveTask(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, "approve_reply_task_failed", err.Error())
		return
	}
	if h.outbox != nil {
		if err := h.outbox.CreateReplyCommentJob(c.Request.Context(), id); err != nil {
			response.Error(c, http.StatusInternalServerError, "create_reply_outbox_failed", err.Error())
			return
		}
	}
	updated, err := h.repo.GetTaskByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get_reply_task_failed", err.Error())
		return
	}
	response.OK(c, updated)
}

func (h *Handler) skip(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_reply_task_id", err.Error())
		return
	}
	if err := h.repo.SkipTask(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, "skip_reply_task_failed", err.Error())
		return
	}
	updated, err := h.repo.GetTaskByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get_reply_task_failed", err.Error())
		return
	}
	response.OK(c, updated)
}
