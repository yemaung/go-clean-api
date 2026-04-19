package mysql

import (
	"encoding/json"
	"fmt"

	"github.com/yemaung/go-clean-api/internal/wallet/domain"
	"github.com/yemaung/go-clean-api/pkg/ddd"
)

// MarshalDomainEvent JSON-encodes wallet domain events for the outbox payload.
func MarshalDomainEvent(e ddd.DomainEvent) ([]byte, error) {
	switch x := e.(type) {
	case domain.WalletCreated:
		return json.Marshal(x)
	case domain.MoneyDeposited:
		return json.Marshal(struct {
			WalletID string `json:"wallet_id"`
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		}{WalletID: x.WalletID, Amount: x.Amount.Amount, Currency: x.Amount.Currency})
	case domain.MoneyWithdrawn:
		return json.Marshal(struct {
			WalletID string `json:"wallet_id"`
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		}{WalletID: x.WalletID, Amount: x.Amount.Amount, Currency: x.Amount.Currency})
	default:
		return nil, fmt.Errorf("unknown domain event type %T", e)
	}
}
