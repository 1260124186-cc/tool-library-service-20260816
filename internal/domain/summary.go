package domain

import "time"

type MemberSummary struct {
	Member       Member `json:"member"`
	ActiveLoans  []Loan `json:"active_loans"`
	TotalLoans   int    `json:"total_loans"`
	ReturnedLoan int    `json:"returned_loans"`
}

type DailyActivity struct {
	Date        string `json:"date"`
	LoanCount   int    `json:"loan_count"`
	ReturnCount int    `json:"return_count"`
	Loans       []Loan `json:"loans"`
}

func BuildMemberSummary(member Member, loans []Loan) MemberSummary {
	summary := MemberSummary{Member: member}
	for _, loan := range loans {
		summary.TotalLoans++
		if loan.Active() {
			summary.ActiveLoans = append(summary.ActiveLoans, loan)
		} else {
			summary.ReturnedLoan++
		}
	}
	return summary
}

func ActivityOnDate(loans []Loan, day time.Time) DailyActivity {
	result := DailyActivity{Date: day.Format("2006-01-02")}
	for _, loan := range loans {
		if sameDay(loan.BorrowedAt, day) {
			result.LoanCount++
			result.Loans = append(result.Loans, loan)
		}
		if loan.ReturnedAt != nil && sameDay(*loan.ReturnedAt, day) {
			result.ReturnCount++
		}
	}
	return result
}

func sameDay(left, right time.Time) bool {
	y1, m1, d1 := left.Date()
	y2, m2, d2 := right.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
