package douyin

import (
	"context"
	"net/url"
	"time"

	"channel-gateway/internal/adapters"
)

func (p *MockProvider) BuildOAuthURL(ctx context.Context, req adapters.BuildOAuthURLRequest) (string, error) {
	values := url.Values{}
	values.Set("client_key", "mock_douyin_client")
	values.Set("response_type", "code")
	values.Set("scope", "user_info,video.list,comment.list,comment.reply,im.message")
	values.Set("redirect_uri", req.RedirectURI)
	values.Set("state", req.State)
	values.Set("tenant_id", req.TenantID)
	return "https://open.douyin.com/platform/oauth/connect/?" + values.Encode(), nil
}

func (p *MockProvider) ExchangeCode(ctx context.Context, req adapters.ExchangeCodeRequest) (*adapters.TokenResult, error) {
	now := p.now()
	return &adapters.TokenResult{
		AccessToken:       "mock_douyin_access_token_" + req.Code,
		RefreshToken:      "mock_douyin_refresh_token_" + req.Code,
		ExpiresAt:         now.Add(24 * time.Hour),
		ExternalAccountID: "mock_douyin_account_" + req.Code,
		AccountName:       "测试抖音号",
		Scopes:            []string{"user_info", "video.list", "comment.list", "comment.reply", "im.message"},
	}, nil
}

func (p *MockProvider) RefreshToken(ctx context.Context, req adapters.RefreshTokenRequest) (*adapters.TokenResult, error) {
	now := p.now()
	return &adapters.TokenResult{
		AccessToken:  "mock_douyin_access_token_refreshed",
		RefreshToken: req.RefreshToken,
		ExpiresAt:    now.Add(24 * time.Hour),
		Scopes:       []string{"user_info", "video.list", "comment.list", "comment.reply", "im.message"},
	}, nil
}
