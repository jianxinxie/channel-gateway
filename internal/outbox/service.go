package outbox

import (
	"context"
	"fmt"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/comments"
	"channel-gateway/internal/direct_messages"
	"channel-gateway/internal/leads"
	tokencrypto "channel-gateway/internal/pkg/crypto"
	"channel-gateway/internal/posts"
	"channel-gateway/internal/replies"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Service struct {
	repo           *Repository
	accounts       *accounts.Repository
	comments       *comments.Repository
	posts          *posts.Repository
	replies        *replies.Repository
	leads          *leads.Repository
	directMessages *direct_messages.Repository
	providers      *adapters.Registry
	crypto         *tokencrypto.TokenCrypto
}

func NewService(
	repo *Repository,
	accounts *accounts.Repository,
	comments *comments.Repository,
	posts *posts.Repository,
	replies *replies.Repository,
	leads *leads.Repository,
	directMessages *direct_messages.Repository,
	providers *adapters.Registry,
	crypto *tokencrypto.TokenCrypto,
) *Service {
	return &Service{
		repo:           repo,
		accounts:       accounts,
		comments:       comments,
		posts:          posts,
		replies:        replies,
		leads:          leads,
		directMessages: directMessages,
		providers:      providers,
		crypto:         crypto,
	}
}

func (s *Service) CreateReplyCommentJob(ctx context.Context, replyTaskID uuid.UUID) error {
	return s.repo.Create(ctx, &Job{
		JobType: JobTypeReplyComment,
		Payload: datatypes.JSONMap{
			"reply_task_id": replyTaskID.String(),
		},
	})
}

func (s *Service) CreateSendDirectMessageJob(ctx context.Context, replyTaskID uuid.UUID) error {
	return s.repo.Create(ctx, &Job{
		JobType: JobTypeSendDirectMessage,
		Payload: datatypes.JSONMap{
			"direct_message_reply_task_id": replyTaskID.String(),
		},
	})
}

func (s *Service) ProcessDue(ctx context.Context, limit int) error {
	jobs, err := s.repo.ListDue(ctx, limit, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("list due outbox jobs: %w", err)
	}
	for _, job := range jobs {
		if err := s.ProcessJob(ctx, job.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ProcessJob(ctx context.Context, jobID uuid.UUID) error {
	if err := s.repo.MarkProcessing(ctx, jobID); err != nil {
		return fmt.Errorf("mark outbox job processing: %w", err)
	}
	job, err := s.repo.GetByID(ctx, jobID)
	if err != nil {
		return fmt.Errorf("get outbox job: %w", err)
	}
	var processErr error
	switch job.JobType {
	case JobTypeReplyComment:
		processErr = s.processReplyComment(ctx, job)
	case JobTypeSendDirectMessage:
		processErr = s.processSendDirectMessage(ctx, job)
	default:
		processErr = fmt.Errorf("unsupported outbox job type %q", job.JobType)
	}
	if processErr == nil {
		if err := s.repo.MarkSucceeded(ctx, job.ID); err != nil {
			return fmt.Errorf("mark outbox job succeeded: %w", err)
		}
		return nil
	}
	finalFailed, err := s.repo.RecordFailure(ctx, job.ID, processErr.Error(), time.Now().UTC())
	if err != nil {
		return fmt.Errorf("record outbox failure: %w", err)
	}
	if finalFailed {
		s.markBusinessFailed(ctx, job, processErr.Error())
	}
	return nil
}

func (s *Service) processReplyComment(ctx context.Context, job *Job) error {
	taskID, err := payloadUUID(job.Payload, "reply_task_id")
	if err != nil {
		return err
	}
	task, err := s.replies.GetTaskByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get reply task: %w", err)
	}
	if task.Status == replies.TaskStatusSent || task.Status == replies.TaskStatusSkipped {
		return nil
	}
	comment, err := s.comments.GetByID(ctx, task.CommentID)
	if err != nil {
		return fmt.Errorf("get comment: %w", err)
	}
	if comment.PostID == nil {
		return fmt.Errorf("comment %s has no source post", comment.ID)
	}
	post, err := s.posts.GetByID(ctx, *comment.PostID)
	if err != nil {
		return fmt.Errorf("get post: %w", err)
	}
	account, err := s.accounts.GetByID(ctx, task.AccountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}
	accessToken, err := s.decryptAccessToken(account)
	if err != nil {
		return err
	}
	provider, err := s.providers.Get(task.Provider)
	if err != nil {
		return err
	}
	if _, err := provider.ReplyComment(ctx, adapters.ReplyCommentRequest{
		AccountID:         account.ID.String(),
		AccessToken:       accessToken,
		ExternalPostID:    post.ExternalPostID,
		ExternalCommentID: comment.ExternalCommentID,
		ReplyText:         task.ReplyText,
	}); err != nil {
		return fmt.Errorf("reply comment through provider: %w", err)
	}
	now := time.Now().UTC()
	if err := s.comments.UpdateStatus(ctx, comment.ID, comments.StatusReplied); err != nil {
		return fmt.Errorf("mark comment replied: %w", err)
	}
	if err := s.leads.MarkGuidedByCommentID(ctx, comment.ID); err != nil {
		return fmt.Errorf("mark lead guided: %w", err)
	}
	if err := s.replies.MarkTaskSent(ctx, task.ID, now); err != nil {
		return fmt.Errorf("mark reply task sent: %w", err)
	}
	return nil
}

func (s *Service) processSendDirectMessage(ctx context.Context, job *Job) error {
	taskID, err := payloadUUID(job.Payload, "direct_message_reply_task_id")
	if err != nil {
		return err
	}
	task, err := s.directMessages.GetReplyTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get direct message reply task: %w", err)
	}
	if task.Status == direct_messages.DMTaskStatusSent || task.Status == direct_messages.DMTaskStatusSkipped {
		return nil
	}
	session, err := s.directMessages.GetSession(ctx, task.SessionID)
	if err != nil {
		return fmt.Errorf("get direct message session: %w", err)
	}
	account, err := s.accounts.GetByID(ctx, task.AccountID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}
	accessToken, err := s.decryptAccessToken(account)
	if err != nil {
		return err
	}
	provider, err := s.providers.Get(task.Provider)
	if err != nil {
		return err
	}
	result, err := provider.SendDirectMessage(ctx, adapters.SendDirectMessageRequest{
		AccountID:      account.ID.String(),
		AccessToken:    accessToken,
		ExternalUserID: session.ExternalUserID,
		MessageType:    "text",
		Content:        task.ReplyText,
	})
	if err != nil {
		return fmt.Errorf("send direct message through provider: %w", err)
	}
	now := time.Now().UTC()
	rawPayload := datatypes.JSONMap{}
	for key, value := range result.RawPayload {
		rawPayload[key] = value
	}
	if err := s.directMessages.CreateMessage(ctx, &direct_messages.PrivateMessage{
		SessionID:         session.ID,
		AccountID:         session.AccountID,
		Provider:          session.Provider,
		Direction:         direct_messages.MessageDirectionOutbound,
		SenderType:        direct_messages.SenderTypeBot,
		MessageType:       "text",
		Content:           task.ReplyText,
		RawPayload:        rawPayload,
		ExternalMessageID: result.ExternalMessageID,
		CreatedAt:         now,
	}); err != nil {
		return fmt.Errorf("create outbound direct message: %w", err)
	}
	if err := s.directMessages.IncrementBotTurn(ctx, session.ID, now); err != nil {
		return fmt.Errorf("increment bot turn: %w", err)
	}
	if err := s.directMessages.MarkReplyTaskSent(ctx, task.ID, now); err != nil {
		return fmt.Errorf("mark direct message reply task sent: %w", err)
	}
	return nil
}

func (s *Service) decryptAccessToken(account *accounts.SocialAccount) (string, error) {
	if s.crypto == nil {
		return account.AccessTokenEncrypted, nil
	}
	accessToken, err := s.crypto.Decrypt(account.AccessTokenEncrypted)
	if err != nil {
		return "", fmt.Errorf("decrypt access token: %w", err)
	}
	return accessToken, nil
}

func (s *Service) markBusinessFailed(ctx context.Context, job *Job, reason string) {
	switch job.JobType {
	case JobTypeReplyComment:
		if taskID, err := payloadUUID(job.Payload, "reply_task_id"); err == nil {
			_ = s.replies.MarkTaskFailed(ctx, taskID, reason)
		}
	case JobTypeSendDirectMessage:
		if taskID, err := payloadUUID(job.Payload, "direct_message_reply_task_id"); err == nil {
			_ = s.directMessages.MarkReplyTaskFailed(ctx, taskID, reason)
		}
	}
}

func payloadUUID(payload datatypes.JSONMap, key string) (uuid.UUID, error) {
	raw, ok := payload[key]
	if !ok {
		return uuid.Nil, fmt.Errorf("outbox payload missing %s", key)
	}
	value, ok := raw.(string)
	if !ok || value == "" {
		return uuid.Nil, fmt.Errorf("outbox payload %s must be string", key)
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse outbox payload %s: %w", key, err)
	}
	return id, nil
}
