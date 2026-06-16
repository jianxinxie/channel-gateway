package douyin

import (
	"context"
	"fmt"
	"time"

	"channel-gateway/internal/adapters"
)

func (p *MockProvider) ListComments(ctx context.Context, req adapters.ListCommentsRequest) (*adapters.ListCommentsResult, error) {
	now := p.now()
	postID := req.ExternalPostID
	items := []adapters.CommentItem{
		mockComment(postID, "price", "mock_user_price", "小明", "多少钱？", now.Add(-50*time.Minute)),
		mockComment(postID, "signup", "mock_user_signup", "小红", "怎么报名？", now.Add(-40*time.Minute)),
		mockComment(postID, "resource", "mock_user_resource", "小李", "有资料吗？", now.Add(-30*time.Minute)),
		mockComment(postID, "purchase", "mock_user_purchase", "小周", "怎么买？", now.Add(-20*time.Minute)),
		mockComment(postID, "risk", "mock_user_risk", "小王", "这个是不是骗人的？", now.Add(-10*time.Minute)),
	}
	return &adapters.ListCommentsResult{Items: items}, nil
}

func mockComment(postID, kind, externalUserID, nickname, content string, commentedAt time.Time) adapters.CommentItem {
	return adapters.CommentItem{
		ExternalCommentID: fmt.Sprintf("%s_%s", postID, kind),
		ExternalUserID:    externalUserID,
		UserNickname:      nickname,
		Content:           content,
		CommentedAt:       commentedAt,
		RawPayload: map[string]any{
			"mock":             true,
			"external_post_id": postID,
			"kind":             kind,
		},
	}
}
