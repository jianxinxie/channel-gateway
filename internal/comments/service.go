package comments

import (
	"context"
	"fmt"
	"time"

	"channel-gateway/internal/accounts"
	"channel-gateway/internal/adapters"
	"channel-gateway/internal/leads"
	tokencrypto "channel-gateway/internal/pkg/crypto"
	"channel-gateway/internal/posts"
	"channel-gateway/internal/replies"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Service struct {
	accounts  *accounts.Repository
	posts     *posts.Repository
	comments  *Repository
	replies   *replies.Service
	leads     *leads.Service
	providers *adapters.Registry
	crypto    *tokencrypto.TokenCrypto
}

type SyncResult struct {
	AccountID          string `json:"account_id"`
	Provider           string `json:"provider"`
	PostsScanned       int    `json:"posts_scanned"`
	NewComments        int    `json:"new_comments"`
	IgnoredComments    int    `json:"ignored_comments"`
	ReplyTasksCreated  int    `json:"reply_tasks_created"`
	ManualRequired     int    `json:"manual_required"`
	LeadRecordsCreated int    `json:"lead_records_created"`
}

func NewService(
	accounts *accounts.Repository,
	posts *posts.Repository,
	comments *Repository,
	replies *replies.Service,
	leads *leads.Service,
	providers *adapters.Registry,
	crypto *tokencrypto.TokenCrypto,
) *Service {
	return &Service{
		accounts:  accounts,
		posts:     posts,
		comments:  comments,
		replies:   replies,
		leads:     leads,
		providers: providers,
		crypto:    crypto,
	}
}

func (s *Service) SyncComments(ctx context.Context, accountID uuid.UUID) (*SyncResult, error) {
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
	postItems, err := s.posts.ListByAccountID(ctx, account.ID)
	if err != nil {
		return nil, err
	}

	result := &SyncResult{
		AccountID:    account.ID.String(),
		Provider:     account.Provider,
		PostsScanned: len(postItems),
	}
	for _, post := range postItems {
		commentResult, err := provider.ListComments(ctx, adapters.ListCommentsRequest{
			AccountID:      account.ID.String(),
			AccessToken:    accessToken,
			ExternalPostID: post.ExternalPostID,
			Limit:          50,
		})
		if err != nil {
			return nil, err
		}
		for _, item := range commentResult.Items {
			intent := AnalyzeIntent(item.Content)
			postID := post.ID
			commentStatus := StatusNew
			switch {
			case intent.Risk:
				commentStatus = StatusManualRequired
			case intent.HighValue:
				commentStatus = StatusReplyCreated
			default:
				commentStatus = StatusIgnored
			}
			commentedAt := item.CommentedAt
			comment := &SocialComment{
				AccountID:               account.ID,
				PostID:                  &postID,
				Provider:                account.Provider,
				ExternalCommentID:       item.ExternalCommentID,
				ParentExternalCommentID: item.ParentExternalCommentID,
				ExternalUserID:          item.ExternalUserID,
				UserNickname:            item.UserNickname,
				Content:                 item.Content,
				Intent:                  intent.Intent,
				Status:                  commentStatus,
				RawPayload:              datatypes.JSONMap(item.RawPayload),
				CommentedAt:             &commentedAt,
			}
			created, saved, err := s.comments.CreateIfNotExists(ctx, comment)
			if err != nil {
				return nil, err
			}
			if !created {
				continue
			}
			result.NewComments++
			switch {
			case intent.Risk:
				_, createdTask, err := s.replies.CreateManualRequiredTask(ctx, replies.CreateGuideTaskRequest{
					CommentID: saved.ID,
					AccountID: saved.AccountID,
					Provider:  saved.Provider,
					Intent:    saved.Intent,
				}, "高风险评论命中关键词: "+intent.RiskReason)
				if err != nil {
					return nil, err
				}
				if createdTask {
					result.ReplyTasksCreated++
					result.ManualRequired++
				}
			case intent.HighValue:
				taskResult, err := s.replies.CreateGuideTask(ctx, replies.CreateGuideTaskRequest{
					CommentID: saved.ID,
					AccountID: saved.AccountID,
					Provider:  saved.Provider,
					Intent:    saved.Intent,
				})
				if err != nil {
					return nil, err
				}
				if taskResult.Created {
					result.ReplyTasksCreated++
					if taskResult.Task != nil && taskResult.Task.Status == replies.TaskStatusManualRequired {
						result.ManualRequired++
					}
					leadScore := intent.LeadScore
					if leadScore == 0 {
						leadScore = taskResult.Guide.DefaultScore
					}
					if _, err := s.leads.CreateFromComment(ctx, leads.CreateFromCommentRequest{
						CommentID:      saved.ID,
						AccountID:      saved.AccountID,
						Provider:       saved.Provider,
						ExternalUserID: saved.ExternalUserID,
						Nickname:       saved.UserNickname,
						Intent:         saved.Intent,
						LeadScore:      leadScore,
						SourcePostID:   saved.PostID,
						GuideKeyword:   taskResult.Guide.Keyword,
						GuideReplyText: taskResult.Guide.ReplyText,
					}); err != nil {
						return nil, err
					}
					result.LeadRecordsCreated++
				}
			default:
				result.IgnoredComments++
			}
		}
		_ = s.posts.UpdateLastCommentSyncAt(ctx, post.ID, time.Now().UTC())
	}
	_ = s.accounts.UpdateLastSyncAt(ctx, account.ID, time.Now().UTC())
	return result, nil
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
	accounts, err := s.accounts.ListActive(ctx)
	if err != nil {
		return err
	}
	for _, account := range accounts {
		if _, err := s.SyncComments(ctx, account.ID); err != nil {
			return err
		}
	}
	return nil
}
