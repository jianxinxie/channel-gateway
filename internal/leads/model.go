package leads

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StatusNew                    = "new"
	StatusGuided                 = "guided"
	StatusPrivateMessageReceived = "private_message_received"
	StatusConverted              = "converted"
	StatusIgnored                = "ignored"

	PrivateMessageAwaitingUser = "awaiting_user"
	PrivateMessageReceived     = "received"
	PrivateMessageNotRequired  = "not_required"
	PrivateMessageUnknown      = "unknown"
)

type LeadRecord struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CommentID            *uuid.UUID `gorm:"type:uuid" json:"comment_id"`
	AccountID            uuid.UUID  `gorm:"type:uuid;not null" json:"account_id"`
	Provider             string     `gorm:"size:32;not null" json:"provider"`
	ExternalUserID       string     `gorm:"size:255" json:"external_user_id"`
	Nickname             string     `gorm:"size:255" json:"nickname"`
	Intent               string     `gorm:"size:64" json:"intent"`
	LeadScore            int        `gorm:"not null;default:0" json:"lead_score"`
	SourcePostID         *uuid.UUID `gorm:"type:uuid" json:"source_post_id"`
	GuideKeyword         string     `gorm:"size:64" json:"guide_keyword"`
	GuideReplyText       string     `json:"guide_reply_text"`
	PrivateMessageStatus string     `gorm:"size:32;not null;default:awaiting_user" json:"private_message_status"`
	Status               string     `gorm:"size:32;not null;default:new" json:"status"`
	CreatedAt            time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt            time.Time  `gorm:"not null" json:"updated_at"`
}

func (LeadRecord) TableName() string {
	return "lead_records"
}

func (m *LeadRecord) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.PrivateMessageStatus == "" {
		m.PrivateMessageStatus = PrivateMessageAwaitingUser
	}
	if m.Status == "" {
		m.Status = StatusNew
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *LeadRecord) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
