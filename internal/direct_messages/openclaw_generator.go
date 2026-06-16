package direct_messages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenClawAgentReplyGenerator struct {
	endpoint string
	token    string
	agentID  string
	client   *http.Client
}

type OpenClawAgentConfig struct {
	Endpoint string
	Token    string
	AgentID  string
	Timeout  time.Duration
}

func NewOpenClawAgentReplyGenerator(cfg OpenClawAgentConfig) *OpenClawAgentReplyGenerator {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &OpenClawAgentReplyGenerator{
		endpoint: cfg.Endpoint,
		token:    cfg.Token,
		agentID:  cfg.AgentID,
		client:   &http.Client{Timeout: timeout},
	}
}

func (g *OpenClawAgentReplyGenerator) Generate(ctx context.Context, req GenerateDirectMessageReplyRequest) (*GenerateDirectMessageReplyResult, error) {
	if g.endpoint == "" {
		return nil, fmt.Errorf("openclaw endpoint is empty")
	}
	payload := map[string]any{
		"agent_id":         g.agentID,
		"channel":          req.Provider + "_private_message",
		"session_id":       req.SessionID,
		"account_id":       req.AccountID,
		"external_user_id": req.ExternalUserID,
		"message":          req.UserMessage,
		"context": map[string]any{
			"provider":            req.Provider,
			"user_nickname":       req.UserNickname,
			"recent_messages":     req.RecentMessages,
			"source_post_title":   req.SourcePostTitle,
			"source_comment_text": req.SourceCommentText,
			"lead_intent":         req.LeadIntent,
			"guide_keyword":       req.GuideKeyword,
		},
		"constraints": map[string]any{
			"max_length":         req.Constraints.MaxLength,
			"tone":               req.Constraints.Tone,
			"no_url":             req.Constraints.NoURL,
			"no_wechat":          req.Constraints.NoWechat,
			"no_sensitive_words": req.Constraints.NoSensitiveWords,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal openclaw request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build openclaw request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if g.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+g.token)
	}
	resp, err := g.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("call openclaw agent: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read openclaw response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openclaw returned status %d", resp.StatusCode)
	}
	var decoded struct {
		ReplyText   string `json:"reply_text"`
		NeedHandoff bool   `json:"need_handoff"`
		Intent      string `json:"intent"`
		RiskLevel   string `json:"risk_level"`
	}
	if err := json.Unmarshal(respBody, &decoded); err != nil {
		return nil, fmt.Errorf("decode openclaw response: %w", err)
	}
	reply := strings.TrimSpace(decoded.ReplyText)
	if reply == "" {
		return nil, fmt.Errorf("openclaw returned empty reply")
	}
	riskLevel := decoded.RiskLevel
	if riskLevel == "" {
		riskLevel = RiskLevelLow
	}
	return &GenerateDirectMessageReplyResult{
		ReplyText:   reply,
		NeedHandoff: decoded.NeedHandoff,
		Intent:      decoded.Intent,
		RiskLevel:   riskLevel,
		GeneratedBy: GeneratedByOpenClaw,
		RawResponse: string(respBody),
	}, nil
}
