package store

import (
	"context"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
)

type AuditCursor interface {
	Next() (domain.Loan, bool, error)
	Close() error
}

type Repository interface {
	GetMember(context.Context, string) (*domain.Member, bool, error)
	GetTool(context.Context, string) (*domain.Tool, bool, error)
	SetToolAvailability(context.Context, string, bool) error
	SaveLoan(context.Context, domain.Loan) error
	SaveLoanAndMarkToolBorrowed(context.Context, domain.Loan) error
	GetLoan(context.Context, string) (*domain.Loan, bool, error)
	UpdateLoan(context.Context, domain.Loan) error
	ListMemberLoans(context.Context, string) ([]domain.Loan, error)
	OpenDailyAudit(context.Context, time.Time) (AuditCursor, error)
}
