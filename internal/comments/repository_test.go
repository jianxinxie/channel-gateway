package comments

import (
	"context"
	"testing"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestRepositoryCreateIfNotExistsDeduplicatesExternalComment(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&accounts.SocialAccount{}, &SocialComment{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_test_comments_account_external ON social_comments(account_id, external_comment_id)").Error; err != nil {
		t.Fatal(err)
	}
	account := &accounts.SocialAccount{
		TenantID:              uuid.New(),
		Provider:              adapters.ProviderDouyin,
		AccountName:           "测试账号",
		ExternalAccountID:     "mock_account",
		AccessTokenEncrypted:  "mock_access_token",
		RefreshTokenEncrypted: "mock_refresh_token",
		Status:                accounts.StatusActive,
	}
	if err := accounts.NewRepository(db).Create(ctx, account); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	comment := &SocialComment{
		AccountID:         account.ID,
		Provider:          adapters.ProviderDouyin,
		ExternalCommentID: "same_external_comment",
		Content:           "多少钱？",
		Intent:            IntentPrice,
		Status:            StatusReplyCreated,
	}
	created, first, err := repo.CreateIfNotExists(ctx, comment)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first insert created = false, want true")
	}
	created, second, err := repo.CreateIfNotExists(ctx, &SocialComment{
		AccountID:         account.ID,
		Provider:          adapters.ProviderDouyin,
		ExternalCommentID: "same_external_comment",
		Content:           "多少钱？",
		Intent:            IntentPrice,
		Status:            StatusReplyCreated,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("second insert created = true, want false")
	}
	if second.ID != first.ID {
		t.Fatalf("dedup returned id = %s, want existing %s", second.ID, first.ID)
	}
	var count int64
	if err := db.Model(&SocialComment{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("comment count = %d, want 1", count)
	}
}
