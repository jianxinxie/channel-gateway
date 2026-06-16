package direct_messages

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/adapters/douyin"
	"channel-gateway/internal/comments"
	"channel-gateway/internal/leads"
	"channel-gateway/internal/posts"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestServiceProcessPendingReplyTasks_HandoffDoesNotCallGenerator(t *testing.T) {
	ctx := context.Background()
	db := newDMTestDB(t)
	account := createDMTestAccount(t, db)
	primary := &recordingGenerator{reply: "不应该调用"}
	outbox := &recordingDMOutbox{}
	service := newDMTestService(db, primary, NewRuleBasedFallbackGenerator(), outbox)

	result, err := service.HandleMockDirectMessage(ctx, MockDirectMessageRequest{
		AccountID:      account.ID.String(),
		ExternalUserID: "mock_user_handoff",
		UserNickname:   "人工用户",
		Content:        "我要人工客服",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.MessagesCreated != 1 || len(result.ReplyTasks) != 1 {
		t.Fatalf("unexpected webhook result: %+v", result)
	}

	if err := service.ProcessPendingReplyTasks(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if primary.calls != 0 {
		t.Fatalf("primary generator calls = %d, want 0", primary.calls)
	}
	if len(outbox.taskIDs) != 0 {
		t.Fatalf("outbox jobs = %d, want 0", len(outbox.taskIDs))
	}

	repo := NewRepository(db)
	taskID := uuid.MustParse(result.ReplyTasks[0])
	task, err := repo.GetReplyTask(ctx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != DMTaskStatusManualRequired {
		t.Fatalf("task status = %s, want %s", task.Status, DMTaskStatusManualRequired)
	}
	sessionID := uuid.MustParse(result.Sessions[0])
	session, err := repo.GetSession(ctx, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.Status != SessionStatusHandoff || session.BotEnabled {
		t.Fatalf("session status/bot = %s/%v, want handoff/false", session.Status, session.BotEnabled)
	}
	messages, err := repo.ListMessages(ctx, sessionID, 10)
	if err != nil {
		t.Fatal(err)
	}
	var hasSystem bool
	for _, message := range messages {
		if message.SenderType == SenderTypeSystem {
			hasSystem = true
		}
	}
	if !hasSystem {
		t.Fatal("expected system message after handoff")
	}
}

func TestServiceProcessPendingReplyTasks_PrimaryFailureUsesFallbackAndCreatesOutbox(t *testing.T) {
	ctx := context.Background()
	db := newDMTestDB(t)
	account := createDMTestAccount(t, db)
	primary := &recordingGenerator{err: errors.New("llm unavailable")}
	outbox := &recordingDMOutbox{}
	service := newDMTestService(db, primary, NewRuleBasedFallbackGenerator(), outbox)

	result, err := service.HandleMockDirectMessage(ctx, MockDirectMessageRequest{
		AccountID:      account.ID.String(),
		ExternalUserID: "mock_user_price",
		UserNickname:   "价格用户",
		Content:        "价格",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessPendingReplyTasks(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if primary.calls != 1 {
		t.Fatalf("primary generator calls = %d, want 1", primary.calls)
	}
	if len(outbox.taskIDs) != 1 {
		t.Fatalf("outbox jobs = %d, want 1", len(outbox.taskIDs))
	}
	task, err := NewRepository(db).GetReplyTask(ctx, uuid.MustParse(result.ReplyTasks[0]))
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != DMTaskStatusApproved {
		t.Fatalf("task status = %s, want %s", task.Status, DMTaskStatusApproved)
	}
	if task.GeneratedBy != GeneratedByFallback {
		t.Fatalf("GeneratedBy = %s, want %s", task.GeneratedBy, GeneratedByFallback)
	}
	if !strings.Contains(task.ReplyText, "价格") {
		t.Fatalf("reply text = %q, want price fallback", task.ReplyText)
	}
}

func TestServiceProcessPendingReplyTasks_PolicyRejectsSensitiveReply(t *testing.T) {
	ctx := context.Background()
	db := newDMTestDB(t)
	account := createDMTestAccount(t, db)
	primary := &recordingGenerator{reply: "请加微信联系我"}
	outbox := &recordingDMOutbox{}
	service := newDMTestService(db, primary, NewRuleBasedFallbackGenerator(), outbox)

	result, err := service.HandleMockDirectMessage(ctx, MockDirectMessageRequest{
		AccountID:      account.ID.String(),
		ExternalUserID: "mock_user_sensitive",
		UserNickname:   "敏感回复用户",
		Content:        "价格",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessPendingReplyTasks(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if len(outbox.taskIDs) != 0 {
		t.Fatalf("outbox jobs = %d, want 0", len(outbox.taskIDs))
	}
	task, err := NewRepository(db).GetReplyTask(ctx, uuid.MustParse(result.ReplyTasks[0]))
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != DMTaskStatusManualRequired {
		t.Fatalf("task status = %s, want %s", task.Status, DMTaskStatusManualRequired)
	}
}

func TestServiceProcessPendingReplyTasks_InjectsRecentTenMessages(t *testing.T) {
	ctx := context.Background()
	db := newDMTestDB(t)
	account := createDMTestAccount(t, db)
	primary := &recordingGenerator{reply: "可以的，你想了解哪一类？"}
	outbox := &recordingDMOutbox{}
	service := newDMTestService(db, primary, NewRuleBasedFallbackGenerator(), outbox)
	repo := NewRepository(db)
	session := &PrivateMessageSession{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalUserID: "mock_user_context",
		UserNickname:   "上下文用户",
		Status:         SessionStatusOpen,
		BotEnabled:     true,
	}
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		message := &PrivateMessage{
			SessionID:  session.ID,
			AccountID:  account.ID,
			Provider:   account.Provider,
			Direction:  MessageDirectionInbound,
			SenderType: SenderTypeUser,
			Content:    "历史消息",
		}
		if i == 11 {
			message.Content = "价格"
		}
		if err := repo.CreateMessage(ctx, message); err != nil {
			t.Fatal(err)
		}
		if i == 11 {
			task := &DirectMessageReplyTask{
				SessionID:        session.ID,
				InboundMessageID: &message.ID,
				AccountID:        account.ID,
				Provider:         account.Provider,
				Status:           DMTaskStatusPending,
			}
			if err := repo.CreateReplyTask(ctx, task); err != nil {
				t.Fatal(err)
			}
		}
	}

	if err := service.ProcessPendingReplyTasks(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if primary.calls != 1 {
		t.Fatalf("primary generator calls = %d, want 1", primary.calls)
	}
	if len(primary.lastReq.RecentMessages) != 10 {
		t.Fatalf("recent messages = %d, want 10", len(primary.lastReq.RecentMessages))
	}
	if primary.lastReq.UserMessage != "价格" {
		t.Fatalf("user message = %q, want 价格", primary.lastReq.UserMessage)
	}
}

func newDMTestService(db *gorm.DB, primary DirectMessageReplyGenerator, fallback DirectMessageReplyGenerator, outbox SendDirectMessageOutboxCreator) *Service {
	return NewService(
		NewRepository(db),
		accounts.NewRepository(db),
		comments.NewRepository(db),
		posts.NewRepository(db),
		leads.NewRepository(db),
		adapters.NewRegistry(douyin.NewMockProvider()),
		primary,
		fallback,
		outbox,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
}

func newDMTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&accounts.SocialAccount{},
		&posts.SocialPost{},
		&comments.SocialComment{},
		&leads.LeadRecord{},
		&PrivateMessageSession{},
		&PrivateMessage{},
		&DirectMessageReplyTask{},
	); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_test_pm_sessions_account_user ON private_message_sessions(account_id, external_user_id)").Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func createDMTestAccount(t *testing.T, db *gorm.DB) *accounts.SocialAccount {
	t.Helper()
	account := &accounts.SocialAccount{
		TenantID:              uuid.New(),
		Provider:              adapters.ProviderDouyin,
		AccountName:           "测试账号",
		ExternalAccountID:     "mock_account",
		AccessTokenEncrypted:  "mock_access_token",
		RefreshTokenEncrypted: "mock_refresh_token",
		Status:                accounts.StatusActive,
	}
	if err := accounts.NewRepository(db).Create(context.Background(), account); err != nil {
		t.Fatal(err)
	}
	return account
}

type recordingGenerator struct {
	calls   int
	reply   string
	err     error
	lastReq GenerateDirectMessageReplyRequest
}

func (g *recordingGenerator) Generate(ctx context.Context, req GenerateDirectMessageReplyRequest) (*GenerateDirectMessageReplyResult, error) {
	g.calls++
	g.lastReq = req
	if g.err != nil {
		return nil, g.err
	}
	return &GenerateDirectMessageReplyResult{
		ReplyText:   g.reply,
		RiskLevel:   RiskLevelLow,
		GeneratedBy: GeneratedByLLM,
	}, nil
}

type recordingDMOutbox struct {
	taskIDs []uuid.UUID
}

func (o *recordingDMOutbox) CreateSendDirectMessageJob(ctx context.Context, replyTaskID uuid.UUID) error {
	o.taskIDs = append(o.taskIDs, replyTaskID)
	return nil
}
