package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yemaungmaung/go-clean-api/internal/wallet/domain"
)

var now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestNewWallet_raisesWalletCreatedEvent(t *testing.T) {
	w, err := domain.NewWallet("w1", "u1", "USD", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(w.Events()) != 1 {
		t.Fatalf("expected 1 event, got %d", len(w.Events()))
	}
	evt, ok := w.Events()[0].(domain.WalletCreated)
	if !ok {
		t.Fatalf("expected WalletCreated event, got %T", w.Events()[0])
	}
	if evt.WalletID != "w1" || evt.UserID != "u1" || evt.Currency != "USD" {
		t.Errorf("unexpected event fields: %+v", evt)
	}
}

func TestNewWallet_zeroBalance(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	if !w.Balance.IsZero() {
		t.Errorf("expected zero balance, got %v", w.Balance)
	}
}

func TestNewWallet_emptyID_errors(t *testing.T) {
	_, err := domain.NewWallet("", "u1", "USD", now)
	if !errors.Is(err, domain.ErrEmptyWalletID) {
		t.Fatalf("expected ErrEmptyWalletID, got %v", err)
	}
}

func TestNewWallet_emptyUserID_errors(t *testing.T) {
	_, err := domain.NewWallet("w1", "", "USD", now)
	if !errors.Is(err, domain.ErrEmptyUserID) {
		t.Fatalf("expected ErrEmptyUserID, got %v", err)
	}
}

func TestWallet_Deposit_updatesBalanceAndRaisesEvent(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	w.ClearEvents() // clear WalletCreated so we only inspect MoneyDeposited

	amount, _ := domain.NewMoney(500, "USD")
	if err := w.Deposit(amount, now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if w.Balance.Amount != 500 {
		t.Errorf("expected balance 500, got %d", w.Balance.Amount)
	}
	if len(w.Events()) != 1 {
		t.Fatalf("expected 1 event, got %d", len(w.Events()))
	}
	evt, ok := w.Events()[0].(domain.MoneyDeposited)
	if !ok {
		t.Fatalf("expected MoneyDeposited, got %T", w.Events()[0])
	}
	if !evt.Amount.Equal(amount) {
		t.Errorf("expected event amount %v, got %v", amount, evt.Amount)
	}
}

func TestWallet_Deposit_zeroAmount_errors(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	zero, _ := domain.NewMoney(0, "USD")
	if err := w.Deposit(zero, now); !errors.Is(err, domain.ErrZeroDeposit) {
		t.Fatalf("expected ErrZeroDeposit, got %v", err)
	}
}

func TestWallet_Deposit_currencyMismatch_errors(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	eur, _ := domain.NewMoney(100, "EUR")
	if err := w.Deposit(eur, now); !errors.Is(err, domain.ErrCurrencyMismatch) {
		t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
	}
}

func TestWallet_Withdraw_updatesBalanceAndRaisesEvent(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	deposit, _ := domain.NewMoney(1000, "USD")
	_ = w.Deposit(deposit, now)
	w.ClearEvents()

	amount, _ := domain.NewMoney(300, "USD")
	if err := w.Withdraw(amount, now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if w.Balance.Amount != 700 {
		t.Errorf("expected balance 700, got %d", w.Balance.Amount)
	}
	if len(w.Events()) != 1 {
		t.Fatalf("expected 1 event, got %d", len(w.Events()))
	}
	_, ok := w.Events()[0].(domain.MoneyWithdrawn)
	if !ok {
		t.Fatalf("expected MoneyWithdrawn, got %T", w.Events()[0])
	}
}

func TestWallet_Withdraw_insufficientFunds_errors(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	deposit, _ := domain.NewMoney(100, "USD")
	_ = w.Deposit(deposit, now)
	w.ClearEvents()

	too_much, _ := domain.NewMoney(500, "USD")
	if err := w.Withdraw(too_much, now); !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	// balance must be unchanged on error
	if w.Balance.Amount != 100 {
		t.Errorf("expected balance unchanged at 100, got %d", w.Balance.Amount)
	}
	// no events must have been raised
	if len(w.Events()) != 0 {
		t.Errorf("expected no events on failed withdraw, got %d", len(w.Events()))
	}
}

func TestWallet_Withdraw_zeroAmount_errors(t *testing.T) {
	w, _ := domain.NewWallet("w1", "u1", "USD", now)
	zero, _ := domain.NewMoney(0, "USD")
	if err := w.Withdraw(zero, now); !errors.Is(err, domain.ErrZeroWithdrawal) {
		t.Fatalf("expected ErrZeroWithdrawal, got %v", err)
	}
}
