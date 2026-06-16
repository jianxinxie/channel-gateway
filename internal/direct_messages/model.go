package direct_messages

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	SessionStatusOpen    = "open"
	SessionStatusHandoff = "handoff"
	SessionStatusClosed  = "closed"
	SessionStatusBlocked = "blocked"

	MessageDirectionInbound  = "inbound"
	MessageDirectionOutbound = "outbound"

	SenderTypeUser   = "user"
	SenderTypeBot    = "bot"
	SenderTypeHuman  = "human"
	SenderTypeSystem = "system"

	DMTaskStatusPending        = "pending"
	DMTaskStatusManualRequired = "manual_required"
	DMTaskStatusApproved       = "approved"
	DMTaskStatusSent           = "sent"
	DMTaskStatusFailed         = "failed"
	DMTaskStatusSkipped        = "skipped"

	GeneratedByLLM      = "llm"
	GeneratedByFallback = "fallback"
	GeneratedByOpenClaw = "openclaw"
	GeneratedByPolicy   = "policy"

	RiskLevelLow    = "low"
	RiskLevelMedium = "medium"
	RiskLevelHigh   = "high"
)

type PrivateMessageSession struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID       uuid.UUID  `gorm:"type:uuid;not null" json:"account_id"`
	Provider        string     `gorm:"size:32;not null" json:"provider"`
	ExternalUserID  string     `gorm:"size:255;not null" json:"external_user_id"`
	UserNickname    string     `gorm:"size:255" json:"user_nickname"`
	SourceCommentID *uuid.UUID `gorm:"type:uuid" json:"source_comment_id"`
	SourcePostID    *uuid.UUID `gorm:"type:uuid" json:"source_post_id"`
	LeadID          *uuid.UUID `gorm:"type:uuid" json:"lead_id"`
	Status          string     `gorm:"size:32;not null;default:open" json:"status"`
	BotEnabled      bool       `gorm:"not null;default:true" json:"bot_enabled"`
	BotTurnCount    int        `gorm:"not null;default:0" json:"bot_turn_count"`
	LastMessageAt   *time.Time `json:"last_message_at"`
	CreatedAt       time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"not null" json:"updated_at"`
}

func (PrivateMessageSession) TableName() string {
	return "private_message_sessions"
}

func (m *PrivateMessageSession) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Status == "" {
		m.Status = SessionStatusOpen
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *PrivateMessageSession) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}

type PrivateMessage struct {
	ID                uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	SessionID         uuid.UUID         `gorm:"type:uuid;not null" json:"session_id"`
	AccountID         uuid.UUID         `gorm:"type:uuid;not null" json:"account_id"`
	Provider          string            `gorm:"size:32;not null" json:"provider"`
	Direction         string            `gorm:"size:32;not null" json:"direction"`
	SenderType        string            `gorm:"size:32;not null" json:"sender_type"`
	MessageType       string            `gorm:"size:32;not null;default:text" json:"message_type"`
	Content           string            `json:"content"`
	RawPayload        datatypes.JSONMap `gorm:"type:jsonb;not null;default:'{}'" json:"raw_payload"`
	ExternalMessageID string            `gorm:"size:255" json:"external_message_id"`
	CreatedAt         time.Time         `gorm:"not null" json:"created_at"`
}

func (PrivateMessage) TableName() string {
	return "private_messages"
}

func (m *PrivateMessage) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.MessageType == "" {
		m.MessageType = "text"
	}
	if m.RawPayload == nil {
		m.RawPayload = datatypes.JSONMap{}
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return nil
}

type DirectMessageReplyTask struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	SessionID        uuid.UUID  `gorm:"type:uuid;not null" json:"session_id"`
	InboundMessageID *uuid.UUID `gorm:"type:uuid" json:"inbound_message_id"`
	AccountID        uuid.UUID  `gorm:"type:uuid;not null" json:"account_id"`
	Provider         string     `gorm:"size:32;not null" json:"provider"`
	ReplyText        string     `json:"reply_text"`
	GeneratedBy      string     `gorm:"size:32;not null;default:llm" json:"generated_by"`
	Status           string     `gorm:"size:32;not null;default:pending" json:"status"`
	RiskLevel        string     `gorm:"size:32;not null;default:low" json:"risk_level"`
	ErrorMessage     string     `json:"error_message"`
	SentAt           *time.Time `json:"sent_at"`
	CreatedAt        time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"not null" json:"updated_at"`
}

func (DirectMessageReplyTask) TableName() string {
	return "direct_message_reply_tasks"
}

func (m *DirectMessageReplyTask) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.GeneratedBy == "" {
		m.GeneratedBy = "llm"
	}
	if m.Status == "" {
		m.Status = DMTaskStatusPending
	}
	if m.RiskLevel == "" {
		m.RiskLevel = "low"
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *DirectMessageReplyTask) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
