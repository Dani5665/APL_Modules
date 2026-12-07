-- When the user last signed in (UTC, empty until the first login).
ALTER TABLE users ADD COLUMN last_login_at TEXT NOT NULL DEFAULT '';
