package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Conn *pgxpool.Pool
}

func NewStore(conn *pgxpool.Pool) *Store {
	return &Store{Conn: conn}
}

// Hold the input for money movement
type TransferParams struct {
	FromAccountID int64
	ToAccountID   int64
	Amount        int64
}

// Perform money transfer with ACID guarantees
func (s *Store) TransferTx(ctx context.Context, arg TransferParams) error {
	// Start DB Transaction
	tx, err := s.Conn.Begin(ctx)
	if err != nil {
		return err
	}
	// rollback if anything fails
	defer tx.Rollback(ctx)

	// Create Transfer Record
	var transferID int64
	queryTransfer := `
		INSERT INTO transfers (from_account_id, to_account_id, amount) 
		VALUES ($1, $2, $3) 
		RETURNING id`
	
	err = tx.QueryRow(ctx, queryTransfer, arg.FromAccountID, arg.ToAccountID, arg.Amount).Scan(&transferID)
	if err != nil {
		return fmt.Errorf("failed to create transfer: %w", err)
	}

	// Create Entries
	queryEntry := `
		INSERT INTO entries (account_id, amount, transfer_id) 
		VALUES ($1, $2, $3)`
	
	// Debit Entry
	_, err = tx.Exec(ctx, queryEntry, arg.FromAccountID, -arg.Amount, transferID)
	if err != nil {
		return fmt.Errorf("failed to create debit entry: %w", err)
	}

	// Credit Entry
	_, err = tx.Exec(ctx, queryEntry, arg.ToAccountID, arg.Amount, transferID)
	if err != nil {
		return fmt.Errorf("failed to create credit entry: %w", err)
	}

	// Update Balances
	// Debit from Sender
	queryUpdateSender := `
		UPDATE accounts 
		SET balance = balance - $1 
		WHERE id = $2 AND balance >= $1
		RETURNING balance`
	
	var senderNewBalance int64
	err = tx.QueryRow(ctx, queryUpdateSender, arg.Amount, arg.FromAccountID).Scan(&senderNewBalance)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("insufficient funds or account not found")
		}
		return fmt.Errorf("failed to update sender balance: %w", err)
	}

	queryUpdateReceiver := `
		UPDATE accounts 
		SET balance = balance + $1 
		WHERE id = $2
		RETURNING balance`
	
	var receiverNewBalance int64
	err = tx.QueryRow(ctx, queryUpdateReceiver, arg.Amount, arg.ToAccountID).Scan(&receiverNewBalance)
	if err != nil {
		return fmt.Errorf("failed to update receiver balance: %w", err)
	}

	// Commit Transaction
	return tx.Commit(ctx)
}

//Create account
func (s *Store) CreateAccount(ctx context.Context, owner string, currency string, balance int64) (int64, error) {
	query := `
		INSERT INTO accounts (owner_id, currency, balance) 
		VALUES ($1, $2, $3) 
		RETURNING id`
	
	var id int64
	err := s.Conn.QueryRow(ctx, query, owner, currency, balance).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create account: %w", err)
	}
	return id, nil
}

// Retrieves account by ID
func (s *Store) GetAccount(ctx context.Context, id int64) (int64, error) {
	query := `SELECT balance FROM accounts WHERE id = $1`
	var balance int64
	err := s.Conn.QueryRow(ctx, query, id).Scan(&balance)
	return balance, err
}