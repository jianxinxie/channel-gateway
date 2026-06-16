package leads

import (
	"context"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

type CreateFromCommentRequest struct {
	CommentID      uuid.UUID
	AccountID      uuid.UUID
	Provider       string
	ExternalUserID string
	Nickname       string
	Intent         string
	LeadScore      int
	SourcePostID   *uuid.UUID
	GuideKeyword   string
	GuideReplyText string
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateFromComment(ctx context.Context, req CreateFromCommentRequest) (*LeadRecord, error) {
	commentID := req.CommentID
	lead := &LeadRecord{
		CommentID:            &commentID,
		AccountID:            req.AccountID,
		Provider:             req.Provider,
		ExternalUserID:       req.ExternalUserID,
		Nickname:             req.Nickname,
		Intent:               req.Intent,
		LeadScore:            req.LeadScore,
		SourcePostID:         req.SourcePostID,
		GuideKeyword:         req.GuideKeyword,
		GuideReplyText:       req.GuideReplyText,
		PrivateMessageStatus: PrivateMessageAwaitingUser,
		Status:               StatusNew,
	}
	if err := s.repo.Create(ctx, lead); err != nil {
		return nil, err
	}
	return lead, nil
}
