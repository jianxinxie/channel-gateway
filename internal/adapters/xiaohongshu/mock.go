package xiaohongshu

import (
	"context"
	"errors"
	"time"

	"channel-gateway/internal/adapters"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) Code() string {
	return "xiaohongshu"
}

func (p *MockProvider) BuildOAuthURL(ctx context.Context, req adapters.BuildOAuthURLRequest) (string, error) {
	return "mock://xiaohongshu/oauth?state=" + req.State, nil
}

func (p *MockProvider) ExchangeCode(ctx context.Context, req adapters.ExchangeCodeRequest) (*adapters.TokenResult, error) {
	return &adapters.TokenResult{
		AccessToken:       "mock_xhs_access_token_" + req.Code,
		RefreshToken:      "mock_xhs_refresh_token_" + req.Code,
		ExpiresAt:         time.Now().UTC().Add(24 * time.Hour),
		ExternalAccountID: "mock_xhs_account_" + req.Code,
		AccountName:       "测试小红书号",
		Scopes:            []string{"mock"},
	}, nil
}

func (p *MockProvider) RefreshToken(ctx context.Context, req adapters.RefreshTokenRequest) (*adapters.TokenResult, error) {
	return &adapters.TokenResult{
		AccessToken:  "mock_xhs_access_token_refreshed",
		RefreshToken: req.RefreshToken,
		ExpiresAt:    time.Now().UTC().Add(24 * time.Hour),
		Scopes:       []string{"mock"},
	}, nil
}

func (p *MockProvider) ListPosts(ctx context.Context, req adapters.ListPostsRequest) (*adapters.ListPostsResult, error) {
	return &adapters.ListPostsResult{Items: []adapters.PostItem{}}, nil
}

func (p *MockProvider) ListComments(ctx context.Context, req adapters.ListCommentsRequest) (*adapters.ListCommentsResult, error) {
	return &adapters.ListCommentsResult{Items: []adapters.CommentItem{}}, nil
}

func (p *MockProvider) ReplyComment(ctx context.Context, req adapters.ReplyCommentRequest) (*adapters.ReplyCommentResult, error) {
	return nil, errors.New("xiaohongshu mock reply comment is not implemented")
}

func (p *MockProvider) ParseWebhook(ctx context.Context, req adapters.ParseWebhookRequest) (*adapters.ParseWebhookResult, error) {
	return &adapters.ParseWebhookResult{Events: []adapters.WebhookEvent{}}, nil
}

func (p *MockProvider) SendDirectMessage(ctx context.Context, req adapters.SendDirectMessageRequest) (*adapters.SendDirectMessageResult, error) {
	return nil, errors.New("xiaohongshu mock direct message is not implemented")
}
