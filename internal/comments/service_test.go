package comments

import (
	"context"
	"testing"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/adapters/douyin"
	"channel-gateway/internal/leads"
	tokencrypto "channel-gateway/internal/pkg/crypto"
	"channel-gateway/internal/posts"
	"channel-gateway/internal/replies"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestServiceSyncCommentsPassesDecryptedAccessToken(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&accounts.SocialAccount{},
		&posts.SocialPost{},
		&SocialComment{},
		&replies.ReplyRule{},
		&replies.ReplyTask{},
		&leads.LeadRecord{},
	); err != nil {
		t.Fatal(err)
	}
	crypto := testTokenCrypto()
	account := createCommentServiceTestAccount(t, db, crypto)
	post := &posts.SocialPost{
		AccountID:      account.ID,
		Provider:       account.Provider,
		ExternalPostID: "post_token_test",
		Title:          "Token 测试作品",
		PublishedAt:    ptrTime(time.Now().UTC()),
	}
	if err := db.WithContext(ctx).Create(post).Error; err != nil {
		t.Fatal(err)
	}
	provider := &commentTokenCapturingProvider{SocialProvider: douyin.NewMockProvider()}
	service := NewService(
		accounts.NewRepository(db),
		posts.NewRepository(db),
		NewRepository(db),
		replies.NewService(replies.NewRepository(db)),
		leads.NewService(leads.NewRepository(db)),
		adapters.NewRegistry(provider),
		crypto,
	)

	if _, err := service.SyncComments(ctx, account.ID); err != nil {
		t.Fatal(err)
	}
	if provider.accessToken != "mock_access_token" {
		t.Fatalf("provider access token = %q, want decrypted token", provider.accessToken)
	}
	if provider.accessToken == account.AccessTokenEncrypted {
		t.Fatal("provider received encrypted access token")
	}
}

type commentTokenCapturingProvider struct {
	adapters.SocialProvider
	accessToken string
}

func (p *commentTokenCapturingProvider) ListComments(ctx context.Context, req adapters.ListCommentsRequest) (*adapters.ListCommentsResult, error) {
	p.accessToken = req.AccessToken
	return &adapters.ListCommentsResult{}, nil
}

func createCommentServiceTestAccount(t *testing.T, db *gorm.DB, crypto *tokencrypto.TokenCrypto) *accounts.SocialAccount {
	t.Helper()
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

func ptrTime(value time.Time) *time.Time {
	return &value
}

func testTokenCrypto() *tokencrypto.TokenCrypto {
	crypto, err := tokencrypto.NewTokenCrypto("test-token-encryption-key")
	if err != nil {
		panic(err)
	}
	return crypto
}
