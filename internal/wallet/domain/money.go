package domain

import (
	"fmt"
)

// Money is a value object that pairs an amount (in the smallest currency unit,
// e.g. cents for USD) with its ISO 4217 currency code.
//
// Using integer cents avoids floating-point rounding errors and makes equality
// checks trivial. Two Money values are equal iff both fields are equal.
type Money struct {
	Amount   int64  // in smallest unit (cents, pence, etc.)
	Currency string // ISO 4217, e.g. "USD"
}

// NewMoney constructs a Money value. Amount must be non-negative.
func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, fmt.Errorf("%w: got %d", ErrInvalidMoneyAmount, amount)
	}
	if currency == "" {
		return Money{}, ErrEmptyCurrency
	}
	return Money{Amount: amount, Currency: currency}, nil
}

// Add returns a new Money equal to m + other.
// Returns ErrCurrencyMismatch if the currencies differ.
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("%w: %s + %s", ErrCurrencyMismatch, m.Currency, other.Currency)
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

// Sub returns a new Money equal to m - other.
// Returns ErrCurrencyMismatch if currencies differ, or an error if the result
// would be negative (insufficient funds).
func (m Money) Sub(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("%w: %s - %s", ErrCurrencyMismatch, m.Currency, other.Currency)
	}
	if m.Amount < other.Amount {
		return Money{}, fmt.Errorf("%w: have %d, need %d", ErrInsufficientFunds, m.Amount, other.Amount)
	}
	return Money{Amount: m.Amount - other.Amount, Currency: m.Currency}, nil
}

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool { return m.Amount == 0 }

// Equal reports whether m and other represent exactly the same value.
func (m Money) Equal(other Money) bool {
	return m.Amount == other.Amount && m.Currency == other.Currency
}

func (m Money) String() string {
	return fmt.Sprintf("%d %s", m.Amount, m.Currency)
}
