package ledger

import (
	"context"
	"errors"
	"fmt"

	"github.com/okonenomfon/apex-ledger/internal/db"
)

// Business logic for ledger.
type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{store: store}
}

// transfer request structure
type TransferRequest struct {
	FromID int64
	ToID   int64
	Amount int64
}

func (s *Service) Transfer(ctx context.Context, req TransferRequest) error {
	// No self-transfers
	if req.FromID == req.ToID {
		return errors.New("cannot transfer money to the same account")
	}

	// Amount sanity check
	if req.Amount <= 0 {
		return errors.New("amount must always be positive")
	}

	// Data Layer
	err := s.store.TransferTx(ctx, db.TransferParams{
		FromAccountID: req.FromID,
		ToAccountID:   req.ToID,
		Amount:        req.Amount,
	})

	if err != nil {
		return fmt.Errorf("transfer execution failed: %w", err)
	}

	return nil
}