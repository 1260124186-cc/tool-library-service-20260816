package domain

import (
	"fmt"
	"strings"
	"time"
)

const maxLoanDays = 30

func ValidateLoanRequest(req LoanRequest) error {
	if strings.TrimSpace(req.MemberID) == "" || strings.TrimSpace(req.ToolID) == "" {
		return fmt.Errorf("%w: member and tool are required", ErrInvalidLoan)
	}
	if req.Days < 1 || req.Days > maxLoanDays {
		return fmt.Errorf("%w: days must be between 1 and %d", ErrInvalidLoan, maxLoanDays)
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
		Notes:      append([]string(nil), req.Notes...),
	}, nil
}
