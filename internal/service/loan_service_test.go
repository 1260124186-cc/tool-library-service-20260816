package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/store"
)

func TestCreateAndReturnLoanUpdatesToolState(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewLoanService(repo)
	now := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	svc.clock = func() time.Time { return now }

	loan, err := svc.CreateLoan(context.Background(), domain.LoanRequest{
		MemberID: "member-001", ToolID: "tool-drill", Days: 3,
	})
	if err != nil {
		t.Fatalf("CreateLoan() error = %v", err)
	}
	tool, _, err := repo.GetTool(context.Background(), "tool-drill")
	if err != nil || tool.Available {
		t.Fatalf("tool after loan = %+v, error=%v", tool, err)
	}
	if _, err := svc.ReturnLoan(context.Background(), loan.ID); err != nil {
		t.Fatalf("ReturnLoan() error = %v", err)
	}
	tool, _, err = repo.GetTool(context.Background(), "tool-drill")
	if err != nil || !tool.Available {
		t.Fatalf("tool after return = %+v, error=%v", tool, err)
	}
}

func TestCreateLoanRejectsUnknownTool(t *testing.T) {
	svc := NewLoanService(store.NewMemoryRepository())
	_, err := svc.CreateLoan(context.Background(), domain.LoanRequest{
		MemberID: "member-001", ToolID: "missing", Days: 2,
	})
	if !errors.Is(err, domain.ErrToolNotFound) {
		t.Fatalf("CreateLoan() error = %v, want tool not found", err)
	}
}

type cancelAfterToolRepository struct {
	store.Repository
	cancel context.CancelFunc
}

func (r *cancelAfterToolRepository) GetTool(ctx context.Context, id string) (*domain.Tool, bool, error) {
	tool, found, err := r.Repository.GetTool(ctx, id)
	r.cancel()
	return tool, found, err
}

func TestCreateLoanCancellationDoesNotPersistLoan(t *testing.T) {
	base := store.NewMemoryRepository()
	ctx, cancel := context.WithCancel(context.Background())
	repo := &cancelAfterToolRepository{Repository: base, cancel: cancel}
	svc := NewLoanService(repo)

	_, err := svc.CreateLoan(ctx, domain.LoanRequest{
		MemberID: "member-001", ToolID: "tool-drill", Days: 2,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CreateLoan() error = %v, want context canceled", err)
	}
	loans, listErr := base.ListMemberLoans(context.Background(), "member-001")
	if listErr != nil {
		t.Fatalf("ListMemberLoans() error = %v", listErr)
	}
	if len(loans) != 0 {
		t.Fatalf("canceled request stored loans: %+v", loans)
	}
	tool, found, toolErr := base.GetTool(context.Background(), "tool-drill")
	if toolErr != nil || !found || !tool.Available {
		t.Fatalf("tool after canceled request = %+v, found=%v, error=%v", tool, found, toolErr)
	}
}

func TestDailyActivityPropagatesAuditCloseError(t *testing.T) {
	repo := store.NewMemoryRepository()
	closeErr := errors.New("audit close failed")
	repo.SetAuditCloseError(closeErr)
	svc := NewLoanService(repo)
	_, err := svc.DailyActivity(context.Background(), time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, closeErr) {
		t.Fatalf("DailyActivity() error = %v, want close error", err)
	}
}

func TestMemberSummaryCountsActiveAndReturnedLoans(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewLoanService(repo)
	now := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	svc.clock = func() time.Time { return now }
	loan, err := svc.CreateLoan(context.Background(), domain.LoanRequest{
		MemberID: "member-001", ToolID: "tool-drill", Days: 2,
	})
	if err != nil {
		t.Fatalf("CreateLoan() error = %v", err)
	}
	if _, err := svc.ReturnLoan(context.Background(), loan.ID); err != nil {
		t.Fatalf("ReturnLoan() error = %v", err)
	}
	svc.clock = func() time.Time { return now.Add(time.Hour) }
	if _, err := svc.CreateLoan(context.Background(), domain.LoanRequest{
		MemberID: "member-001", ToolID: "tool-sewing", Days: 2,
	}); err != nil {
		t.Fatalf("second CreateLoan() error = %v", err)
	}
	summary, err := svc.MemberSummary(context.Background(), "member-001")
	if err != nil {
		t.Fatalf("MemberSummary() error = %v", err)
	}
	if summary.TotalLoans != 2 || len(summary.ActiveLoans) != 1 || summary.ReturnedLoan != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}
