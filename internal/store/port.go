package store

import (
	"context"
	"database/sql"
	"errors"
)

// Port returns the port a VM's Private URL proxies to, or ErrNotFound.
func (s *Store) Port(ctx context.Context, name string) (int, error) {
	var p int
	err := s.db.QueryRowContext(ctx, `SELECT port FROM vms WHERE name = ?`, name).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return p, err
}

// SetPort changes the port a VM's Private URL proxies to, or returns ErrNotFound.
func (s *Store) SetPort(ctx context.Context, name string, port int) error {
	res, err := s.db.ExecContext(ctx, `UPDATE vms SET port = ? WHERE name = ?`, port, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
