PRAGMA foreign_keys = ON;

ALTER TABLE users ADD COLUMN disabled_at TEXT;
CREATE INDEX IF NOT EXISTS idx_users_disabled_at ON users(disabled_at);
