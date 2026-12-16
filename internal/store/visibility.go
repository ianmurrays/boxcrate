package store

import (
	"context"
	"database/sql"
	"errors"
)

// Public reports whether a VM is public, or returns ErrNotFound. VMs start private.
func (s *Store) Public(ctx context.Context, name string) (bool, error) {
	var p bool
	err := s.db.QueryRowContext(ctx, `SELECT public FROM vms WHERE name = ?`, name).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	return p, err
}

// SetPublic records a VM's visibility, or returns ErrNotFound.
func (s *Store) SetPublic(ctx context.Context, name string, public bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE vms SET public = ? WHERE name = ?`, public, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
