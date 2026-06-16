package outbox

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

func (r *Repository) Create(ctx context.Context, job *Job) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Job, error) {
	var job Job
	if err := r.db.WithContext(ctx).First(&job, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *Repository) ListDue(ctx context.Context, limit int, now time.Time) ([]Job, error) {
	var jobs []Job
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	err := r.db.WithContext(ctx).
		Where("status IN ? AND (next_retry_at IS NULL OR next_retry_at <= ?)", []string{StatusPending, StatusRetrying}, now.UTC()).
		Order("created_at ASC").
		Limit(limit).
		Find(&jobs).Error
	return jobs, err
}

func (r *Repository) MarkProcessing(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&Job{}).
		Where("id = ? AND status IN ?", id, []string{StatusPending, StatusRetrying}).
		Update("status", StatusProcessing).Error
}

func (r *Repository) MarkSucceeded(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&Job{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        StatusSucceeded,
			"error_message": "",
		}).Error
}

func (r *Repository) RecordFailure(ctx context.Context, id uuid.UUID, reason string, now time.Time) (bool, error) {
	job, err := r.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	nextRetryCount := job.RetryCount + 1
	if nextRetryCount >= job.MaxRetryCount {
		return true, r.db.WithContext(ctx).
			Model(&Job{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"status":        StatusFailed,
				"retry_count":   nextRetryCount,
				"error_message": reason,
			}).Error
	}
	nextRetryAt := now.UTC().Add(time.Duration(nextRetryCount) * 10 * time.Second)
	return false, r.db.WithContext(ctx).
		Model(&Job{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        StatusRetrying,
			"retry_count":   nextRetryCount,
			"next_retry_at": nextRetryAt,
			"error_message": reason,
		}).Error
}
