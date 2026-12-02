package wallet

import (
	"context"
	"fmt"

	"github.com/Eddie4k-code/PaymentsSystem/internal/wallet/walletdb"
	"github.com/google/uuid"
)

// Posting is one line of a transaction; money in or out of one account.
type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Currency  string
}

// NewTransaction is a transaction we want to record
type NewTransaction struct {
	Description string
	Postings    []Posting
}

// Transaction is a posted journal entry, together with its entries
type Transaction struct {
	walletdb.Transaction
	Entries []Entry `json:"entries"`
}

// inTx runs fn inside a database transaction, handing it queries bound to that transaction.
// It commits when fn returns nil and rolls back otherwise such as an error
func (s *Store) inTx(ctx context.Context, fn func(tx *walletdb.Queries) error) error {
	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// rollback is a no op once the transaction is committed so deffering it
	// covers every early return and even a panic in one line
	defer tx.Rollback(ctx)

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	// Deffered constraints, like our balance check run here at commit
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// PostTransaction records a new transaction and all of its entries atomically
// Either every entry is stored or none are, pOstgres rejects the whole thing
// at commit if its debits and credits don't balance
func (s *Store) PostTransaction(ctx context.Context, nt NewTransaction) (Transaction, error) {

	var posted Transaction

	err := s.inTx(ctx, func(q *walletdb.Queries) error {
		journal, err := q.CreateTransaction(ctx, nt.Description)

		if err != nil {
			return fmt.Errorf("create transaction: %w", err)
		}

		posted.Transaction = journal

		for _, p := range nt.Postings {
			entry, err := q.CreateEntry(ctx, walletdb.CreateEntryParams{
				TransactionID: journal.ID,
				AccountID:     p.AccountID,
				Direction:     p.Direction,
				Amount:        p.Amount,
				Currency:      p.Currency,
			})

			if err != nil {
				return fmt.Errorf("create entry: %w", err)
			}

			posted.Entries = append(posted.Entries, entry)
		}

		return nil
	})

	if err != nil {
		return Transaction{}, fmt.Errorf("post transaction: %w", err)
	}

	return posted, nil

}
