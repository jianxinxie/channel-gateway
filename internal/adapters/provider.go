package adapters

import (
	"context"
	"fmt"
	"sync"
	"time"
)

const (
	ProviderDouyin      = "douyin"
	ProviderXiaohongshu = "xiaohongshu"
)

type SocialProvider interface {
	Code() string

	BuildOAuthURL(ctx context.Context, req BuildOAuthURLRequest) (string, error)
	ExchangeCode(ctx context.Context, req ExchangeCodeRequest) (*TokenResult, error)
	RefreshToken(ctx context.Context, req RefreshTokenRequest) (*TokenResult, error)

	ListPosts(ctx context.Context, req ListPostsRequest) (*ListPostsResult, error)
	ListComments(ctx context.Context, req ListCommentsRequest) (*ListCommentsResult, error)

	ReplyComment(ctx context.Context, req ReplyCommentRequest) (*ReplyCommentResult, error)

	ParseWebhook(ctx context.Context, req ParseWebhookRequest) (*ParseWebhookResult, error)
	SendDirectMessage(ctx context.Context, req SendDirectMessageRequest) (*SendDirectMessageResult, error)
}

type Registry struct {
	mu        sync.RWMutex
	providers map[string]SocialProvider
}

func NewRegistry(providers ...SocialProvider) *Registry {
	registry := &Registry{providers: make(map[string]SocialProvider)}
	for _, provider := range providers {
		registry.Register(provider)
	}
	return registry
}

func (r *Registry) Register(provider SocialProvider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[provider.Code()] = provider
}

func (r *Registry) Get(code string) (SocialProvider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	provider, ok := r.providers[code]
	if !ok {
		return nil, fmt.Errorf("provider %q not registered", code)
	}
	return provider, nil
}

type BuildOAuthURLRequest struct {
	TenantID    string
	RedirectURI string
	State       string
}

type ExchangeCodeRequest struct {
	Code        string
	RedirectURI string
}

type RefreshTokenRequest struct {
	RefreshToken string
}

type TokenResult struct {
	AccessToken       string
	RefreshToken      string
	ExpiresAt         time.Time
	ExternalAccountID string
	AccountName       string
	Scopes            []string
}

type ListPostsRequest struct {
	AccountID   string
	AccessToken string
	Cursor      string
	Limit       int
}

type PostItem struct {
	ExternalPostID string
	Title          string
	CoverURL       string
	PostURL        string
	PublishedAt    time.Time
	RawPayload     map[string]any
}

type ListPostsResult struct {
	Items      []PostItem
	NextCursor string
	HasMore    bool
}

type ListCommentsRequest struct {
	AccountID      string
	AccessToken    string
	ExternalPostID string
	Cursor         string
	Limit          int
}

type CommentItem struct {
	ExternalCommentID       string
	ParentExternalCommentID string
	ExternalUserID          string
	UserNickname            string
	Content                 string
	CommentedAt             time.Time
	RawPayload              map[string]any
}

type ListCommentsResult struct {
	Items      []CommentItem
	NextCursor string
	HasMore    bool
}

type ReplyCommentRequest struct {
	AccountID         string
	AccessToken       string
	ExternalPostID    string
	ExternalCommentID string
	ReplyText         string
}

type ReplyCommentResult struct {
	ExternalReplyID string
	RawPayload      map[string]any
}

type ParseWebhookRequest struct {
	Headers map[string]string
	Body    []byte
}

type ParseWebhookResult struct {
	Events []WebhookEvent
}

type WebhookEvent struct {
	EventID        string
	Provider       string
	EventType      string
	AccountID      string
	ExternalUserID string
	UserNickname   string
	Content        string
	RawPayload     map[string]any
	CreatedAt      time.Time
}

type SendDirectMessageRequest struct {
	AccountID      string
	AccessToken    string
	ExternalUserID string
	MessageType    string
	Content        string
}

type SendDirectMessageResult struct {
	ExternalMessageID string
	RawPayload        map[string]any
}
