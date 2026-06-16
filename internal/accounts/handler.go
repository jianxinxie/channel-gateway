package accounts

import (
	"net/http"
	"strconv"

	"channel-gateway/internal/adapters"
	"channel-gateway/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service           *Service
	douyinRedirectURI string
}

func NewHandler(service *Service, douyinRedirectURI string) *Handler {
	return &Handler{service: service, douyinRedirectURI: douyinRedirectURI}
}

func (h *Handler) Register(router *gin.RouterGroup) {
	router.POST("/mock/accounts", h.createMockAccount)
	router.GET("/accounts", h.listAccounts)
	router.GET("/douyin/oauth/url", h.douyinOAuthURL)
	router.GET("/douyin/oauth/callback", h.douyinOAuthCallback)
}

func (h *Handler) createMockAccount(c *gin.Context) {
	var req CreateMockAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	account, err := h.service.CreateMockAccount(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "create_mock_account_failed", err.Error())
		return
	}
	response.Created(c, account)
}

func (h *Handler) listAccounts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	accounts, err := h.service.ListAccounts(c.Request.Context(), limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list_accounts_failed", err.Error())
		return
	}
	response.OK(c, accounts)
}

func (h *Handler) douyinOAuthURL(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	redirectURI := c.Query("redirect_uri")
	if redirectURI == "" {
		redirectURI = h.douyinRedirectURI
	}
	oauthURL, state, err := h.service.BuildOAuthURL(c.Request.Context(), adapters.ProviderDouyin, tenantID, redirectURI, c.Query("state"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "build_oauth_url_failed", err.Error())
		return
	}
	response.OK(c, gin.H{"url": oauthURL, "state": state})
}

func (h *Handler) douyinOAuthCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		response.Error(c, http.StatusBadRequest, "invalid_request", "code and state are required")
		return
	}
	account, err := h.service.HandleOAuthCallback(c.Request.Context(), adapters.ProviderDouyin, code, h.douyinRedirectURI, state)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "oauth_callback_failed", err.Error())
		return
	}
	response.Created(c, account)
}
