package wallet_test

import (
	"errors"
	"os"
	"testing"

	"github.com/Eddie4k-code/PaymentsSystem/internal/platform/postgres"
	"github.com/Eddie4k-code/PaymentsSystem/internal/wallet"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// newStore connects to the database in WALLET_TEST_DATABASE_URL. Without it the
// test is skipped.
func newStore(t *testing.T) *wallet.Store {
	t.Helper()

	dsn := os.Getenv("WALLET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WALLET_TEST_DATABASE_URL is not set")
	}

	pool, err := postgres.NewPool(t.Context(), dsn)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}

	t.Cleanup(pool.Close)

	return wallet.NewStore(pool)
}

// newAccount opens a fresh USD account, so every test works on its own data.
func newAccount(t *testing.T, s *wallet.Store, name string, side wallet.Direction) uuid.UUID {
	t.Helper()

	acc, err := s.CreateAccount(t.Context(), wallet.NewAccount{
		Name:          name,
		Currency:      "USD",
		NormalBalance: side,
	})
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	return acc.ID
}

// balance returns an account's current balance in cents.
func balance(t *testing.T, s *wallet.Store, id uuid.UUID) int64 {
	t.Helper()

	b, err := s.Balance(t.Context(), id)
	if err != nil {
		t.Fatalf("failed to get balance: %v", err)
	}

	return b.Balance
}

func TestPostTransaction(t *testing.T) {
	t.Parallel()

	s := newStore(t)
	bank := newAccount(t, s, "bank", wallet.Debit)
	alice := newAccount(t, s, "alice", wallet.Credit)

	_, err := s.PostTransaction(t.Context(), wallet.NewTransaction{
		Description: "alice deposits $50 USD",
		Postings: []wallet.Posting{
			{
				AccountID: alice,
				Direction: wallet.Credit,
				Amount:    5000,
				Currency:  "USD",
			},
			{
				AccountID: bank,
				Direction: wallet.Debit,
				Amount:    5000,
				Currency:  "USD",
			},
		},
	})
	if err != nil {
		t.Fatalf("failed to post transaction: %v", err)
	}

	if got := balance(t, s, bank); got != 5000 {
		t.Errorf("expected bank balance to be $50, got %d", got)
	}

	if got := balance(t, s, alice); got != 5000 {
		t.Errorf("expected alice balance to be $50, got %d", got)
	}

	entries, err := s.Entries(t.Context(), alice, 0, 10)
	if err != nil {
		t.Fatalf("failed to get entries: %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(entries))
	}
}

func TestPostTransactionRejectsUnablanced(t *testing.T) {
	t.Parallel()

	s := newStore(t)
	alice := newAccount(t, s, "alice", wallet.Credit)
	bob := newAccount(t, s, "bob", wallet.Credit)

	_, err := s.PostTransaction(t.Context(), wallet.NewTransaction{
		Description: "alice pays bob $20 USD",
		Postings: []wallet.Posting{
			{
				AccountID: alice,
				Direction: wallet.Debit,
				Amount:    2000,
				Currency:  "USD",
			},
			{
				AccountID: bob,
				Direction: wallet.Credit,
				Amount:    1500,
				Currency:  "USD",
			},
		},
	})

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("expected a 23514 error, got %v", err)
	}

	t.Logf("pg error: %+v", pgErr.Message)

	// The entries inserted before the failed commit were rolled back.
	if got := balance(t, s, alice); got != 0 {
		t.Errorf("expected alice balance to be $0, got %d", got)
	}

	if got := balance(t, s, bob); got != 0 {
		t.Errorf("expected bob balance to be $0, got %d", got)
	}
}

func TestAccountNotFound(t *testing.T) {
	t.Parallel()

	s := newStore(t)

	_, err := s.Account(t.Context(), uuid.New())
	if !errors.Is(err, wallet.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}
