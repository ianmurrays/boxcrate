package store

import (
	"context"
	"errors"
	"strings"
)

// ErrLastKey is returned when removing the Owner's only key, which would lock them out.
var ErrLastKey = errors.New("last key")

// Key is one of the Owner's SSH public keys.
type Key struct {
	Fingerprint string // SHA256 fingerprint, the key's identity
	Key         string // authorized_keys form, without the comment
	Comment     string
}

// AddKey records a key. It returns ErrExists if the fingerprint is already there.
func (s *Store) AddKey(ctx context.Context, k Key) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO owner_keys (fingerprint, key, comment) VALUES (?, ?, ?)`, k.Fingerprint, k.Key, k.Comment)
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrExists
	}
	return err
}

// Keys returns every key, oldest first.
func (s *Store) Keys(ctx context.Context) ([]Key, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT fingerprint, key, comment FROM owner_keys ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Key
	for rows.Next() {
		var k Key
		if err := rows.Scan(&k.Fingerprint, &k.Key, &k.Comment); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// HasKey reports whether the fingerprint is one of the Owner's keys.
func (s *Store) HasKey(ctx context.Context, fingerprint string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM owner_keys WHERE fingerprint = ?`, fingerprint).Scan(&n)
	return n > 0, err
}

// DeleteKey removes a key. It returns ErrNotFound, or ErrLastKey if it is the only one.
func (s *Store) DeleteKey(ctx context.Context, fingerprint string) error {
	// One statement, so the count and the delete can't race.
	res, err := s.db.ExecContext(ctx, `DELETE FROM owner_keys WHERE fingerprint = ? AND (SELECT count(*) FROM owner_keys) > 1`, fingerprint)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	if ok, err := s.HasKey(ctx, fingerprint); err != nil {
		return err
	} else if ok {
		return ErrLastKey
	}
	return ErrNotFound
}
