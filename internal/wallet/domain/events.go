package domain

// WalletCreated is raised when a new Wallet is successfully created.
type WalletCreated struct {
	WalletID string
	UserID   string
	Currency string
}

func (WalletCreated) EventName() string { return "wallet.created" }

// MoneyDeposited is raised when funds are added to a Wallet's balance.
type MoneyDeposited struct {
	WalletID string
	Amount   Money
}

func (MoneyDeposited) EventName() string { return "wallet.money_deposited" }

// MoneyWithdrawn is raised when funds are removed from a Wallet's balance.
type MoneyWithdrawn struct {
	WalletID string
	Amount   Money
}

func (MoneyWithdrawn) EventName() string { return "wallet.money_withdrawn" }
