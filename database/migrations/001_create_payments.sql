-- MySQL 8+. Assumes the invoice table is managed by the consuming application.
-- Adjust the invoice_id type/FK target to match that application's schema.
CREATE TABLE payments (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    invoice_id BIGINT UNSIGNED NOT NULL,
    method VARCHAR(30) NOT NULL,
    amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'IDR',
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    paid_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_payments_invoice (invoice_id),
    KEY idx_payments_status (status)
) ENGINE=InnoDB;

CREATE TABLE payment_attempts (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    payment_id BIGINT UNSIGNED NOT NULL,
    attempt_number INT UNSIGNED NOT NULL,
    provider VARCHAR(30) NOT NULL,
    provider_reference VARCHAR(191) NULL,
    method VARCHAR(30) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'INITIATED',
    idempotency_key VARCHAR(191) NOT NULL,
    payment_url TEXT NULL,
    qr_code TEXT NULL,
    account_number VARCHAR(191) NULL,
    expires_at DATETIME(3) NULL,
    paid_at DATETIME(3) NULL,
    request_metadata JSON NULL,
    response_metadata JSON NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_attempt_number (payment_id, attempt_number),
    UNIQUE KEY uq_attempt_idempotency (idempotency_key),
    UNIQUE KEY uq_provider_reference (provider, provider_reference),
    KEY idx_attempt_payment (payment_id),
    KEY idx_attempt_status (status),
    CONSTRAINT fk_attempt_payment FOREIGN KEY (payment_id) REFERENCES payments(id)
) ENGINE=InnoDB;

CREATE TABLE payment_webhook_events (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    attempt_id BIGINT UNSIGNED NULL,
    provider VARCHAR(30) NOT NULL,
    event_id VARCHAR(191) NOT NULL,
    event_type VARCHAR(100) NULL,
    payload JSON NULL,
    processed_at DATETIME(3) NULL,
    processing_status VARCHAR(30) NOT NULL DEFAULT 'RECEIVED',
    error_message TEXT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_provider_event (provider, event_id),
    KEY idx_webhook_attempt (attempt_id),
    KEY idx_webhook_status (processing_status),
    CONSTRAINT fk_webhook_attempt FOREIGN KEY (attempt_id) REFERENCES payment_attempts(id)
) ENGINE=InnoDB;
