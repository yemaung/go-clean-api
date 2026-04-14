-- +goose Up
CREATE TABLE IF NOT EXISTS outbox (
    id         VARCHAR(36)                      NOT NULL,
    event_name VARCHAR(100)                     NOT NULL,
    payload    JSON                             NOT NULL,
    status     ENUM('pending', 'published')     NOT NULL DEFAULT 'pending',
    created_at DATETIME                         NOT NULL,
    PRIMARY KEY (id),
    INDEX idx_outbox_status_created (status, created_at)
);

-- +goose Down
DROP TABLE IF EXISTS outbox;
