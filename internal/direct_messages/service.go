package direct_messages

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/comments"
	"channel-gateway/internal/leads"
	"channel-gateway/internal/posts"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type SendDirectMessageOutboxCreator interface {
	CreateSendDirectMessageJob(ctx context.Context, replyTaskID uuid.UUID) error
}

type Service struct {
	repo      *Repository
	accounts  *accounts.Repository
	comments  *comments.Repository
	posts     *posts.Repository
	leads     *leads.Repository
	providers *adapters.Registry

	primaryGenerator  DirectMessageReplyGenerator
	fallbackGenerator DirectMessageReplyGenerator
	outbox            SendDirectMessageOutboxCreator
	logger            *slog.Logger
}

type MockDirectMessageRequest struct {
	AccountID      string `json:"account_id"`
	ExternalUserID string `json:"external_user_id"`
	UserNickname   string `json:"user_nickname"`
	Content        string `json:"content"`
	EventType      string `json:"event_type"`
}

type WebhookProcessResult struct {
	EventsProcessed int      `json:"events_processed"`
	Sessions        []string `json:"sessions"`
	MessagesCreated int      `json:"messages_created"`
	ReplyTasks      []string `json:"reply_tasks"`
}

func NewService(
	repo *Repository,
	accounts *accounts.Repository,
	comments *comments.Repository,
	posts *posts.Repository,
	leads *leads.Repository,
	providers *adapters.Registry,
	primaryGenerator DirectMessageReplyGenerator,
	fallbackGenerator DirectMessageReplyGenerator,
	outbox SendDirectMessageOutboxCreator,
	logger *slog.Logger,
) *Service {
	return &Service{
		repo:              repo,
		accounts:          accounts,
		comments:          comments,
		posts:             posts,
		leads:             leads,
		providers:         providers,
		primaryGenerator:  primaryGenerator,
		fallbackGenerator: fallbackGenerator,
		outbox:            outbox,
		logger:            logger,
	}
}

func (s *Service) HandleProviderWebhook(ctx context.Context, providerCode string, headers map[string]string, body []byte) (*WebhookProcessResult, error) {
	provider, err := s.providers.Get(providerCode)
	if err != nil {
		return nil, err
	}
	parsed, err := provider.ParseWebhook(ctx, adapters.ParseWebhookRequest{
		Headers: headers,
		Body:    body,
	})
	if err != nil {
		return nil, fmt.Errorf("parse %s webhook: %w", providerCode, err)
	}
	return s.processEvents(ctx, providerCode, parsed.Events)
}

func (s *Service) HandleMockDirectMessage(ctx context.Context, req MockDirectMessageRequest) (*WebhookProcessResult, error) {
	if req.AccountID == "" {
		return nil, fmt.Errorf("account_id is required")
	}
	if req.ExternalUserID == "" {
		req.ExternalUserID = "mock_dm_user_" + uuid.NewString()
	}
	if req.UserNickname == "" {
		req.UserNickname = "私信用户"
	}
	if req.EventType == "" {
		req.EventType = "direct_message.received"
	}
	event := adapters.WebhookEvent{
		EventID:        "mock_dm_event_" + uuid.NewString(),
		Provider:       adapters.ProviderDouyin,
		EventType:      req.EventType,
		AccountID:      req.AccountID,
		ExternalUserID: req.ExternalUserID,
		UserNickname:   req.UserNickname,
		Content:        req.Content,
		RawPayload:     map[string]any{"mock": true},
		CreatedAt:      time.Now().UTC(),
	}
	return s.processEvents(ctx, adapters.ProviderDouyin, []adapters.WebhookEvent{event})
}

func (s *Service) ListSessions(ctx context.Context, filter SessionListFilter) ([]PrivateMessageSession, error) {
	return s.repo.ListSessions(ctx, filter)
}

func (s *Service) ListMessages(ctx context.Context, sessionID uuid.UUID, limit int) ([]PrivateMessage, error) {
	return s.repo.ListMessages(ctx, sessionID, limit)
}

func (s *Service) ListReplyTasks(ctx context.Context, filter ReplyTaskListFilter) ([]DirectMessageReplyTask, error) {
	return s.repo.ListReplyTasks(ctx, filter)
}

func (s *Service) Handoff(ctx context.Context, sessionID uuid.UUID, reason string) error {
	if reason == "" {
		reason = "已转人工处理"
	}
	return s.repo.HandoffSession(ctx, sessionID, reason)
}

func (s *Service) EnableBot(ctx context.Context, sessionID uuid.UUID) error {
	return s.repo.EnableBot(ctx, sessionID, true)
}

func (s *Service) ProcessPendingReplyTasks(ctx context.Context, limit int) error {
	tasks, err := s.repo.ListPendingReplyTasks(ctx, limit)
	if err != nil {
		return fmt.Errorf("list pending direct message reply tasks: %w", err)
	}
	for _, task := range tasks {
		if err := s.processReplyTask(ctx, task.ID); err != nil {
			s.logger.Error("process direct message reply task failed", "task_id", task.ID.String(), "error", err)
		}
	}
	return nil
}

