package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
)

type cancelAfterContextChecks struct {
	context.Context
	cancelAfter int
	checks      int
}

func (c *cancelAfterContextChecks) Err() error {
	c.checks++
	if c.checks >= c.cancelAfter {
		return context.Canceled
	}
	return nil
}

func TestMemoryRepositoryCopiesLoanNotes(t *testing.T) {
	repo := NewMemoryRepository()
	loan := domain.Loan{ID: "loan-1", MemberID: "member-001", ToolID: "tool-drill", Notes: []string{"original"}}
	if err := repo.SaveLoan(context.Background(), loan); err != nil {
		t.Fatalf("SaveLoan() error = %v", err)
	}
	loan.Notes[0] = "caller changed"
	stored, found, err := repo.GetLoan(context.Background(), loan.ID)
	if err != nil || !found {
		t.Fatalf("GetLoan() found=%v error=%v", found, err)
	}
	if stored.Notes[0] != "original" {
		t.Fatalf("stored notes changed: %v", stored.Notes)
	}
}

func TestMemoryRepositoryDoesNotSaveLoanAfterCancellation(t *testing.T) {
	repo := NewMemoryRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	loan := domain.Loan{ID: "loan-canceled", MemberID: "member-001", ToolID: "tool-drill"}

	if err := repo.SaveLoan(ctx, loan); !errors.Is(err, context.Canceled) {
		t.Fatalf("SaveLoan() error = %v, want context canceled", err)
	}
	if _, found, err := repo.GetLoan(context.Background(), loan.ID); err != nil || found {
		t.Fatalf("GetLoan() found=%v error=%v, want no saved loan", found, err)
	}
}

func TestMemoryRepositoryRollsBackBorrowWhenCancelledDuringCommit(t *testing.T) {
	tests := []struct {
		name        string
		cancelAfter int
	}{
		{name: "after loan save", cancelAfter: 2},
		{name: "after tool update", cancelAfter: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMemoryRepository()
			ctx := &cancelAfterContextChecks{
				Context:     context.Background(),
				cancelAfter: tt.cancelAfter,
			}
			loan := domain.Loan{ID: "loan-canceled-during-commit", MemberID: "member-001", ToolID: "tool-drill"}

			if err := repo.SaveLoanAndMarkToolBorrowed(ctx, loan); !errors.Is(err, context.Canceled) {
				t.Fatalf("SaveLoanAndMarkToolBorrowed() error = %v, want context canceled", err)
			}
			if _, found, err := repo.GetLoan(context.Background(), loan.ID); err != nil || found {
				t.Fatalf("GetLoan() found=%v error=%v, want no saved loan", found, err)
			}
			tool, found, err := repo.GetTool(context.Background(), loan.ToolID)
			if err != nil || !found || !tool.Available {
				t.Fatalf("GetTool() tool=%+v found=%v error=%v, want available tool", tool, found, err)
			}
		})
	}
}

func TestMemoryRepositoryClosesDailyAudit(t *testing.T) {
	repo := NewMemoryRepository()
	cursor, err := repo.OpenDailyAudit(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("OpenDailyAudit() error = %v", err)
	}
	if err := cursor.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if _, err := repo.OpenDailyAudit(context.Background(), time.Now()); err != nil {
		t.Fatalf("second OpenDailyAudit() error = %v", err)
	}
}
