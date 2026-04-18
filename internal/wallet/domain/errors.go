package domain

import "errors"

// --- Repository / infrastructure mapping

// ErrWalletNotFound is returned by WalletRepository.GetByID when no row exists.
var ErrWalletNotFound = errors.New("wallet not found")

// --- Money (value object)

// ErrCurrencyMismatch is returned when Money arithmetic mixes different ISO 4217 codes.
var ErrCurrencyMismatch = errors.New("currency mismatch")

// ErrInvalidMoneyAmount is returned when a Money amount is negative.
var ErrInvalidMoneyAmount = errors.New("invalid money amount")

// ErrEmptyCurrency is returned when the currency code is missing.
var ErrEmptyCurrency = errors.New("currency must not be empty")

// ErrInsufficientFunds is returned when a withdrawal would make the balance negative.
var ErrInsufficientFunds = errors.New("insufficient funds")

// --- Wallet (aggregate)

// ErrEmptyWalletID is returned when a wallet identifier is required but empty.
var ErrEmptyWalletID = errors.New("wallet id must not be empty")

// ErrEmptyUserID is returned when a user identifier is required but empty.
var ErrEmptyUserID = errors.New("user id must not be empty")

// ErrZeroDeposit is returned when Deposit is called with a zero amount.
var ErrZeroDeposit = errors.New("deposit amount must be greater than zero")

// ErrZeroWithdrawal is returned when Withdraw is called with a zero amount.
var ErrZeroWithdrawal = errors.New("withdrawal amount must be greater than zero")
