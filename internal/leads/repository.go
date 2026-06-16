package leads

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

type ListFilter struct {
	AccountID *uuid.UUID
	Status    string
	Limit     int
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, lead *LeadRecord) error {
	return r.db.WithContext(ctx).Create(lead).Error
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*LeadRecord, error) {
	var lead LeadRecord
	if err := r.db.WithContext(ctx).First(&lead, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &lead, nil
}

func (r *Repository) FindAwaitingByExternalUser(ctx context.Context, accountID uuid.UUID, externalUserID string) (*LeadRecord, error) {
	var lead LeadRecord
	if err := r.db.WithContext(ctx).
		Where("account_id = ? AND external_user_id = ? AND private_message_status = ?", accountID, externalUserID, PrivateMessageAwaitingUser).
		Order("created_at DESC").
		First(&lead).Error; err != nil {
		return nil, err
	}
	return &lead, nil
}

func (r *Repository) MarkPrivateMessageReceived(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&LeadRecord{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"private_message_status": PrivateMessageReceived,
			"status":                 StatusPrivateMessageReceived,
		}).Error
}

func (r *Repository) MarkGuidedByCommentID(ctx context.Context, commentID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&LeadRecord{}).
		Where("comment_id = ?", commentID).
		Update("status", StatusGuided).Error
}

func (r *Repository) List(ctx context.Context, filter ListFilter) ([]LeadRecord, error) {
	var items []LeadRecord
	query := r.db.WithContext(ctx).Model(&LeadRecord{})
	if filter.AccountID != nil {
		query = query.Where("account_id = ?", *filter.AccountID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	err := query.Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}