func (s *Service) processEvents(ctx context.Context, defaultProvider string, events []adapters.WebhookEvent) (*WebhookProcessResult, error) {
	result := &WebhookProcessResult{}
	for _, event := range events {
		if event.Provider == "" {
			event.Provider = defaultProvider
		}
		processed, err := s.processEvent(ctx, event)
		if err != nil {
			return nil, err
		}
		result.EventsProcessed++
		result.Sessions = append(result.Sessions, processed.SessionID.String())
		if processed.MessageCreated {
			result.MessagesCreated++
		}
		if processed.ReplyTaskID != nil {
			result.ReplyTasks = append(result.ReplyTasks, processed.ReplyTaskID.String())
		}
	}
	return result, nil
}

type processedEvent struct {
	SessionID      uuid.UUID
	MessageCreated bool
	ReplyTaskID    *uuid.UUID
}

func (s *Service) processEvent(ctx context.Context, event adapters.WebhookEvent) (*processedEvent, error) {
	if event.EventType != "direct_message.received" && event.EventType != "direct_message.entered" {
		return nil, fmt.Errorf("unsupported webhook event type %q", event.EventType)
	}
	accountID, err := uuid.Parse(event.AccountID)
	if err != nil {
		return nil, fmt.Errorf("parse webhook account id: %w", err)
	}
	account, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("get webhook account: %w", err)
	}
	createdAt := event.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	session := &PrivateMessageSession{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalUserID: event.ExternalUserID,
		UserNickname:   event.UserNickname,
		LastMessageAt:  &createdAt,
		Status:         SessionStatusOpen,
		BotEnabled:     true,
	}
	if event.ExternalUserID == "" {
		return nil, fmt.Errorf("external_user_id is required")
	}
	if lead, err := s.leads.FindAwaitingByExternalUser(ctx, account.ID, event.ExternalUserID); err == nil {
		session.LeadID = &lead.ID
		session.SourceCommentID = lead.CommentID
		session.SourcePostID = lead.SourcePostID
		if markErr := s.leads.MarkPrivateMessageReceived(ctx, lead.ID); markErr != nil {
			return nil, fmt.Errorf("mark lead private message received: %w", markErr)
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find awaiting lead: %w", err)
	}
	savedSession, err := s.repo.UpsertSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("upsert private message session: %w", err)
	}
	result := &processedEvent{SessionID: savedSession.ID}
	if event.EventType != "direct_message.received" {
		return result, nil
	}
	rawPayload := datatypes.JSONMap{}
	for key, value := range event.RawPayload {
		rawPayload[key] = value
	}
	message := &PrivateMessage{
		SessionID:         savedSession.ID,
		AccountID:         account.ID,
		Provider:          account.Provider,
		Direction:         MessageDirectionInbound,
		SenderType:        SenderTypeUser,
		MessageType:       "text",
		Content:           event.Content,
		RawPayload:        rawPayload,
		ExternalMessageID: event.EventID,
		CreatedAt:         createdAt,
	}
	if err := s.repo.CreateMessage(ctx, message); err != nil {
		return nil, fmt.Errorf("create inbound private message: %w", err)
	}
	result.MessageCreated = true
	task := &DirectMessageReplyTask{
		SessionID:        savedSession.ID,
		InboundMessageID: &message.ID,
		AccountID:        account.ID,
		Provider:         account.Provider,
		GeneratedBy:      GeneratedByLLM,
		Status:           DMTaskStatusPending,
		RiskLevel:        RiskLevelLow,
	}
	if err := s.repo.CreateReplyTask(ctx, task); err != nil {
		return nil, fmt.Errorf("create direct message reply task: %w", err)
	}
	result.ReplyTaskID = &task.ID
	return result, nil
}

