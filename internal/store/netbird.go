package store

import (
	"context"
	"database/sql"
	"errors"
)

// NetBirdService returns the ID of the VM's NetBird proxy service, "" if it has none, or
// ErrNotFound.
func (s *Store) NetBirdService(ctx context.Context, name string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT netbird_service_id FROM vms WHERE name = ?`, name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// SetNetBirdService records the ID of the VM's NetBird proxy service, or returns ErrNotFound.
func (s *Store) SetNetBirdService(ctx context.Context, name, id string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE vms SET netbird_service_id = ? WHERE name = ?`, id, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
