package douyin

import (
	"context"
	"encoding/json"
	"time"

	"channel-gateway/internal/adapters"
)

type mockWebhookPayload struct {
	EventID        string         `json:"event_id"`
	EventType      string         `json:"event_type"`
	AccountID      string         `json:"account_id"`
	ExternalUserID string         `json:"external_user_id"`
	UserNickname   string         `json:"user_nickname"`
	Content        string         `json:"content"`
	CreatedAt      *time.Time     `json:"created_at"`
	RawPayload     map[string]any `json:"raw_payload"`
}

func (p *MockProvider) ParseWebhook(ctx context.Context, req adapters.ParseWebhookRequest) (*adapters.ParseWebhookResult, error) {
	var payload mockWebhookPayload
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil, err
	}
	createdAt := p.now()
	if payload.CreatedAt != nil {
		createdAt = payload.CreatedAt.UTC()
	}
	eventType := payload.EventType
	if eventType == "" {
		eventType = "direct_message.received"
	}
	eventID := payload.EventID
	if eventID == "" {
		eventID = "mock_event_" + createdAt.Format("20060102150405")
	}
	raw := payload.RawPayload
	if raw == nil {
		raw = map[string]any{"mock": true}
	}
	return &adapters.ParseWebhookResult{
		Events: []adapters.WebhookEvent{
			{
				EventID:        eventID,
				Provider:       p.Code(),
				EventType:      eventType,
				AccountID:      payload.AccountID,
				ExternalUserID: payload.ExternalUserID,
				UserNickname:   payload.UserNickname,
				Content:        payload.Content,
				RawPayload:     raw,
				CreatedAt:      createdAt,
			},
		},
	}, nil
}