func (s *Service) processReplyTask(ctx context.Context, taskID uuid.UUID) error {
	task, err := s.repo.GetReplyTask(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get direct message reply task: %w", err)
	}
	if task.Status != DMTaskStatusPending {
		return nil
	}
	session, err := s.repo.GetSession(ctx, task.SessionID)
	if err != nil {
		return fmt.Errorf("get direct message session: %w", err)
	}
	if !session.BotEnabled || session.Status == SessionStatusHandoff {
		return s.repo.MarkReplyTaskSkipped(ctx, task.ID, "bot is disabled for this session")
	}
	if task.InboundMessageID == nil {
		return s.repo.MarkReplyTaskManualRequired(ctx, task.ID, "reply task has no inbound message")
	}
	inbound, err := s.repo.GetMessage(ctx, *task.InboundMessageID)
	if err != nil {
		return fmt.Errorf("get inbound private message: %w", err)
	}
	if need, reason := ShouldHandoffUserMessage(inbound.Content, session.BotTurnCount); need {
		if err := s.repo.HandoffSession(ctx, session.ID, reason); err != nil {
			return fmt.Errorf("handoff session: %w", err)
		}
		return s.repo.MarkReplyTaskManualRequired(ctx, task.ID, reason)
	}
	genReq, err := s.buildGenerateRequest(ctx, session, inbound)
	if err != nil {
		return err
	}
	reply, err := s.generateReply(ctx, genReq)
	if err != nil {
		return s.repo.MarkReplyTaskManualRequired(ctx, task.ID, err.Error())
	}
	if reply.NeedHandoff {
		reason := "生成器要求转人工"
		if err := s.repo.HandoffSession(ctx, session.ID, reason); err != nil {
			return fmt.Errorf("handoff session: %w", err)
		}
		return s.repo.MarkReplyTaskManualRequired(ctx, task.ID, reason)
	}
	policy := CheckDirectMessageReply(reply.ReplyText)
	if !policy.Allowed || policy.ManualNeeded {
		return s.repo.MarkReplyTaskManualRequired(ctx, task.ID, policy.FailureReason)
	}
	generatedBy := reply.GeneratedBy
	if generatedBy == "" {
		generatedBy = GeneratedByFallback
	}
	riskLevel := reply.RiskLevel
	if riskLevel == "" {
		riskLevel = RiskLevelLow
	}
	if err := s.repo.MarkReplyTaskReady(ctx, task.ID, reply.ReplyText, generatedBy, riskLevel); err != nil {
		return fmt.Errorf("mark direct message reply task ready: %w", err)
	}
	if s.outbox == nil {
		return nil
	}
	if err := s.outbox.CreateSendDirectMessageJob(ctx, task.ID); err != nil {
		return fmt.Errorf("create direct message outbox job: %w", err)
	}
	return nil
}

func (s *Service) generateReply(ctx context.Context, req GenerateDirectMessageReplyRequest) (*GenerateDirectMessageReplyResult, error) {
	if s.primaryGenerator != nil {
		result, err := s.primaryGenerator.Generate(ctx, req)
		if err == nil && result != nil && result.ReplyText != "" {
			return result, nil
		}
		if err != nil {
			s.logger.Warn("primary direct message generator failed", "error", err)
		}
	}
	if s.fallbackGenerator == nil {
		return nil, fmt.Errorf("direct message fallback generator is not configured")
	}
	result, err := s.fallbackGenerator.Generate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("fallback direct message generator failed: %w", err)
	}
	if result == nil || result.ReplyText == "" {
		return nil, fmt.Errorf("fallback direct message generator returned empty reply")
	}
	return result, nil
}

func (s *Service) buildGenerateRequest(ctx context.Context, session *PrivateMessageSession, inbound *PrivateMessage) (GenerateDirectMessageReplyRequest, error) {
	recent, err := s.repo.ListMessages(ctx, session.ID, 10)
	if err != nil {
		return GenerateDirectMessageReplyRequest{}, fmt.Errorf("list recent direct messages: %w", err)
	}
	items := make([]DirectMessageContextItem, 0, len(recent))
	for _, message := range recent {
		items = append(items, DirectMessageContextItem{
			Direction:  message.Direction,
			SenderType: message.SenderType,
			Content:    message.Content,
			CreatedAt:  message.CreatedAt,
		})
	}
	req := GenerateDirectMessageReplyRequest{
		Provider:       session.Provider,
		AccountID:      session.AccountID.String(),
		SessionID:      session.ID.String(),
		ExternalUserID: session.ExternalUserID,
		UserNickname:   session.UserNickname,
		UserMessage:    inbound.Content,
		RecentMessages: items,
		BusinessGoal:   "在用户主动私信后，简短确认需求，沉淀有效线索，并引导用户继续描述需求。",
		Constraints: DirectMessageReplyConstraints{
			MaxLength:         300,
			Tone:              "自然、简短、像真人客服",
			NoURL:             true,
			NoWechat:          true,
			NoSensitiveWords:  true,
			MustBeNatural:     true,
			ShouldGuideLead:   true,
			ShouldAskQuestion: true,
		},
	}
	if session.LeadID != nil {
		if lead, err := s.leads.GetByID(ctx, *session.LeadID); err == nil {
			req.LeadIntent = lead.Intent
			req.GuideKeyword = lead.GuideKeyword
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return GenerateDirectMessageReplyRequest{}, fmt.Errorf("get lead context: %w", err)
		}
	}
	if session.SourceCommentID != nil {
		if comment, err := s.comments.GetByID(ctx, *session.SourceCommentID); err == nil {
			req.SourceCommentText = comment.Content
			if comment.PostID != nil && session.SourcePostID == nil {
				session.SourcePostID = comment.PostID
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return GenerateDirectMessageReplyRequest{}, fmt.Errorf("get source comment context: %w", err)
		}
	}
	if session.SourcePostID != nil {
		if post, err := s.posts.GetByID(ctx, *session.SourcePostID); err == nil {
			req.SourcePostTitle = post.Title
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return GenerateDirectMessageReplyRequest{}, fmt.Errorf("get source post context: %w", err)
		}
	}
	return req, nil
}
