package domain_test

import (
	"errors"
	"testing"

	"github.com/yemaungmaung/go-clean-api/internal/wallet/domain"
)

func TestNewMoney_valid(t *testing.T) {
	m, err := domain.NewMoney(100, "USD")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Amount != 100 || m.Currency != "USD" {
		t.Errorf("unexpected value: %v", m)
	}
}

func TestNewMoney_negativeAmount_errors(t *testing.T) {
	_, err := domain.NewMoney(-1, "USD")
	if !errors.Is(err, domain.ErrInvalidMoneyAmount) {
		t.Fatalf("expected ErrInvalidMoneyAmount, got %v", err)
	}
}

func TestNewMoney_emptyCurrency_errors(t *testing.T) {
	_, err := domain.NewMoney(100, "")
	if !errors.Is(err, domain.ErrEmptyCurrency) {
		t.Fatalf("expected ErrEmptyCurrency, got %v", err)
	}
}

func TestMoney_Add(t *testing.T) {
	a, _ := domain.NewMoney(300, "USD")
	b, _ := domain.NewMoney(200, "USD")
	got, err := a.Add(b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Amount != 500 {
		t.Errorf("expected 500, got %d", got.Amount)
	}
}

func TestMoney_Add_currencyMismatch(t *testing.T) {
	a, _ := domain.NewMoney(100, "USD")
	b, _ := domain.NewMoney(100, "EUR")
	_, err := a.Add(b)
	if !errors.Is(err, domain.ErrCurrencyMismatch) {
		t.Errorf("expected ErrCurrencyMismatch, got %v", err)
	}
}

func TestMoney_Sub(t *testing.T) {
	a, _ := domain.NewMoney(500, "USD")
	b, _ := domain.NewMoney(200, "USD")
	got, err := a.Sub(b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Amount != 300 {
		t.Errorf("expected 300, got %d", got.Amount)
	}
}

func TestMoney_Sub_insufficientFunds(t *testing.T) {
	a, _ := domain.NewMoney(100, "USD")
	b, _ := domain.NewMoney(200, "USD")
	_, err := a.Sub(b)
	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}

func TestMoney_Sub_currencyMismatch(t *testing.T) {
	a, _ := domain.NewMoney(100, "USD")
	b, _ := domain.NewMoney(50, "EUR")
	_, err := a.Sub(b)
	if !errors.Is(err, domain.ErrCurrencyMismatch) {
		t.Errorf("expected ErrCurrencyMismatch, got %v", err)
	}
}

func TestMoney_Equal(t *testing.T) {
	a, _ := domain.NewMoney(100, "USD")
	b, _ := domain.NewMoney(100, "USD")
	c, _ := domain.NewMoney(200, "USD")
	d, _ := domain.NewMoney(100, "EUR")

	if !a.Equal(b) {
		t.Error("expected a == b")
	}
	if a.Equal(c) {
		t.Error("expected a != c (different amount)")
	}
	if a.Equal(d) {
		t.Error("expected a != d (different currency)")
	}
}

func TestMoney_IsZero(t *testing.T) {
	z, _ := domain.NewMoney(0, "USD")
	nz, _ := domain.NewMoney(1, "USD")
	if !z.IsZero() {
		t.Error("expected zero money to be zero")
	}
	if nz.IsZero() {
		t.Error("expected non-zero money to not be zero")
	}
}
