package domain

import (
	"testing"
	"time"
)

func TestNewLoanCopiesNotesAndSetsDueDate(t *testing.T) {
	notes := []string{"weekend repair"}
	now := time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC)
	loan, err := NewLoan(LoanRequest{MemberID: "member-001", ToolID: "tool-drill", Days: 7, Notes: notes}, now)
	if err != nil {
		t.Fatalf("NewLoan() error = %v", err)
	}
	notes[0] = "changed"
	if loan.Notes[0] != "weekend repair" {
		t.Fatalf("loan notes were changed by caller mutation: %v", loan.Notes)
	}
	if !loan.DueAt.Equal(now.AddDate(0, 0, 7)) {
		t.Fatalf("DueAt = %v", loan.DueAt)
	}
}

func TestValidateLoanRequestRejectsInvalidDays(t *testing.T) {
	for _, days := range []int{0, maxLoanDays + 1} {
		if err := ValidateLoanRequest(LoanRequest{MemberID: "member-001", ToolID: "tool-drill", Days: days}); err == nil {
			t.Fatalf("ValidateLoanRequest() accepted %d days", days)
		}
	}
	if err := ValidateLoanRequest(LoanRequest{MemberID: "member-001", ToolID: "tool-drill", Days: maxLoanDays}); err != nil {
		t.Fatalf("ValidateLoanRequest() rejected maximum duration: %v", err)
	}
}
