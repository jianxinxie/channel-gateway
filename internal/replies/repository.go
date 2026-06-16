package replies

import (
	"context"
	"errors"
	"time"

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

type RuleListFilter struct {
	TenantID *uuid.UUID
	Provider string
	Intent   string
	Enabled  *bool
	Limit    int
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRule(ctx context.Context, rule *ReplyRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *Repository) GetRuleByID(ctx context.Context, id uuid.UUID) (*ReplyRule, error) {
	var rule ReplyRule
	if err := r.db.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *Repository) ListRules(ctx context.Context, filter RuleListFilter) ([]ReplyRule, error) {
	var items []ReplyRule
	query := r.db.WithContext(ctx).Model(&ReplyRule{})
	if filter.TenantID != nil {
		query = query.Where("tenant_id = ?", *filter.TenantID)
	}
	if filter.Provider != "" {
		query = query.Where("provider = ? OR provider = '' OR provider IS NULL", filter.Provider)
	}
	if filter.Intent != "" {
		query = query.Where("intent = ?", filter.Intent)
	}
	if filter.Enabled != nil {
		query = query.Where("enabled = ?", *filter.Enabled)
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	err := query.Order("priority ASC, created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

func (r *Repository) UpdateRule(ctx context.Context, rule *ReplyRule) error {
	return r.db.WithContext(ctx).
		Model(&ReplyRule{}).
		Where("id = ?", rule.ID).
		Updates(map[string]any{
			"name":           rule.Name,
			"provider":       rule.Provider,
			"keywords":       rule.Keywords,
			"intent":         rule.Intent,
			"reply_template": rule.ReplyTemplate,
			"priority":       rule.Priority,
			"enabled":        rule.Enabled,
		}).Error
}

func (r *Repository) SetRuleEnabled(ctx context.Context, id uuid.UUID, enabled bool) error {
	return r.db.WithContext(ctx).
		Model(&ReplyRule{}).
		Where("id = ?", id).
		Update("enabled", enabled).Error
}

func (r *Repository) CreateTask(ctx context.Context, task *ReplyTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *Repository) GetTaskByCommentID(ctx context.Context, commentID uuid.UUID) (*ReplyTask, error) {
	var task ReplyTask
	if err := r.db.WithContext(ctx).First(&task, "comment_id = ?", commentID).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repository) GetTaskByID(ctx context.Context, id uuid.UUID) (*ReplyTask, error) {
	var task ReplyTask
	if err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repository) HasTaskForComment(ctx context.Context, commentID uuid.UUID) (bool, error) {
	_, err := r.GetTaskByCommentID(ctx, commentID)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return false, err
}

func (r *Repository) ListTasks(ctx context.Context, filter ListFilter) ([]ReplyTask, error) {
	var items []ReplyTask
	query := r.db.WithContext(ctx).Model(&ReplyTask{})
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

func (r *Repository) UpdateTaskStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).
		Model(&ReplyTask{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *Repository) ListPendingAutoSend(ctx context.Context, limit int) ([]ReplyTask, error) {
	var items []ReplyTask
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	err := r.db.WithContext(ctx).
		Where("status = ? AND risk_level = ?", TaskStatusPending, RiskLevelLow).
		Order("created_at ASC").
		Limit(limit).
		Find(&items).Error
	return items, err
}

func (r *Repository) ApproveTask(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&ReplyTask{}).
		Where("id = ? AND status IN ?", id, []string{TaskStatusPending, TaskStatusManualRequired}).
		Update("status", TaskStatusApproved).Error
}

func (r *Repository) SkipTask(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&ReplyTask{}).
		Where("id = ?", id).
		Update("status", TaskStatusSkipped).Error
}

func (r *Repository) MarkTaskSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&ReplyTask{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        TaskStatusSent,
			"sent_at":       sentAt.UTC(),
			"error_message": "",
		}).Error
}

func (r *Repository) MarkTaskFailed(ctx context.Context, id uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).
		Model(&ReplyTask{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        TaskStatusFailed,
			"error_message": reason,
		}).Error
}
