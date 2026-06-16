package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/adapters/douyin"
	"channel-gateway/internal/comments"
	"channel-gateway/internal/direct_messages"
	"channel-gateway/internal/leads"
	tokencrypto "channel-gateway/internal/pkg/crypto"
	"channel-gateway/internal/posts"
	"channel-gateway/internal/replies"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestServiceProcessDue_ReplyCommentUpdatesBusinessState(t *testing.T) {
	ctx := context.Background()
	db := newOutboxTestDB(t)
	service := newOutboxTestService(db)
	account := createOutboxTestAccount(t, db)
	post := &posts.SocialPost{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalPostID: "mock_post_001",
		Title:          "课程咨询",
	}
	if _, err := posts.NewRepository(db).UpsertByExternalID(ctx, post); err != nil {
		t.Fatal(err)
	}
	savedPost, err := posts.NewRepository(db).GetByExternalID(ctx, account.ID, post.ExternalPostID)
	if err != nil {
		t.Fatal(err)
	}
	comment := &comments.SocialComment{
		AccountID:         account.ID,
		PostID:            &savedPost.ID,
		Provider:          account.Provider,
		ExternalCommentID: "comment_001",
		ExternalUserID:    "user_001",
		UserNickname:      "小丸子",
		Content:           "多少钱？",
		Intent:            comments.IntentPrice,
		Status:            comments.StatusReplyCreated,
	}
	_, savedComment, err := comments.NewRepository(db).CreateIfNotExists(ctx, comment)
	if err != nil {
		t.Fatal(err)
	}
	task := &replies.ReplyTask{
		CommentID:   savedComment.ID,
		AccountID:   account.ID,
		Provider:    account.Provider,
		ReplyText:   "可以的，私信我回复「价格」，我把详细信息发你～",
		GeneratedBy: replies.GeneratedByRule,
		Status:      replies.TaskStatusApproved,
		RiskLevel:   replies.RiskLevelLow,
	}
	if err := replies.NewRepository(db).CreateTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	lead := &leads.LeadRecord{
		CommentID:            &savedComment.ID,
		AccountID:            account.ID,
		Provider:             account.Provider,
		ExternalUserID:       savedComment.ExternalUserID,
		Nickname:             savedComment.UserNickname,
		Intent:               comments.IntentPrice,
		LeadScore:            80,
		PrivateMessageStatus: leads.PrivateMessageAwaitingUser,
		Status:               leads.StatusNew,
	}
	if err := leads.NewRepository(db).Create(ctx, lead); err != nil {
		t.Fatal(err)
	}
	if err := service.CreateReplyCommentJob(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessDue(ctx, 10); err != nil {
		t.Fatal(err)
	}

	sentTask, err := replies.NewRepository(db).GetTaskByID(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sentTask.Status != replies.TaskStatusSent {
		t.Fatalf("reply task status = %s, want %s", sentTask.Status, replies.TaskStatusSent)
	}
	repliedComment, err := comments.NewRepository(db).GetByID(ctx, savedComment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if repliedComment.Status != comments.StatusReplied {
		t.Fatalf("comment status = %s, want %s", repliedComment.Status, comments.StatusReplied)
	}
	guidedLead, err := leads.NewRepository(db).GetByID(ctx, lead.ID)
	if err != nil {
		t.Fatal(err)
	}
	if guidedLead.Status != leads.StatusGuided {
		t.Fatalf("lead status = %s, want %s", guidedLead.Status, leads.StatusGuided)
	}
	jobs, err := NewRepository(db).ListDue(ctx, 10, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Fatalf("due jobs = %d, want 0 after success", len(jobs))
	}
}

func TestServiceProcessDue_ReplyCommentDoesNotMarkSentBeforeLeadUpdate(t *testing.T) {
	ctx := context.Background()
	db := newOutboxTestDB(t)
	service := newOutboxTestService(db)
	account := createOutboxTestAccount(t, db)
	post := &posts.SocialPost{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalPostID: "mock_post_001",
		Title:          "课程咨询",
	}
	if _, err := posts.NewRepository(db).UpsertByExternalID(ctx, post); err != nil {
		t.Fatal(err)
	}
	savedPost, err := posts.NewRepository(db).GetByExternalID(ctx, account.ID, post.ExternalPostID)
	if err != nil {
		t.Fatal(err)
	}
	comment := &comments.SocialComment{
		AccountID:         account.ID,
		PostID:            &savedPost.ID,
		Provider:          account.Provider,
		ExternalCommentID: "comment_001",
		ExternalUserID:    "user_001",
		UserNickname:      "小丸子",
		Content:           "多少钱？",
		Intent:            comments.IntentPrice,
		Status:            comments.StatusReplyCreated,
	}
	_, savedComment, err := comments.NewRepository(db).CreateIfNotExists(ctx, comment)
	if err != nil {
		t.Fatal(err)
	}
	task := &replies.ReplyTask{
		CommentID:   savedComment.ID,
		AccountID:   account.ID,
		Provider:    account.Provider,
		ReplyText:   "可以的，私信我回复「价格」，我把详细信息发你～",
		GeneratedBy: replies.GeneratedByRule,
		Status:      replies.TaskStatusApproved,
		RiskLevel:   replies.RiskLevelLow,
	}
	if err := replies.NewRepository(db).CreateTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	lead := &leads.LeadRecord{
		CommentID:            &savedComment.ID,
		AccountID:            account.ID,
		Provider:             account.Provider,
		ExternalUserID:       savedComment.ExternalUserID,
		Nickname:             savedComment.UserNickname,
		Intent:               comments.IntentPrice,
		LeadScore:            80,
		PrivateMessageStatus: leads.PrivateMessageAwaitingUser,
		Status:               leads.StatusNew,
	}
	if err := leads.NewRepository(db).Create(ctx, lead); err != nil {
		t.Fatal(err)
	}
	failUpdatesForTable(t, db, "lead_records")
	if err := service.CreateReplyCommentJob(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessDue(ctx, 10); err != nil {
		t.Fatal(err)
	}

	updatedTask, err := replies.NewRepository(db).GetTaskByID(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedTask.Status == replies.TaskStatusSent {
		t.Fatalf("reply task status = %s, want not sent after lead update failure", updatedTask.Status)
	}
}

func TestServiceProcessDue_SendDirectMessageWritesOutboundAndIncrementsTurn(t *testing.T) {
	ctx := context.Background()
	db := newOutboxTestDB(t)
	service := newOutboxTestService(db)
	account := createOutboxTestAccount(t, db)
	dmRepo := direct_messages.NewRepository(db)
	session := &direct_messages.PrivateMessageSession{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalUserID: "user_dm",
		UserNickname:   "私信用户",
		Status:         direct_messages.SessionStatusOpen,
		BotEnabled:     true,
	}
	if err := dmRepo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	task := &direct_messages.DirectMessageReplyTask{
		SessionID:   session.ID,
		AccountID:   account.ID,
		Provider:    account.Provider,
		ReplyText:   "可以的，你想先了解哪一类价格？",
		GeneratedBy: direct_messages.GeneratedByFallback,
		Status:      direct_messages.DMTaskStatusApproved,
		RiskLevel:   direct_messages.RiskLevelLow,
	}
	if err := dmRepo.CreateReplyTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := service.CreateSendDirectMessageJob(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessDue(ctx, 10); err != nil {
		t.Fatal(err)
	}
	sentTask, err := dmRepo.GetReplyTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sentTask.Status != direct_messages.DMTaskStatusSent {
		t.Fatalf("dm task status = %s, want %s", sentTask.Status, direct_messages.DMTaskStatusSent)
	}
	updatedSession, err := dmRepo.GetSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedSession.BotTurnCount != 1 {
		t.Fatalf("bot turn count = %d, want 1", updatedSession.BotTurnCount)
	}
	messages, err := dmRepo.ListMessages(ctx, session.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 || messages[0].Direction != direct_messages.MessageDirectionOutbound || messages[0].SenderType != direct_messages.SenderTypeBot {
		t.Fatalf("messages = %+v, want one outbound bot message", messages)
	}
}

func TestServiceProcessDue_SendDirectMessageDoesNotMarkSentBeforeTurnIncrement(t *testing.T) {
	ctx := context.Background()
	db := newOutboxTestDB(t)
	service := newOutboxTestService(db)
	account := createOutboxTestAccount(t, db)
	dmRepo := direct_messages.NewRepository(db)
	session := &direct_messages.PrivateMessageSession{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalUserID: "user_dm",
		UserNickname:   "私信用户",
		Status:         direct_messages.SessionStatusOpen,
		BotEnabled:     true,
	}
	if err := dmRepo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	task := &direct_messages.DirectMessageReplyTask{
		SessionID:   session.ID,
		AccountID:   account.ID,
		Provider:    account.Provider,
		ReplyText:   "可以的，你想先了解哪一类价格？",
		GeneratedBy: direct_messages.GeneratedByFallback,
		Status:      direct_messages.DMTaskStatusApproved,
		RiskLevel:   direct_messages.RiskLevelLow,
	}
	if err := dmRepo.CreateReplyTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	failUpdatesForTable(t, db, "private_message_sessions")
	if err := service.CreateSendDirectMessageJob(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessDue(ctx, 10); err != nil {
		t.Fatal(err)
	}

	updatedTask, err := dmRepo.GetReplyTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedTask.Status == direct_messages.DMTaskStatusSent {
		t.Fatalf("dm task status = %s, want not sent after turn increment failure", updatedTask.Status)
	}
}

func TestServiceProcessDue_SendDirectMessagePassesDecryptedAccessToken(t *testing.T) {
	ctx := context.Background()
	db := newOutboxTestDB(t)
	account := createOutboxTestAccount(t, db)
	capturingProvider := &tokenCapturingProvider{SocialProvider: douyin.NewMockProvider()}
	service := NewService(
		NewRepository(db),
		accounts.NewRepository(db),
		comments.NewRepository(db),
		posts.NewRepository(db),
		replies.NewRepository(db),
		leads.NewRepository(db),
		direct_messages.NewRepository(db),
		adapters.NewRegistry(capturingProvider),
		testTokenCrypto(),
	)
	dmRepo := direct_messages.NewRepository(db)
	session := &direct_messages.PrivateMessageSession{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalUserID: "user_dm",
		UserNickname:   "私信用户",
		Status:         direct_messages.SessionStatusOpen,
		BotEnabled:     true,
	}
	if err := dmRepo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	task := &direct_messages.DirectMessageReplyTask{
		SessionID:   session.ID,
		AccountID:   account.ID,
		Provider:    account.Provider,
		ReplyText:   "可以的，你想先了解哪一类价格？",
		GeneratedBy: direct_messages.GeneratedByFallback,
		Status:      direct_messages.DMTaskStatusApproved,
		RiskLevel:   direct_messages.RiskLevelLow,
	}
	if err := dmRepo.CreateReplyTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := service.CreateSendDirectMessageJob(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.ProcessDue(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if capturingProvider.directMessageAccessToken != "mock_access_token" {
		t.Fatalf("provider access token = %q, want decrypted token", capturingProvider.directMessageAccessToken)
	}
	if capturingProvider.directMessageAccessToken == account.AccessTokenEncrypted {
		t.Fatal("provider received encrypted access token")
	}
}

func newOutboxTestService(db *gorm.DB) *Service {
	return NewService(
		NewRepository(db),
		accounts.NewRepository(db),
		comments.NewRepository(db),
		posts.NewRepository(db),
		replies.NewRepository(db),
		leads.NewRepository(db),
		direct_messages.NewRepository(db),
		adapters.NewRegistry(douyin.NewMockProvider()),
		testTokenCrypto(),
	)
}

func newOutboxTestDB(t *testing.T) *gorm.DB {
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
		&replies.ReplyRule{},
		&replies.ReplyTask{},
		&leads.LeadRecord{},
		&direct_messages.PrivateMessageSession{},
		&direct_messages.PrivateMessage{},
		&direct_messages.DirectMessageReplyTask{},
		&Job{},
	); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"CREATE UNIQUE INDEX idx_test_posts_account_external ON social_posts(account_id, external_post_id)",
		"CREATE UNIQUE INDEX idx_test_comments_account_external ON social_comments(account_id, external_comment_id)",
	} {
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func failUpdatesForTable(t *testing.T, db *gorm.DB, table string) {
	t.Helper()
	name := "test_fail_update_" + table
	if err := db.Callback().Update().Before("gorm:update").Register(name, func(tx *gorm.DB) {
		if tx.Statement.Schema != nil && tx.Statement.Schema.Table == table {
			tx.AddError(errors.New("forced update failure for " + table))
		}
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Callback().Update().Remove(name); err != nil {
			t.Logf("remove update callback %s: %v", name, err)
		}
	})
}

type tokenCapturingProvider struct {
	adapters.SocialProvider
	directMessageAccessToken string
}

func (p *tokenCapturingProvider) SendDirectMessage(ctx context.Context, req adapters.SendDirectMessageRequest) (*adapters.SendDirectMessageResult, error) {
	p.directMessageAccessToken = req.AccessToken
	return p.SocialProvider.SendDirectMessage(ctx, req)
}

func createOutboxTestAccount(t *testing.T, db *gorm.DB) *accounts.SocialAccount {
	t.Helper()
	crypto := testTokenCrypto()
	accessToken, err := crypto.Encrypt("mock_access_token")
	if err != nil {
		t.Fatal(err)
	}
	refreshToken, err := crypto.Encrypt("mock_refresh_token")
	if err != nil {
		t.Fatal(err)
	}
	account := &accounts.SocialAccount{
		TenantID:              uuid.New(),
		Provider:              adapters.ProviderDouyin,
		AccountName:           "测试账号",
		ExternalAccountID:     "mock_account",
		AccessTokenEncrypted:  accessToken,
		RefreshTokenEncrypted: refreshToken,
		Status:                accounts.StatusActive,
	}
	if err := accounts.NewRepository(db).Create(context.Background(), account); err != nil {
		t.Fatal(err)
	}
	return account
}

func testTokenCrypto() *tokencrypto.TokenCrypto {
	crypto, err := tokencrypto.NewTokenCrypto("test-token-encryption-key")
	if err != nil {
		panic(err)
	}
	return crypto
}
