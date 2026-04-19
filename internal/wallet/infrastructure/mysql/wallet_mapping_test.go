package mysql

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/yemaung/go-clean-api/internal/wallet/domain"
	"github.com/yemaung/go-clean-api/internal/wallet/infrastructure/mysql/models"
)

func TestWalletRoundTrip_modelToWallet_walletToModel(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	money, err := domain.NewMoney(12345, "USD")
	if err != nil {
		t.Fatal(err)
	}
	w := &domain.Wallet{
		ID:        "w1",
		UserID:    "u1",
		Balance:   money,
		CreatedAt: now,
		UpdatedAt: now,
	}
	row := walletToModel(w)
	if row.Balance.Cmp(decimal.NewFromInt(12345)) != 0 {
		t.Fatalf("balance: %v", row.Balance)
	}
	back := modelToWallet(row)
	if back.Balance.Amount != 12345 || back.Balance.Currency != "USD" {
		t.Fatalf("round trip balance: %+v", back.Balance)
	}
}

func TestModelToWallet_decimalMatchesIntCents(t *testing.T) {
	now := time.Now()
	m := models.Wallet{
		ID:        "w1",
		UserID:    "u1",
		Balance:   decimal.RequireFromString("500.00000000"),
		Currency:  "USD",
		CreatedAt: now,
		UpdatedAt: now,
	}
	w := modelToWallet(m)
	if w.Balance.Amount != 500 {
		t.Fatalf("expected 500 cents, got %d", w.Balance.Amount)
	}
}
