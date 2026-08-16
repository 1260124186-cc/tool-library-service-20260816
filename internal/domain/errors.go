package domain

import "errors"

var (
	ErrInvalidLoan      = errors.New("invalid loan request")
	ErrMemberNotFound   = errors.New("member not found")
	ErrToolNotFound     = errors.New("tool not found")
	ErrToolUnavailable  = errors.New("tool is unavailable")
	ErrLoanNotFound     = errors.New("loan not found")
	ErrLoanAlreadyEnded = errors.New("loan is already returned")
)
