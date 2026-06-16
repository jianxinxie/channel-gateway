package posts

import (
	"context"
	"testing"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/adapters/douyin"
	tokencrypto "channel-gateway/internal/pkg/crypto"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestServiceSyncPostsPassesDecryptedAccessToken(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&accounts.SocialAccount{}, &SocialPost{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_test_posts_account_external ON social_posts(account_id, external_post_id)").Error; err != nil {
		t.Fatal(err)
	}
	crypto := testTokenCrypto()
	account := createPostServiceTestAccount(t, db, crypto)
	provider := &postTokenCapturingProvider{SocialProvider: douyin.NewMockProvider()}
	service := NewService(accounts.NewRepository(db), NewRepository(db), adapters.NewRegistry(provider), crypto)

	if _, err := service.SyncPosts(ctx, account.ID); err != nil {
		t.Fatal(err)
	}
	if provider.accessToken != "mock_access_token" {
		t.Fatalf("provider access token = %q, want decrypted token", provider.accessToken)
	}
	if provider.accessToken == account.AccessTokenEncrypted {
		t.Fatal("provider received encrypted access token")
	}
}

type postTokenCapturingProvider struct {
	adapters.SocialProvider
	accessToken string
}

func (p *postTokenCapturingProvider) ListPosts(ctx context.Context, req adapters.ListPostsRequest) (*adapters.ListPostsResult, error) {
	p.accessToken = req.AccessToken
	return &adapters.ListPostsResult{
		Items: []adapters.PostItem{{
			ExternalPostID: "post_token_test",
			Title:          "Token 测试作品",
			PublishedAt:    time.Now().UTC(),
			RawPayload:     map[string]any{"source": "test"},
		}},
	}, nil
}

func createPostServiceTestAccount(t *testing.T, db *gorm.DB, crypto *tokencrypto.TokenCrypto) *accounts.SocialAccount {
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

func testTokenCrypto() *tokencrypto.TokenCrypto {
	crypto, err := tokencrypto.NewTokenCrypto("test-token-encryption-key")
	if err != nil {
		panic(err)
	}
	return crypto
}
