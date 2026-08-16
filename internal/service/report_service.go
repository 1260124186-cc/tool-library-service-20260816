package service

import (
	"context"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/store"
)

func (s *LoanService) MemberSummary(ctx context.Context, memberID string) (domain.MemberSummary, error) {
	member, found, err := s.repo.GetMember(ctx, memberID)
	if err != nil {
		return domain.MemberSummary{}, err
	}
	if !found || member == nil {
		return domain.MemberSummary{}, domain.ErrMemberNotFound
	}
	loans, err := s.repo.ListMemberLoans(ctx, memberID)
	if err != nil {
		return domain.MemberSummary{}, err
	}
	return domain.BuildMemberSummary(*member, loans), nil
}

func (s *LoanService) DailyActivity(ctx context.Context, day time.Time) (activity domain.DailyActivity, err error) {
	cursor, err := s.repo.OpenDailyAudit(ctx, day)
	if err != nil {
		return domain.DailyActivity{}, err
	}
	firstLoan, found, nextErr := cursor.Next()
	if nextErr != nil {
		return domain.DailyActivity{}, nextErr
	}
	if !found {
		return domain.ActivityOnDate(nil, day), nil
	}
	defer cursor.Close()

	loans := []domain.Loan{firstLoan}
	for {
		loan, ok, nextErr := cursor.Next()
		if nextErr != nil {
			return domain.DailyActivity{}, nextErr
		}
		if !ok {
			break
		}
		loans = append(loans, loan)
	}
	return domain.ActivityOnDate(loans, day), nil
}

var _ store.Repository = (*store.MemoryRepository)(nil)
