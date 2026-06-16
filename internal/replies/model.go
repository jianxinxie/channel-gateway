package replies

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	TaskStatusPending        = "pending"
	TaskStatusManualRequired = "manual_required"
	TaskStatusApproved       = "approved"
	TaskStatusSent           = "sent"
	TaskStatusFailed         = "failed"
	TaskStatusSkipped        = "skipped"
)

const (
	ReplyTypePublicComment = "public_comment"
	GeneratedByRule        = "rule"
	GeneratedByPolicy      = "policy"
	RiskLevelLow           = "low"
	RiskLevelMedium        = "medium"
	RiskLevelHigh          = "high"
)

type ReplyRule struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	Name          string    `gorm:"size:255;not null" json:"name"`
	Provider      string    `gorm:"size:32" json:"provider"`
	Keywords      string    `json:"keywords"`
	Intent        string    `gorm:"size:64" json:"intent"`
	ReplyTemplate string    `gorm:"not null" json:"reply_template"`
	Priority      int       `gorm:"not null;default:100" json:"priority"`
	Enabled       bool      `gorm:"not null;default:true" json:"enabled"`
	CreatedAt     time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null" json:"updated_at"`
}

func (ReplyRule) TableName() string {
	return "reply_rules"
}

func (m *ReplyRule) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Priority == 0 {
		m.Priority = 100
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *ReplyRule) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}

type ReplyTask struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CommentID    uuid.UUID  `gorm:"type:uuid;not null" json:"comment_id"`
	AccountID    uuid.UUID  `gorm:"type:uuid;not null" json:"account_id"`
	Provider     string     `gorm:"size:32;not null" json:"provider"`
	ReplyType    string     `gorm:"size:32;not null;default:public_comment" json:"reply_type"`
	ReplyText    string     `gorm:"not null" json:"reply_text"`
	GeneratedBy  string     `gorm:"size:32;not null" json:"generated_by"`
	Status       string     `gorm:"size:32;not null;default:pending" json:"status"`
	RiskLevel    string     `gorm:"size:32;not null;default:low" json:"risk_level"`
	ErrorMessage string     `json:"error_message"`
	SentAt       *time.Time `json:"sent_at"`
	CreatedAt    time.Time  `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"not null" json:"updated_at"`
}

func (ReplyTask) TableName() string {
	return "reply_tasks"
}

func (m *ReplyTask) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.ReplyType == "" {
		m.ReplyType = ReplyTypePublicComment
	}
	if m.Status == "" {
		m.Status = TaskStatusPending
	}
	if m.RiskLevel == "" {
		m.RiskLevel = RiskLevelLow
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *ReplyTask) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
