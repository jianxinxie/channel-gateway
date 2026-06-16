package posts

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UpsertByExternalID(ctx context.Context, post *SocialPost) (*SocialPost, error) {
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "account_id"}, {Name: "external_post_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"provider",
				"title",
				"cover_url",
				"post_url",
				"published_at",
				"metadata",
				"updated_at",
			}),
		}).
		Create(post).Error; err != nil {
		return nil, err
	}
	return r.GetByExternalID(ctx, post.AccountID, post.ExternalPostID)
}

func (r *Repository) GetByExternalID(ctx context.Context, accountID uuid.UUID, externalPostID string) (*SocialPost, error) {
	var post SocialPost
	if err := r.db.WithContext(ctx).
		Where("account_id = ? AND external_post_id = ?", accountID, externalPostID).
		First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*SocialPost, error) {
	var post SocialPost
	if err := r.db.WithContext(ctx).First(&post, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *Repository) ListByAccountID(ctx context.Context, accountID uuid.UUID) ([]SocialPost, error) {
	var items []SocialPost
	err := r.db.WithContext(ctx).
		Where("account_id = ?", accountID).
		Order("published_at DESC NULLS LAST, created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *Repository) UpdateLastCommentSyncAt(ctx context.Context, postID uuid.UUID, syncedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&SocialPost{}).
		Where("id = ?", postID).
		Update("last_comment_sync_at", syncedAt.UTC()).Error
}
