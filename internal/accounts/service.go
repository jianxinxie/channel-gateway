package accounts

import (
	"context"
	"fmt"
	"strings"
	"time"

	"channel-gateway/internal/adapters"
	tokencrypto "channel-gateway/internal/pkg/crypto"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Service struct {
	repo      *Repository
	providers *adapters.Registry
	crypto    *tokencrypto.TokenCrypto
}

type CreateMockAccountRequest struct {
	TenantID    string `json:"tenant_id"`
	Provider    string `json:"provider"`
	AccountName string `json:"account_name"`
}

type TokenRefreshResult struct {
	Scanned   int `json:"scanned"`
	Refreshed int `json:"refreshed"`
	Failed    int `json:"failed"`
}

func NewService(repo *Repository, providers *adapters.Registry, crypto *tokencrypto.TokenCrypto) *Service {
	return &Service{repo: repo, providers: providers, crypto: crypto}
}

func (s *Service) CreateMockAccount(ctx context.Context, req CreateMockAccountRequest) (*SocialAccount, error) {
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, err
	}
	providerCode := req.Provider
	if providerCode == "" {
		providerCode = adapters.ProviderDouyin
	}
	if _, err := s.providers.Get(providerCode); err != nil {
		return nil, err
	}

	accountName := req.AccountName
	if accountName == "" {
		accountName = "测试账号"
	}

	accessToken, err := s.crypto.Encrypt("mock_access_token")
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.crypto.Encrypt("mock_refresh_token")
	if err != nil {
		return nil, err
	}

	account := &SocialAccount{
		TenantID:              tenantID,
		Provider:              providerCode,
		AccountName:           accountName,
		ExternalAccountID:     "mock_" + providerCode + "_" + uuid.NewString(),
		AccessTokenEncrypted:  accessToken,
		RefreshTokenEncrypted: refreshToken,
		Scopes:                "mock",
		Status:                StatusActive,
		Config: datatypes.JSONMap{
			"mock": true,
		},
	}
	if err := s.repo.Create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *Service) ListAccounts(ctx context.Context, limit int) ([]SocialAccount, error) {
	return s.repo.List(ctx, limit)
}

func (s *Service) RefreshExpiringTokens(ctx context.Context, within time.Duration) (*TokenRefreshResult, error) {
	if within <= 0 {
		within = 30 * time.Minute
	}
	accounts, err := s.repo.ListTokenExpiring(ctx, time.Now().UTC().Add(within), 100)
	if err != nil {
		return nil, fmt.Errorf("list expiring accounts: %w", err)
	}
	result := &TokenRefreshResult{Scanned: len(accounts)}
	for _, account := range accounts {
		if err := s.refreshAccountToken(ctx, account); err != nil {
			result.Failed++
			_ = s.repo.UpdateStatus(ctx, account.ID, StatusError)
			continue
		}
		result.Refreshed++
	}
	return result, nil
}

func (s *Service) refreshAccountToken(ctx context.Context, account SocialAccount) error {
	provider, err := s.providers.Get(account.Provider)
	if err != nil {
		return err
	}
	refreshToken, err := s.crypto.Decrypt(account.RefreshTokenEncrypted)
	if err != nil {
		return fmt.Errorf("decrypt refresh token: %w", err)
	}
	token, err := provider.RefreshToken(ctx, adapters.RefreshTokenRequest{RefreshToken: refreshToken})
	if err != nil {
		return fmt.Errorf("refresh provider token: %w", err)
	}
	accessTokenEncrypted, err := s.crypto.Encrypt(token.AccessToken)
	if err != nil {
		return fmt.Errorf("encrypt access token: %w", err)
	}
	nextRefreshToken := token.RefreshToken
	if nextRefreshToken == "" {
		nextRefreshToken = refreshToken
	}
	refreshTokenEncrypted, err := s.crypto.Encrypt(nextRefreshToken)
	if err != nil {
		return fmt.Errorf("encrypt refresh token: %w", err)
	}
	expiresAt := token.ExpiresAt.UTC()
	return s.repo.UpdateTokens(ctx, account.ID, accessTokenEncrypted, refreshTokenEncrypted, strings.Join(token.Scopes, ","), &expiresAt)
}

func (s *Service) BuildOAuthURL(ctx context.Context, providerCode, tenantID, redirectURI, state string) (string, string, error) {
	if state == "" {
		state = tenantID
	}
	provider, err := s.providers.Get(providerCode)
	if err != nil {
		return "", "", err
	}
	oauthURL, err := provider.BuildOAuthURL(ctx, adapters.BuildOAuthURLRequest{
		TenantID:    tenantID,
		RedirectURI: redirectURI,
		State:       state,
	})
	return oauthURL, state, err
}

func (s *Service) HandleOAuthCallback(ctx context.Context, providerCode, code, redirectURI, state string) (*SocialAccount, error) {
	tenantID, err := uuid.Parse(state)
	if err != nil {
		return nil, err
	}
	provider, err := s.providers.Get(providerCode)
	if err != nil {
		return nil, err
	}
	token, err := provider.ExchangeCode(ctx, adapters.ExchangeCodeRequest{
		Code:        code,
		RedirectURI: redirectURI,
	})
	if err != nil {
		return nil, err
	}
	accessToken, err := s.crypto.Encrypt(token.AccessToken)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.crypto.Encrypt(token.RefreshToken)
	if err != nil {
		return nil, err
	}
	account := &SocialAccount{
		TenantID:              tenantID,
		Provider:              providerCode,
		AccountName:           token.AccountName,
		ExternalAccountID:     token.ExternalAccountID,
		AccessTokenEncrypted:  accessToken,
		RefreshTokenEncrypted: refreshToken,
		Scopes:                strings.Join(token.Scopes, ","),
		Status:                StatusActive,
		TokenExpiresAt:        &token.ExpiresAt,
		Config: datatypes.JSONMap{
			"oauth_state": state,
		},
	}
	if err := s.repo.Create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}
