package comments

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	StatusNew            = "new"
	StatusIgnored        = "ignored"
	StatusReplyCreated   = "reply_created"
	StatusManualRequired = "manual_required"
	StatusReplied        = "replied"
	StatusFailed         = "failed"
)

const (
	IntentPrice    = "price"
	IntentSignup   = "signup"
	IntentResource = "resource"
	IntentPurchase = "purchase"
	IntentGeneral  = "general"
	IntentRisk     = "risk"
	IntentUnknown  = "unknown"
)

type SocialComment struct {
	ID                      uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID               uuid.UUID         `gorm:"type:uuid;not null" json:"account_id"`
	PostID                  *uuid.UUID        `gorm:"type:uuid" json:"post_id"`
	Provider                string            `gorm:"size:32;not null" json:"provider"`
	ExternalCommentID       string            `gorm:"size:255;not null" json:"external_comment_id"`
	ParentExternalCommentID string            `gorm:"size:255" json:"parent_external_comment_id"`
	ExternalUserID          string            `gorm:"size:255" json:"external_user_id"`
	UserNickname            string            `gorm:"size:255" json:"user_nickname"`
	Content                 string            `gorm:"not null" json:"content"`
	Intent                  string            `gorm:"size:64" json:"intent"`
	Sentiment               string            `gorm:"size:64" json:"sentiment"`
	Status                  string            `gorm:"size:32;not null;default:new" json:"status"`
	RawPayload              datatypes.JSONMap `gorm:"type:jsonb;not null;default:'{}'" json:"raw_payload"`
	CommentedAt             *time.Time        `json:"commented_at"`
	CreatedAt               time.Time         `gorm:"not null" json:"created_at"`
	UpdatedAt               time.Time         `gorm:"not null" json:"updated_at"`
}

func (SocialComment) TableName() string {
	return "social_comments"
}

func (m *SocialComment) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Status == "" {
		m.Status = StatusNew
	}
	if m.RawPayload == nil {
		m.RawPayload = datatypes.JSONMap{}
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *SocialComment) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
