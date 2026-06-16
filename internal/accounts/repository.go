package accounts

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, account *SocialAccount) error {
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*SocialAccount, error) {
	var account SocialAccount
	if err := r.db.WithContext(ctx).First(&account, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *Repository) ListActive(ctx context.Context) ([]SocialAccount, error) {
	var accounts []SocialAccount
	err := r.db.WithContext(ctx).
		Where("status = ?", StatusActive).
		Order("created_at ASC").
		Find(&accounts).Error
	return accounts, err
}

func (r *Repository) List(ctx context.Context, limit int) ([]SocialAccount, error) {
	var accounts []SocialAccount
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Find(&accounts).Error
	return accounts, err
}

func (r *Repository) ListTokenExpiring(ctx context.Context, expiresBefore time.Time, limit int) ([]SocialAccount, error) {
	var accounts []SocialAccount
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	err := r.db.WithContext(ctx).
		Where("status = ? AND token_expires_at IS NOT NULL AND token_expires_at <= ?", StatusActive, expiresBefore.UTC()).
		Order("token_expires_at ASC").
		Limit(limit).
		Find(&accounts).Error
	return accounts, err
}

func (r *Repository) UpdateTokens(ctx context.Context, id uuid.UUID, accessTokenEncrypted, refreshTokenEncrypted, scopes string, expiresAt *time.Time) error {
	return r.db.WithContext(ctx).
		Model(&SocialAccount{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"access_token_encrypted":  accessTokenEncrypted,
			"refresh_token_encrypted": refreshTokenEncrypted,
			"scopes":                  scopes,
			"token_expires_at":        expiresAt,
			"status":                  StatusActive,
		}).Error
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).
		Model(&SocialAccount{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *Repository) UpdateLastSyncAt(ctx context.Context, id uuid.UUID, syncedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&SocialAccount{}).
		Where("id = ?", id).
		Update("last_sync_at", syncedAt.UTC()).Error
}
