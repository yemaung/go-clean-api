-- +goose Up
CREATE TABLE IF NOT EXISTS wallets (
    id         VARCHAR(36)     NOT NULL,
    user_id    VARCHAR(36)     NOT NULL,
    balance    DECIMAL(18, 8)  NOT NULL DEFAULT 0,
    currency   CHAR(3)         NOT NULL,
    created_at DATETIME        NOT NULL,
    updated_at DATETIME        NOT NULL,
    PRIMARY KEY (id),
    INDEX idx_wallets_user_id (user_id)
);

-- +goose Down
DROP TABLE IF EXISTS wallets;
