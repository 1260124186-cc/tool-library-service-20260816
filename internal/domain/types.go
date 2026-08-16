package domain

import "time"

type Member struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Tool struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Available bool   `json:"available"`
}

type Loan struct {
	ID         string     `json:"id"`
	MemberID   string     `json:"member_id"`
	ToolID     string     `json:"tool_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueAt      time.Time  `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	Notes      []string   `json:"notes,omitempty"`
}

func (l Loan) Active() bool {
	return l.ReturnedAt == nil
}

type LoanRequest struct {
	MemberID string   `json:"member_id"`
	ToolID   string   `json:"tool_id"`
	Days     int      `json:"days"`
	Notes    []string `json:"notes"`
}

type ReturnRequest struct {
	LoanID string `json:"loan_id"`
}
