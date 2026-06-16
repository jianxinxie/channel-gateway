package outbox

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusRetrying   = "retrying"
	StatusSucceeded  = "succeeded"
	StatusFailed     = "failed"

	JobTypeReplyComment      = "reply_comment"
	JobTypeSendDirectMessage = "send_direct_message"
)

type Job struct {
	ID            uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	JobType       string            `gorm:"size:64;not null" json:"job_type"`
	Payload       datatypes.JSONMap `gorm:"type:jsonb;not null" json:"payload"`
	Status        string            `gorm:"size:32;not null;default:pending" json:"status"`
	RetryCount    int               `gorm:"not null;default:0" json:"retry_count"`
	MaxRetryCount int               `gorm:"not null;default:5" json:"max_retry_count"`
	NextRetryAt   *time.Time        `json:"next_retry_at"`
	ErrorMessage  string            `json:"error_message"`
	CreatedAt     time.Time         `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time         `gorm:"not null" json:"updated_at"`
}

func (Job) TableName() string {
	return "outbox_jobs"
}

func (m *Job) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Status == "" {
		m.Status = StatusPending
	}
	if m.MaxRetryCount == 0 {
		m.MaxRetryCount = 5
	}
	if m.Payload == nil {
		m.Payload = datatypes.JSONMap{}
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *Job) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
