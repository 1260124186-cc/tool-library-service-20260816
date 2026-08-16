package store

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
)

var ErrAuditBusy = errors.New("daily audit is already open")

type MemoryRepository struct {
	mu            sync.RWMutex
	members       map[string]*domain.Member
	tools         map[string]*domain.Tool
	loans         map[string]domain.Loan
	auditOpen     bool
	auditCloseErr error
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		members: map[string]*domain.Member{
			"member-001": {ID: "member-001", Name: "Lin Mei"},
			"member-002": {ID: "member-002", Name: "Chen Yu"},
		},
		tools: map[string]*domain.Tool{
			"tool-drill":  {ID: "tool-drill", Name: "Cordless Drill", Available: true},
			"tool-sewing": {ID: "tool-sewing", Name: "Sewing Machine", Available: true},
			"tool-ladder": {ID: "tool-ladder", Name: "Folding Ladder", Available: true},
		},
		loans: make(map[string]domain.Loan),
	}
}

func (r *MemoryRepository) GetMember(ctx context.Context, id string) (*domain.Member, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	member, ok := r.members[id]
	if !ok {
		return nil, false, nil
	}
	copy := *member
	return &copy, true, nil
}

func (r *MemoryRepository) GetTool(ctx context.Context, id string) (*domain.Tool, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[id]
	if !ok {
		return nil, false, nil
	}
	copy := *tool
	return &copy, true, nil
}

func (r *MemoryRepository) SetToolAvailability(ctx context.Context, id string, available bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	tool, ok := r.tools[id]
	if !ok {
		return domain.ErrToolNotFound
	}
	tool.Available = available
	return nil
}

func (r *MemoryRepository) SaveLoan(ctx context.Context, loan domain.Loan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	r.loans[loan.ID] = cloneLoan(loan)
	return nil
}

func (r *MemoryRepository) SaveLoanAndMarkToolBorrowed(ctx context.Context, loan domain.Loan) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	tool, ok := r.tools[loan.ToolID]
	if !ok {
		return domain.ErrToolNotFound
	}
	if !tool.Available {
		return domain.ErrToolUnavailable
	}

	r.loans[loan.ID] = cloneLoan(loan)
	if err := ctx.Err(); err != nil {
		delete(r.loans, loan.ID)
		return err
	}

	tool.Available = false
	if err := ctx.Err(); err != nil {
		tool.Available = true
		delete(r.loans, loan.ID)
		return err
	}
	return nil
}

func (r *MemoryRepository) GetLoan(ctx context.Context, id string) (*domain.Loan, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	loan, ok := r.loans[id]
	if !ok {
		return nil, false, nil
	}
	copy := cloneLoan(loan)
	return &copy, true, nil
}

func (r *MemoryRepository) UpdateLoan(ctx context.Context, loan domain.Loan) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.loans[loan.ID]; !ok {
		return domain.ErrLoanNotFound
	}
	r.loans[loan.ID] = cloneLoan(loan)
	return nil
}

func (r *MemoryRepository) ListMemberLoans(ctx context.Context, memberID string) ([]domain.Loan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []domain.Loan
	for _, loan := range r.loans {
		if loan.MemberID == memberID {
			result = append(result, cloneLoan(loan))
		}
	}
	return result, nil
}

func (r *MemoryRepository) OpenDailyAudit(ctx context.Context, day time.Time) (AuditCursor, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.auditOpen {
		return nil, ErrAuditBusy
	}
	r.auditOpen = true
	var loans []domain.Loan
	for _, loan := range r.loans {
		if sameDay(loan.BorrowedAt, day) || (loan.ReturnedAt != nil && sameDay(*loan.ReturnedAt, day)) {
			loans = append(loans, cloneLoan(loan))
		}
	}
	return &memoryAuditCursor{repo: r, loans: loans}, nil
}

func (r *MemoryRepository) SetAuditCloseError(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.auditCloseErr = err
}

type memoryAuditCursor struct {
	repo   *MemoryRepository
	loans  []domain.Loan
	index  int
	closed bool
}

func (c *memoryAuditCursor) Next() (domain.Loan, bool, error) {
	if c.closed {
		return domain.Loan{}, false, errors.New("audit is closed")
	}
	if c.index >= len(c.loans) {
		return domain.Loan{}, false, nil
	}
	loan := cloneLoan(c.loans[c.index])
	c.index++
	return loan, true, nil
}

func (c *memoryAuditCursor) Close() error {
	if c.closed {
		return nil
	}
	c.closed = true
	c.repo.mu.Lock()
	defer c.repo.mu.Unlock()
	c.repo.auditOpen = false
	if c.repo.auditCloseErr != nil {
		err := c.repo.auditCloseErr
		c.repo.auditCloseErr = nil
		return err
	}
	return nil
}

func cloneLoan(loan domain.Loan) domain.Loan {
	copy := loan
	copy.Notes = append([]string(nil), loan.Notes...)
	if loan.ReturnedAt != nil {
		returned := *loan.ReturnedAt
		copy.ReturnedAt = &returned
	}
	return copy
}

func sameDay(left, right time.Time) bool {
	y1, m1, d1 := left.Date()
	y2, m2, d2 := right.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
