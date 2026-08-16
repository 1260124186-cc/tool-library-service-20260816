package service

import (
	"context"
	"fmt"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/store"
)

type LoanService struct {
	repo  store.Repository
	clock func() time.Time
}

func NewLoanService(repo store.Repository) *LoanService {
	return &LoanService{repo: repo, clock: time.Now}
}

func (s *LoanService) CreateLoan(ctx context.Context, req domain.LoanRequest) (domain.Loan, error) {
	if err := domain.ValidateLoanRequest(req); err != nil {
		return domain.Loan{}, err
	}
	member, found, err := s.repo.GetMember(ctx, req.MemberID)
	if err != nil {
		return domain.Loan{}, err
	}
	if !found || member == nil {
		return domain.Loan{}, domain.ErrMemberNotFound
	}
	tool, found, err := s.repo.GetTool(ctx, req.ToolID)
	if err != nil {
		return domain.Loan{}, err
	}
	if !found || tool == nil {
		return domain.Loan{}, domain.ErrToolNotFound
	}
	if !tool.Available {
		return domain.Loan{}, domain.ErrToolUnavailable
	}
	loan, err := domain.NewLoan(req, s.clock())
	if err != nil {
		return domain.Loan{}, err
	}
	if err := s.repo.SaveLoan(context.Background(), loan); err != nil {
		return domain.Loan{}, err
	}
	if err := s.repo.SetToolAvailability(ctx, tool.ID, false); err != nil {
		return domain.Loan{}, fmt.Errorf("mark tool borrowed: %w", err)
	}
	return loan, nil
}

func (s *LoanService) ReturnLoan(ctx context.Context, loanID string) (domain.Loan, error) {
	loan, found, err := s.repo.GetLoan(ctx, loanID)
	if err != nil {
		return domain.Loan{}, err
	}
	if !found || loan == nil {
		return domain.Loan{}, domain.ErrLoanNotFound
	}
	if !loan.Active() {
		return domain.Loan{}, domain.ErrLoanAlreadyEnded
	}
	now := s.clock()
	loan.ReturnedAt = &now
	if err := s.repo.UpdateLoan(ctx, *loan); err != nil {
		return domain.Loan{}, err
	}
	if err := s.repo.SetToolAvailability(ctx, loan.ToolID, true); err != nil {
		return domain.Loan{}, fmt.Errorf("mark tool available: %w", err)
	}
	return *loan, nil
}
