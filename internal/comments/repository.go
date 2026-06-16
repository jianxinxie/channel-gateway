package comments

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

type ListFilter struct {
	AccountID *uuid.UUID
	Status    string
	Intent    string
	Limit     int
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateIfNotExists(ctx context.Context, comment *SocialComment) (bool, *SocialComment, error) {
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "account_id"}, {Name: "external_comment_id"}},
			DoNothing: true,
		}).
		Create(comment)
	if result.Error != nil {
		return false, nil, result.Error
	}
	if result.RowsAffected == 0 {
		existing, err := r.GetByExternalID(ctx, comment.AccountID, comment.ExternalCommentID)
		return false, existing, err
	}
	return true, comment, nil
}

func (r *Repository) GetByExternalID(ctx context.Context, accountID uuid.UUID, externalCommentID string) (*SocialComment, error) {
	var comment SocialComment
	if err := r.db.WithContext(ctx).
		Where("account_id = ? AND external_comment_id = ?", accountID, externalCommentID).
		First(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*SocialComment, error) {
	var comment SocialComment
	if err := r.db.WithContext(ctx).First(&comment, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).
		Model(&SocialComment{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *Repository) List(ctx context.Context, filter ListFilter) ([]SocialComment, error) {
	var items []SocialComment
	query := r.db.WithContext(ctx).Model(&SocialComment{})
	if filter.AccountID != nil {
		query = query.Where("account_id = ?", *filter.AccountID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Intent != "" {
		query = query.Where("intent = ?", filter.Intent)
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	err := query.Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}
