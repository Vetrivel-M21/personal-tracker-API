package api

import (
	"context"
)

// withTx runs fn inside a database transaction: begins, runs fn, then
// commits on success or rolls back on error/panic. Shared by handlers
// that need multi-statement atomicity (progress upsert + XP,
// streak-shield consumption, workout split/session writes).
func withTx(ctx context.Context, pool *DB, fn func(tx *Tx) error) error {
	tx, err := pool.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op if already committed

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
