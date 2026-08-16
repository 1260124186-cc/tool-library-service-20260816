package service

import (
	"context"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/store"
)

type ToolService struct {
	repo store.Repository
}

func NewToolService(repo store.Repository) *ToolService {
	return &ToolService{repo: repo}
}

func (s *ToolService) ToolAvailability(ctx context.Context, id string) (domain.Tool, error) {
	tool, found, err := s.repo.GetTool(ctx, id)
	if err != nil {
		return domain.Tool{}, err
	}
	if !found || tool == nil {
		return domain.Tool{}, domain.ErrToolNotFound
	}
	return *tool, nil
}
