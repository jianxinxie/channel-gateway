package accounts

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	StatusActive   = "active"
	StatusDisabled = "disabled"
	StatusExpired  = "expired"
	StatusError    = "error"
)

type SocialAccount struct {
	ID                    uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID              uuid.UUID         `gorm:"type:uuid;not null" json:"tenant_id"`
	Provider              string            `gorm:"size:32;not null" json:"provider"`
	AccountName           string            `gorm:"size:255" json:"account_name"`
	ExternalAccountID     string            `gorm:"size:255" json:"external_account_id"`
	AccessTokenEncrypted  string            `json:"-"`
	RefreshTokenEncrypted string            `json:"-"`
	Scopes                string            `json:"scopes"`
	Status                string            `gorm:"size:32;not null;default:active" json:"status"`
	Config                datatypes.JSONMap `gorm:"type:jsonb;not null;default:'{}'" json:"config"`
	TokenExpiresAt        *time.Time        `json:"token_expires_at"`
	LastSyncAt            *time.Time        `json:"last_sync_at"`
	CreatedAt             time.Time         `gorm:"not null" json:"created_at"`
	UpdatedAt             time.Time         `gorm:"not null" json:"updated_at"`
}

func (SocialAccount) TableName() string {
	return "social_accounts"
}

func (m *SocialAccount) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Status == "" {
		m.Status = StatusActive
	}
	if m.Config == nil {
		m.Config = datatypes.JSONMap{}
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *SocialAccount) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
