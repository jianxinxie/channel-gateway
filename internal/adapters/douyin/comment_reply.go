package douyin

import (
	"context"
	"errors"
	"fmt"

	"channel-gateway/internal/adapters"
)

func (p *MockProvider) ReplyComment(ctx context.Context, req adapters.ReplyCommentRequest) (*adapters.ReplyCommentResult, error) {
	if p.failSend {
		return nil, errors.New("mock douyin reply comment failed")
	}
	return &adapters.ReplyCommentResult{
		ExternalReplyID: fmt.Sprintf("mock_reply_%s", req.ExternalCommentID),
		RawPayload: map[string]any{
			"mock":                true,
			"external_post_id":    req.ExternalPostID,
			"external_comment_id": req.ExternalCommentID,
			"reply_text":          req.ReplyText,
		},
	}, nil
}
