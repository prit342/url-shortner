-- =========================
-- URLS TABLE
-- Stores all shortened URLs
-- =========================
CREATE TABLE IF NOT EXISTS urls (
    id CHAR(36) NOT NULL COMMENT 'UUID for the user (primary key)',
    code VARCHAR(10) UNIQUE NOT NULL COMMENT 'Base62 short code for the URL (e.g., abc123)',
    long_url TEXT NOT NULL COMMENT 'Original full-length URL to be shortened',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT 'Timestamp when the shortened URL was created',
    expires_at TIMESTAMP NOT NULL COMMENT 'Optional expiration timestamp after which the URL is invalid',
    PRIMARY KEY (id)
) COMMENT='Stores shortened URLs';

-- Indexes for urls table
CREATE INDEX idx_urls_code ON urls(code);
CREATE INDEX idx_urls_id ON urls(id);

