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

// TestCreateLoanNotesIsolatedFromCaller 验证传入备注与已保存、返回的借用记录相互独立，
// 后续本地修改不应串扰到存储和报表展示
func TestCreateLoanNotesIsolatedFromCaller(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewLoanService(repo)
	now := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	svc.clock = func() time.Time { return now }

	notes := []string{"周末维修", "归还前清洁"}
	loan, err := svc.CreateLoan(context.Background(), domain.LoanRequest{
		MemberID: "member-001", ToolID: "tool-drill", Days: 3, Notes: notes,
	})
	if err != nil {
		t.Fatalf("CreateLoan() error = %v", err)
	}

	// 调用方在本地整理同一份备注内容
	notes[0] = "已修改"
	notes[1] = "已修改"

	// CreateLoan 返回的记录应保持提交时原状
	if loan.Notes[0] != "周末维修" || loan.Notes[1] != "归还前清洁" {
		t.Fatalf("returned loan notes were mutated: %v", loan.Notes)
	}

	// 存储中的记录同样不应受影响
	stored, found, err := repo.GetLoan(context.Background(), loan.ID)
	if err != nil || !found {
		t.Fatalf("GetLoan() found=%v error=%v", found, err)
	}
	if stored.Notes[0] != "周末维修" || stored.Notes[1] != "归还前清洁" {
		t.Fatalf("stored loan notes were mutated: %v", stored.Notes)
	}

	// 通过查询返回的记录 mutation 也不应串扰存储
	stored.Notes[0] = "查询后修改"
	again, _, _ := repo.GetLoan(context.Background(), loan.ID)
	if again.Notes[0] != "周末维修" {
		t.Fatalf("storage mutated by read copy: %v", again.Notes)
	}

	// 归还后报表展示备注仍为原状
	if _, err := svc.ReturnLoan(context.Background(), loan.ID); err != nil {
		t.Fatalf("ReturnLoan() error = %v", err)
	}
	activity, err := svc.DailyActivity(context.Background(), now)
	if err != nil {
		t.Fatalf("DailyActivity() error = %v", err)
	}
	for _, l := range activity.Loans {
		if l.ID == loan.ID {
			if l.Notes[0] != "周末维修" || l.Notes[1] != "归还前清洁" {
				t.Fatalf("report notes changed after return: %v", l.Notes)
			}
		}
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
