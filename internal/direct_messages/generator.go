package direct_messages

import (
	"context"
	"time"
)

type DirectMessageReplyGenerator interface {
	Generate(ctx context.Context, req GenerateDirectMessageReplyRequest) (*GenerateDirectMessageReplyResult, error)
}

type GenerateDirectMessageReplyRequest struct {
	Provider       string
	AccountID      string
	SessionID      string
	ExternalUserID string
	UserNickname   string

	UserMessage    string
	RecentMessages []DirectMessageContextItem

	SourcePostTitle   string
	SourceCommentText string
	LeadIntent        string
	GuideKeyword      string

	BusinessGoal string
	Constraints  DirectMessageReplyConstraints
}

type DirectMessageContextItem struct {
	Direction  string
	SenderType string
	Content    string
	CreatedAt  time.Time
}

type DirectMessageReplyConstraints struct {
	MaxLength         int
	Tone              string
	NoURL             bool
	NoWechat          bool
	NoSensitiveWords  bool
	MustBeNatural     bool
	ShouldGuideLead   bool
	ShouldAskQuestion bool
}

type GenerateDirectMessageReplyResult struct {
	ReplyText   string
	NeedHandoff bool
	Intent      string
	RiskLevel   string
	GeneratedBy string
	RawResponse string
}
