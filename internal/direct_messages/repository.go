package direct_messages

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

type SessionListFilter struct {
	AccountID *uuid.UUID
	Status    string
	Limit     int
}

type ReplyTaskListFilter struct {
	AccountID *uuid.UUID
	Status    string
	Limit     int
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UpsertSession(ctx context.Context, session *PrivateMessageSession) (*PrivateMessageSession, error) {
	now := time.Now().UTC()
	if session.LastMessageAt == nil {
		session.LastMessageAt = &now
	}
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "account_id"}, {Name: "external_user_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"user_nickname":   session.UserNickname,
				"last_message_at": session.LastMessageAt,
				"updated_at":      now,
			}),
		}).
		Create(session).Error; err != nil {
		return nil, err
	}
	return r.GetSessionByAccountAndExternalUser(ctx, session.AccountID, session.ExternalUserID)
}

func (r *Repository) CreateSession(ctx context.Context, session *PrivateMessageSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *Repository) CreateMessage(ctx context.Context, message *PrivateMessage) error {
	return r.db.WithContext(ctx).Create(message).Error
}

func (r *Repository) CreateReplyTask(ctx context.Context, task *DirectMessageReplyTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *Repository) GetSession(ctx context.Context, id uuid.UUID) (*PrivateMessageSession, error) {
	var session PrivateMessageSession
	if err := r.db.WithContext(ctx).First(&session, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *Repository) GetSessionByAccountAndExternalUser(ctx context.Context, accountID uuid.UUID, externalUserID string) (*PrivateMessageSession, error) {
	var session PrivateMessageSession
	if err := r.db.WithContext(ctx).
		Where("account_id = ? AND external_user_id = ?", accountID, externalUserID).
		First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *Repository) GetMessage(ctx context.Context, id uuid.UUID) (*PrivateMessage, error) {
	var message PrivateMessage
	if err := r.db.WithContext(ctx).First(&message, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *Repository) GetReplyTask(ctx context.Context, id uuid.UUID) (*DirectMessageReplyTask, error) {
	var task DirectMessageReplyTask
	if err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repository) ListSessions(ctx context.Context, filter SessionListFilter) ([]PrivateMessageSession, error) {
	var items []PrivateMessageSession
	query := r.db.WithContext(ctx).Model(&PrivateMessageSession{})
	if filter.AccountID != nil {
		query = query.Where("account_id = ?", *filter.AccountID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	limit := boundedLimit(filter.Limit)
	err := query.Order("last_message_at DESC NULLS LAST, created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

func (r *Repository) ListMessages(ctx context.Context, sessionID uuid.UUID, limit int) ([]PrivateMessage, error) {
	var newest []PrivateMessage
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	if err := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at DESC").
		Limit(limit).
		Find(&newest).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(newest)-1; i < j; i, j = i+1, j-1 {
		newest[i], newest[j] = newest[j], newest[i]
	}
	return newest, nil
}

func (r *Repository) ListReplyTasks(ctx context.Context, filter ReplyTaskListFilter) ([]DirectMessageReplyTask, error) {
	var items []DirectMessageReplyTask
	query := r.db.WithContext(ctx).Model(&DirectMessageReplyTask{})
	if filter.AccountID != nil {
		query = query.Where("account_id = ?", *filter.AccountID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	limit := boundedLimit(filter.Limit)
	err := query.Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

func (r *Repository) ListPendingReplyTasks(ctx context.Context, limit int) ([]DirectMessageReplyTask, error) {
	var items []DirectMessageReplyTask
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	err := r.db.WithContext(ctx).
		Where("status = ?", DMTaskStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&items).Error
	return items, err
}

func (r *Repository) MarkReplyTaskReady(ctx context.Context, id uuid.UUID, replyText, generatedBy, riskLevel string) error {
	return r.db.WithContext(ctx).
		Model(&DirectMessageReplyTask{}).
		Where("id = ? AND status = ?", id, DMTaskStatusPending).
		Updates(map[string]any{
			"reply_text":    replyText,
			"generated_by":  generatedBy,
			"risk_level":    riskLevel,
			"status":        DMTaskStatusApproved,
			"error_message": "",
		}).Error
}

func (r *Repository) MarkReplyTaskManualRequired(ctx context.Context, id uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).
		Model(&DirectMessageReplyTask{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        DMTaskStatusManualRequired,
			"risk_level":    RiskLevelHigh,
			"error_message": reason,
		}).Error
}

func (r *Repository) MarkReplyTaskSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&DirectMessageReplyTask{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        DMTaskStatusSent,
			"sent_at":       sentAt.UTC(),
			"error_message": "",
		}).Error
}

func (r *Repository) MarkReplyTaskFailed(ctx context.Context, id uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).
		Model(&DirectMessageReplyTask{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        DMTaskStatusFailed,
			"error_message": reason,
		}).Error
}

func (r *Repository) MarkReplyTaskSkipped(ctx context.Context, id uuid.UUID, reason string) error {
	return r.db.WithContext(ctx).
		Model(&DirectMessageReplyTask{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        DMTaskStatusSkipped,
			"error_message": reason,
		}).Error
}

func (r *Repository) HandoffSession(ctx context.Context, sessionID uuid.UUID, reason string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&PrivateMessageSession{}).
			Where("id = ?", sessionID).
			Updates(map[string]any{
				"status":          SessionStatusHandoff,
				"bot_enabled":     false,
				"updated_at":      now,
				"last_message_at": now,
			}).Error; err != nil {
			return err
		}
		var session PrivateMessageSession
		if err := tx.First(&session, "id = ?", sessionID).Error; err != nil {
			return err
		}
		systemMessage := &PrivateMessage{
			SessionID:   session.ID,
			AccountID:   session.AccountID,
			Provider:    session.Provider,
			Direction:   MessageDirectionOutbound,
			SenderType:  SenderTypeSystem,
			MessageType: "text",
			Content:     reason,
			CreatedAt:   now,
		}
		return tx.Create(systemMessage).Error
	})
}

func (r *Repository) IncrementBotTurn(ctx context.Context, sessionID uuid.UUID, lastMessageAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&PrivateMessageSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]any{
			"bot_turn_count":  gorm.Expr("bot_turn_count + 1"),
			"last_message_at": lastMessageAt.UTC(),
		}).Error
}

func (r *Repository) EnableBot(ctx context.Context, sessionID uuid.UUID, enabled bool) error {
	status := SessionStatusHandoff
	if enabled {
		status = SessionStatusOpen
	}
	return r.db.WithContext(ctx).
		Model(&PrivateMessageSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]any{
			"bot_enabled": enabled,
			"status":      status,
		}).Error
}

func (r *Repository) IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func boundedLimit(limit int) int {
	if limit <= 0 || limit > 200 {
		return 100
	}
	return limit
}
