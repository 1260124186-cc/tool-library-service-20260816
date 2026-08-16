package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidateLoanRequest(req LoanRequest) error {
	if strings.TrimSpace(req.MemberID) == "" || strings.TrimSpace(req.ToolID) == "" {
		return fmt.Errorf("%w: member and tool are required", ErrInvalidLoan)
	}
	if req.Days < 1 || req.Days > 30 {
		return fmt.Errorf("%w: days must be between 1 and 30", ErrInvalidLoan)
	}
	return nil
}

func NewLoan(req LoanRequest, now time.Time) (Loan, error) {
	if err := ValidateLoanRequest(req); err != nil {
		return Loan{}, err
	}
	return Loan{
		ID:         fmt.Sprintf("loan-%d", now.UnixNano()),
		MemberID:   req.MemberID,
		ToolID:     req.ToolID,
		BorrowedAt: now,
		DueAt:      now.AddDate(0, 0, req.Days),
		Notes:      cloneNotes(req.Notes),
	}, nil
}

// cloneNotes 返回备注切片的独立副本，避免与调用方共享底层数组导致数据串扰
func cloneNotes(notes []string) []string {
	if len(notes) == 0 {
		return nil
	}
	cp := make([]string, len(notes))
	copy(cp, notes)
	return cp
}
