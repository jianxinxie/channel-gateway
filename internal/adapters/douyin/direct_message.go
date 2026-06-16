package douyin

import (
	"context"
	"errors"
	"fmt"

	"channel-gateway/internal/adapters"
)

func (p *MockProvider) SendDirectMessage(ctx context.Context, req adapters.SendDirectMessageRequest) (*adapters.SendDirectMessageResult, error) {
	if p.failSend {
		return nil, errors.New("mock douyin direct message send failed")
	}
	return &adapters.SendDirectMessageResult{
		ExternalMessageID: fmt.Sprintf("mock_dm_%s", req.ExternalUserID),
		RawPayload: map[string]any{
			"mock":             true,
			"external_user_id": req.ExternalUserID,
			"message_type":     req.MessageType,
			"content":          req.Content,
		},
	}, nil
}
