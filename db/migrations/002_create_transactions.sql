-- +goose Up
CREATE TABLE IF NOT EXISTS transactions (
    id         VARCHAR(36)     NOT NULL,
    wallet_id  VARCHAR(36)     NOT NULL,
    type       VARCHAR(10)     NOT NULL,
    amount     DECIMAL(18, 8)  NOT NULL,
    currency   CHAR(3)         NOT NULL,
    status     VARCHAR(10)     NOT NULL,
    created_at DATETIME        NOT NULL,
    PRIMARY KEY (id),
    INDEX idx_transactions_wallet_id (wallet_id),
    CONSTRAINT fk_transactions_wallet FOREIGN KEY (wallet_id) REFERENCES wallets (id)
);

-- +goose Down
DROP TABLE IF EXISTS transactions;
