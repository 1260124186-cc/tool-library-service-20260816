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

func TestCreateLoanReturnsNotesIndependentFromStoredLoan(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewLoanService(repo)
	now := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	svc.clock = func() time.Time { return now }

	request := domain.LoanRequest{
		MemberID: "member-001",
		ToolID:   "tool-drill",
		Days:     2,
		Notes:    []string{"replace a shelf"},
	}
	loan, err := svc.CreateLoan(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateLoan() error = %v", err)
	}

	request.Notes[0] = "caller changed request"
	loan.Notes[0] = "caller changed response"

	summary, err := svc.MemberSummary(context.Background(), request.MemberID)
	if err != nil {
		t.Fatalf("MemberSummary() error = %v", err)
	}
	if got := summary.ActiveLoans[0].Notes[0]; got != "replace a shelf" {
		t.Fatalf("stored notes changed through caller mutation: %q", got)
	}

	activity, err := svc.DailyActivity(context.Background(), now)
	if err != nil {
		t.Fatalf("DailyActivity() error = %v", err)
	}
	if got := activity.Loans[0].Notes[0]; got != "replace a shelf" {
		t.Fatalf("report notes changed through caller mutation: %q", got)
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
