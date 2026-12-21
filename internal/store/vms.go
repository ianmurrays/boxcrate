package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// VM is a VM boxcrate created. Only VMs in the store are boxcrate's to list or remove.
type VM struct {
	Name               string
	CPU                int // vCPUs
	MemoryGiB, DiskGiB int
}

// AddVM records a new VM. It returns ErrExists if the name is taken.
func (s *Store) AddVM(ctx context.Context, v VM) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO vms (name, cpu, memory_gib, disk_gib) VALUES (?, ?, ?, ?)`, v.Name, v.CPU, v.MemoryGiB, v.DiskGiB)
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrExists
	}
	return err
}

// VM returns one VM, or ErrNotFound.
func (s *Store) VM(ctx context.Context, name string) (VM, error) {
	var v VM
	err := s.db.QueryRowContext(ctx, `SELECT name, cpu, memory_gib, disk_gib FROM vms WHERE name = ?`, name).Scan(&v.Name, &v.CPU, &v.MemoryGiB, &v.DiskGiB)
	if errors.Is(err, sql.ErrNoRows) {
		return VM{}, ErrNotFound
	}
	return v, err
}

// VMs returns every VM, by name.
func (s *Store) VMs(ctx context.Context) ([]VM, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, cpu, memory_gib, disk_gib FROM vms ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VM
	for rows.Next() {
		var v VM
		if err := rows.Scan(&v.Name, &v.CPU, &v.MemoryGiB, &v.DiskGiB); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ResizeVM records a VM's new size, or returns ErrNotFound.
func (s *Store) ResizeVM(ctx context.Context, v VM) error {
	res, err := s.db.ExecContext(ctx, `UPDATE vms SET cpu = ?, memory_gib = ?, disk_gib = ? WHERE name = ?`, v.CPU, v.MemoryGiB, v.DiskGiB, v.Name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteVM removes a VM, or returns ErrNotFound.
func (s *Store) DeleteVM(ctx context.Context, name string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM vms WHERE name = ?`, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
