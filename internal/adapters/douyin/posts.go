package douyin

import (
	"context"
	"time"

	"channel-gateway/internal/adapters"
)

func (p *MockProvider) ListPosts(ctx context.Context, req adapters.ListPostsRequest) (*adapters.ListPostsResult, error) {
	now := p.now()
	limit := req.Limit
	if limit <= 0 || limit > 20 {
		limit = 2
	}
	items := []adapters.PostItem{
		{
			ExternalPostID: "mock_post_001",
			Title:          "课程咨询 Mock 作品",
			CoverURL:       "https://example.com/mock-cover-001.jpg",
			PostURL:        "https://example.com/mock-post-001",
			PublishedAt:    now.Add(-48 * time.Hour),
			RawPayload: map[string]any{
				"mock": true,
				"rank": 1,
			},
		},
		{
			ExternalPostID: "mock_post_002",
			Title:          "资料领取 Mock 作品",
			CoverURL:       "https://example.com/mock-cover-002.jpg",
			PostURL:        "https://example.com/mock-post-002",
			PublishedAt:    now.Add(-24 * time.Hour),
			RawPayload: map[string]any{
				"mock": true,
				"rank": 2,
			},
		},
	}
	if limit < len(items) {
		items = items[:limit]
	}
	return &adapters.ListPostsResult{Items: items}, nil
}
