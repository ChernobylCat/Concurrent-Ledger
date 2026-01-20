package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"chrono-cluster/backend/internal/db"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Define errors
var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidAmount       = errors.New("amount must be positive")
	ErrSameAccount         = errors.New("cannot transfer to same account")
)

type LedgerService struct {
	db *db.DB
}

func NewLedgerService(database *db.DB) *LedgerService {
	return &LedgerService{db: database}
}

// TransferFunds executes an atomic transfer between two accounts using double-entry bookkeeping.
// It uses strict serialization relying on the single-writer connection.
func (s *LedgerService) TransferFunds(ctx context.Context, fromID, toID, reference string, amount decimal.Decimal) error {
	// 1. Validations
	if amount.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}

	// Helper to convert decimal to integer micros (or cents)
	// Assuming 6dp precision for this system: 1.00 -> 1,000,000
	amountMicros := amount.Mul(decimal.NewFromInt(1000000)).IntPart()

	// 2. Begin Transaction
	// Note: The driver is configured with _txlock=immediate, so doing BeginTx might already do immediate.
	// But it's safer to be explicit or rely on the driver config we set in db.go.
	tx, err := s.db.Writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// 3. Check Balance (Optional, but good UX. Real source is Postings sum, but we use Account cache)
	// We read using QueryRow on the Tx to ensure we see the latest state in this transaction.
	var currentBalance int64
	err = tx.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", fromID).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("source account not found")
		}
		return fmt.Errorf("failed to query source balance: %w", err)
	}

	if currentBalance < amountMicros {
		return ErrInsufficientBalance
	}

	// 4. Create Transaction Record
	txnID := uuid.New().String()
	_, err = tx.ExecContext(ctx, "INSERT INTO transactions (id, reference) VALUES (?, ?)", txnID, reference)
	if err != nil {
		return fmt.Errorf("failed to insert transaction: %w", err)
	}

	// 5. Create Postings (Double Entry)
	// Debut Source (Negative), Credit Dest (Positive)
	// We insert both.

	// Debit Posting
	_, err = tx.ExecContext(ctx, `
		INSERT INTO postings (id, transaction_id, account_id, amount, direction)
		VALUES (?, ?, ?, ?, ?)
	`, uuid.New().String(), txnID, fromID, -amountMicros, "DEBIT")
	if err != nil {
		return fmt.Errorf("failed to insert debit posting: %w", err)
	}

	// Credit Posting
	_, err = tx.ExecContext(ctx, `
		INSERT INTO postings (id, transaction_id, account_id, amount, direction)
		VALUES (?, ?, ?, ?, ?)
	`, uuid.New().String(), txnID, toID, amountMicros, "CREDIT")
	if err != nil {
		return fmt.Errorf("failed to insert credit posting: %w", err)
	}

	// 6. Update Account Balances (Cache)
	// Provide Immediate Feedback.
	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - ? WHERE id = ?", amountMicros, fromID)
	if err != nil {
		return fmt.Errorf("failed to update source balance: %w", err)
	}

	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + ? WHERE id = ?", amountMicros, toID)
	if err != nil {
		return fmt.Errorf("failed to update dest balance: %w", err)
	}

	// 7. Verify Sum (Defensive)
	// In a real system you might implicitly trust 2 inserts, but let's be paranoid as requested.
	// This query runs inside the TX, seeing the new rows.
	var sum int64
	err = tx.QueryRowContext(ctx, "SELECT SUM(amount) FROM postings WHERE transaction_id = ?", txnID).Scan(&sum)
	if err != nil {
		return fmt.Errorf("failed to verify transaction integrity: %w", err)
	}
	if sum != 0 {
		return fmt.Errorf("CRITICAL: transaction %s is not balanced, sum: %d", txnID, sum)
	}

	// 8. Commit
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetBalance retrieves the current balance for an account.
func (s *LedgerService) GetBalance(ctx context.Context, accountID string) (decimal.Decimal, error) {
	// Use Reader DB
	var micros int64
	err := s.db.Reader.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", accountID).Scan(&micros)
	if err != nil {
		return decimal.Zero, err
	}
	return decimal.NewFromInt(micros).Div(decimal.NewFromInt(1000000)), nil
}

// GetHistory retrieves paginated transaction history
// returns list of transactions (simplified)
// This calls for optimization: seeing cursor based pagination on postings
func (s *LedgerService) GetHistory(ctx context.Context, accountID string, limit int, cursor string) ([]map[string]interface{}, error) {
	// Simple implementation
	// We want to join postings and transactions
	query := `
		SELECT p.id, t.reference, p.amount, p.created_at
		FROM postings p
		JOIN transactions t ON p.transaction_id = t.id
		WHERE p.account_id = ?
		ORDER BY p.created_at DESC
		LIMIT ?
	`
	rows, err := s.db.Reader.QueryContext(ctx, query, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []map[string]interface{}
	for rows.Next() {
		var id, ref string
		var amt int64
		var created string // string for now, sqlite timestamp
		if err := rows.Scan(&id, &ref, &amt, &created); err != nil {
			return nil, err
		}

		decAmt := decimal.NewFromInt(amt).Div(decimal.NewFromInt(1000000))

		history = append(history, map[string]interface{}{
			"id":         id,
			"reference":  ref,
			"amount":     decAmt.String(),
			"created_at": created,
		})
	}
	return history, nil
}
