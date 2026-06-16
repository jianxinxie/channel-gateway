package replies

import (
	"context"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

type CreateGuideTaskRequest struct {
	CommentID uuid.UUID
	AccountID uuid.UUID
	Provider  string
	Intent    string
}

type CreateGuideTaskResult struct {
	Created      bool
	Task         *ReplyTask
	Guide        GuideReply
	PolicyResult PolicyResult
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateGuideTask(ctx context.Context, req CreateGuideTaskRequest) (*CreateGuideTaskResult, error) {
	exists, err := s.repo.HasTaskForComment(ctx, req.CommentID)
	if err != nil {
		return nil, err
	}
	if exists {
		return &CreateGuideTaskResult{Created: false}, nil
	}

	guide := GenerateGuideReply(req.Intent)
	policy := CheckCommentReply(guide.ReplyText, req.Intent)
	status := TaskStatusPending
	if !policy.Allowed || policy.ManualNeeded {
		status = TaskStatusManualRequired
	}
	task := &ReplyTask{
		CommentID:    req.CommentID,
		AccountID:    req.AccountID,
		Provider:     req.Provider,
		ReplyType:    ReplyTypePublicComment,
		ReplyText:    guide.ReplyText,
		GeneratedBy:  guide.GeneratedBy,
		Status:       status,
		RiskLevel:    policy.RiskLevel,
		ErrorMessage: policy.FailureReason,
	}
	if task.RiskLevel == "" {
		task.RiskLevel = RiskLevelLow
	}
	if err := s.repo.CreateTask(ctx, task); err != nil {
		return nil, err
	}
	return &CreateGuideTaskResult{
		Created:      true,
		Task:         task,
		Guide:        guide,
		PolicyResult: policy,
	}, nil
}

func (s *Service) CreateManualRequiredTask(ctx context.Context, req CreateGuideTaskRequest, reason string) (*ReplyTask, bool, error) {
	exists, err := s.repo.HasTaskForComment(ctx, req.CommentID)
	if err != nil {
		return nil, false, err
	}
	if exists {
		return nil, false, nil
	}
	task := &ReplyTask{
		CommentID:    req.CommentID,
		AccountID:    req.AccountID,
		Provider:     req.Provider,
		ReplyType:    ReplyTypePublicComment,
		ReplyText:    "高风险评论，请人工处理",
		GeneratedBy:  GeneratedByPolicy,
		Status:       TaskStatusManualRequired,
		RiskLevel:    RiskLevelHigh,
		ErrorMessage: reason,
	}
	if err := s.repo.CreateTask(ctx, task); err != nil {
		return nil, false, err
	}
	return task, true, nil
}
