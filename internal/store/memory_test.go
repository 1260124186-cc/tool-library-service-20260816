package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
)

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

func TestMemoryRepositoryReturnsAuditCloseErrorAfterReleasingAudit(t *testing.T) {
	repo := NewMemoryRepository()
	closeErr := errors.New("audit close failed")
	repo.SetAuditCloseError(closeErr)

	cursor, err := repo.OpenDailyAudit(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("OpenDailyAudit() error = %v", err)
	}
	if err := cursor.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("Close() error = %v, want close error", err)
	}
	if _, err := repo.OpenDailyAudit(context.Background(), time.Now()); err != nil {
		t.Fatalf("OpenDailyAudit() after close error = %v", err)
	}
}
