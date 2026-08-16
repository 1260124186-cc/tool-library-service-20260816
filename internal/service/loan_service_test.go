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

func TestDailyActivityPropagatesAuditCloseError(t *testing.T) {
	repo := store.NewMemoryRepository()
	closeErr := errors.New("audit close failed")
	repo.SetAuditCloseError(closeErr)
	svc := NewLoanService(repo)
	day := time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC)

	_, err := svc.DailyActivity(context.Background(), day)
	if !errors.Is(err, closeErr) {
		t.Fatalf("DailyActivity() error = %v, want close error", err)
	}

	cursor, err := repo.OpenDailyAudit(context.Background(), day)
	if err != nil {
		t.Fatalf("OpenDailyAudit() after close error = %v", err)
	}
	if err := cursor.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestDailyActivityClosesEmptyAudit(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewLoanService(repo)
	day := time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC)
	if _, err := svc.DailyActivity(context.Background(), day); err != nil {
		t.Fatalf("DailyActivity() error = %v", err)
	}
	cursor, err := repo.OpenDailyAudit(context.Background(), day)
	if err != nil {
		t.Fatalf("OpenDailyAudit() after empty activity error = %v", err)
	}
	if err := cursor.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestDailyActivityKeepsActivityStatistics(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewLoanService(repo)
	day := time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC)
	returnedAt := day.Add(15 * time.Hour)

	for _, loan := range []domain.Loan{
		{ID: "borrowed-on-day", BorrowedAt: day.Add(9 * time.Hour)},
		{ID: "returned-on-day", BorrowedAt: day.AddDate(0, 0, -1), ReturnedAt: &returnedAt},
		{ID: "outside-day", BorrowedAt: day.AddDate(0, 0, -2)},
	} {
		if err := repo.SaveLoan(context.Background(), loan); err != nil {
			t.Fatalf("SaveLoan() error = %v", err)
		}
	}

	report, err := svc.DailyActivity(context.Background(), day)
	if err != nil {
		t.Fatalf("DailyActivity() error = %v", err)
	}
	if report.LoanCount != 1 || report.ReturnCount != 1 || len(report.Loans) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.Loans[0].ID != "borrowed-on-day" {
		t.Fatalf("reported loan = %q, want borrowed-on-day", report.Loans[0].ID)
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
