CREATE TABLE owner_keys (
	fingerprint TEXT PRIMARY KEY,
	key TEXT NOT NULL,
	comment TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
