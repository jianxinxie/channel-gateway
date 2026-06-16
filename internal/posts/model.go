package posts

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type SocialPost struct {
	ID                uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	AccountID         uuid.UUID         `gorm:"type:uuid;not null" json:"account_id"`
	Provider          string            `gorm:"size:32;not null" json:"provider"`
	ExternalPostID    string            `gorm:"size:255;not null" json:"external_post_id"`
	Title             string            `json:"title"`
	CoverURL          string            `json:"cover_url"`
	PostURL           string            `json:"post_url"`
	PublishedAt       *time.Time        `json:"published_at"`
	LastCommentSyncAt *time.Time        `json:"last_comment_sync_at"`
	Metadata          datatypes.JSONMap `gorm:"type:jsonb;not null;default:'{}'" json:"metadata"`
	CreatedAt         time.Time         `gorm:"not null" json:"created_at"`
	UpdatedAt         time.Time         `gorm:"not null" json:"updated_at"`
}

func (SocialPost) TableName() string {
	return "social_posts"
}

func (m *SocialPost) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().UTC()
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Metadata == nil {
		m.Metadata = datatypes.JSONMap{}
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}

func (m *SocialPost) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now().UTC()
	return nil
}
