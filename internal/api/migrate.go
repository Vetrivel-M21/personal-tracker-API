package api

import (
	"database/sql"
	"errors"
	"fmt"

	"aura/server/migrations"

	"github.com/golang-migrate/migrate/v4"
	mysqlmigrate "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	_ "github.com/go-sql-driver/mysql"
)

// RunMigrations applies all pending embedded migrations against databaseURL.
// Safe to call on every boot: golang-migrate is a no-op when already at the
// latest version.
func RunMigrations(databaseURL string) error {
	sourceDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("load migration source: %w", err)
	}

	dsn := parseMySQLDSN(databaseURL)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("open mysql for migrations: %w", err)
	}
	defer db.Close()

	dbDriver, err := mysqlmigrate.WithInstance(db, &mysqlmigrate.Config{})
	if err != nil {
		return fmt.Errorf("create migrate mysql driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "mysql", dbDriver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		var dirtyErr migrate.ErrDirty
		if errors.As(err, &dirtyErr) && dirtyErr.Version == 20 {
			// Recover from earlier MySQL 8 REGEXP failure in 0020_global_location.up.sql
			cleanupStmts := []string{
				`DROP INDEX users_country_region_city_key_idx ON users`,
				`DROP INDEX users_country_region_idx ON users`,
				`DROP INDEX users_country_code_idx ON users`,
				`ALTER TABLE users DROP CHECK chk_users_country_code`,
				`ALTER TABLE users DROP COLUMN location_visible`,
				`ALTER TABLE users DROP COLUMN city_key`,
				`ALTER TABLE users DROP COLUMN city`,
				`ALTER TABLE users DROP COLUMN region`,
				`ALTER TABLE users DROP COLUMN country_code`,
			}
			for _, stmt := range cleanupStmts {
				_, _ = db.Exec(stmt)
			}
			if forceErr := m.Force(19); forceErr != nil {
				return fmt.Errorf("force migration version 19: %w", forceErr)
			}
			if retryErr := m.Up(); retryErr != nil && !errors.Is(retryErr, migrate.ErrNoChange) {
				return fmt.Errorf("run mysql migrations after recovery: %w", retryErr)
			}
			return nil
		}
		return fmt.Errorf("run mysql migrations: %w", err)
	}

	return nil
}
