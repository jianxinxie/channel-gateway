package posts

import (
	"context"
	"fmt"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	tokencrypto "channel-gateway/internal/pkg/crypto"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Service struct {
	accounts  *accounts.Repository
	posts     *Repository
	providers *adapters.Registry
	crypto    *tokencrypto.TokenCrypto
}

type SyncResult struct {
	AccountID string `json:"account_id"`
	Provider  string `json:"provider"`
	Upserted  int    `json:"upserted"`
}

func NewService(accounts *accounts.Repository, posts *Repository, providers *adapters.Registry, crypto *tokencrypto.TokenCrypto) *Service {
	return &Service{accounts: accounts, posts: posts, providers: providers, crypto: crypto}
}

func (s *Service) SyncPosts(ctx context.Context, accountID uuid.UUID) (*SyncResult, error) {
	account, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	provider, err := s.providers.Get(account.Provider)
	if err != nil {
		return nil, err
	}
	accessToken, err := s.decryptAccessToken(account)
	if err != nil {
		return nil, err
	}
	result, err := provider.ListPosts(ctx, adapters.ListPostsRequest{
		AccountID:   account.ID.String(),
		AccessToken: accessToken,
		Limit:       20,
	})
	if err != nil {
		return nil, err
	}
	for _, item := range result.Items {
		publishedAt := item.PublishedAt
		post := &SocialPost{
			AccountID:      account.ID,
			Provider:       account.Provider,
			ExternalPostID: item.ExternalPostID,
			Title:          item.Title,
			CoverURL:       item.CoverURL,
			PostURL:        item.PostURL,
			PublishedAt:    &publishedAt,
			Metadata:       datatypes.JSONMap(item.RawPayload),
		}
		if _, err := s.posts.UpsertByExternalID(ctx, post); err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	_ = s.accounts.UpdateLastSyncAt(ctx, account.ID, now)
	return &SyncResult{
		AccountID: account.ID.String(),
		Provider:  account.Provider,
		Upserted:  len(result.Items),
	}, nil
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

func (s *Service) SyncAllActiveAccounts(ctx context.Context) error {
	items, err := s.accounts.ListActive(ctx)
	if err != nil {
		return err
	}
	for _, account := range items {
		if _, err := s.SyncPosts(ctx, account.ID); err != nil {
			return err
		}
	}
	return nil
}
