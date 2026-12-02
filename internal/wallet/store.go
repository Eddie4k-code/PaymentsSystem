package wallet

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/Eddie4k-code/PaymentsSystem/internal/wallet/walletdb"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	Account         = walletdb.Account
	AccountsBalance = walletdb.AccountsBalance
	Entry           = walletdb.Entry
	NewAccount      = walletdb.CreateAccountParams
	Direction       = walletdb.EntryDirection
)

const (
	Debit  = walletdb.EntryDirectionDebit
	Credit = walletdb.EntryDirectionCredit
)

var ErrAccountNotFound = errors.New("account not found")

// Store is the wallets data access layer.
type Store struct {
	pool *pgxpool.Pool
	q    *walletdb.Queries
}

// NewStore creates a new sTORE.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		pool: pool,
		q:    walletdb.New(pool),
	}
}

// Create Account opens a new account. OwnerID is nil for system accounts (the platform)
func (s *Store) CreateAccount(ctx context.Context, arg NewAccount) (Account, error) {
	acc, err := s.q.CreateAccount(ctx, arg)

	if err != nil {
		return Account{}, fmt.Errorf("create account: %w", err)
	}

	return acc, nil
}

func (s *Store) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	acc, err := s.q.GetAccount(ctx, id)

	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}

	if err != nil {
		return Account{}, fmt.Errorf("get account %s: %w", id, err)
	}

	return acc, nil
}

// Balance Returns an accounts balance, derived from its entries.
// Account balances view. Amounts are minor uints of the accounts currency.

func (s *Store) Balance(ctx context.Context, id uuid.UUID) (AccountsBalance, error) {
	b, err := s.q.GetAccountBalance(ctx, id)

	if errors.Is(err, pgx.ErrNoRows) {
		return AccountsBalance{}, ErrAccountNotFound
	}

	if err != nil {
		return AccountsBalance{}, fmt.Errorf("get account balance %s: %w", id, err)
	}

	return b, nil
}

// Entries returns a page of an accounts entries, newest first. Pass 0 as
// before the the first page, then the id of the last entry you recieved.
func (s *Store) Entries(ctx context.Context, id uuid.UUID, before int64, pageSize int32) ([]Entry, error) {
	if before <= 0 {
		before = math.MaxInt64
	}

	entries, err := s.q.ListEntriesByAccount(ctx, walletdb.ListEntriesByAccountParams{
		AccountID: id,
		BeforeID:  before,
		PageSize:  pageSize,
	})

	if err != nil {
		return nil, fmt.Errorf("list entries by account %s: %w", id, err)
	}

	return entries, nil

}
