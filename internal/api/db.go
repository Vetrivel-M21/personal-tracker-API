package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// DB wraps standard library *sql.DB and provides convenience methods
// compatible with MySQL and context-based query execution.
type DB struct {
	*sql.DB
}

// Tx wraps standard library *sql.Tx.
type Tx struct {
	*sql.Tx
}

// dbExecutor is an interface that matches both *DB and *Tx.
type dbExecutor interface {
	Exec(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) *sql.Row
}

// placeholderRegex matches Postgres-style positional parameters ($1, $2, etc.).
var placeholderRegex = regexp.MustCompile(`\$[0-9]+`)

// adaptQuery translates Postgres-style SQL to standard MySQL syntax:
// replaces $1, $2 placeholders with ?, strips Postgres type casts, and handles case-insensitivity.
func adaptQuery(query string) string {
	adapted := placeholderRegex.ReplaceAllString(query, "?")
	adapted = strings.ReplaceAll(adapted, "::timestamptz", "")
	adapted = strings.ReplaceAll(adapted, "::timestamp", "")
	adapted = strings.ReplaceAll(adapted, "::text", "")
	adapted = strings.ReplaceAll(adapted, "::uuid", "")
	adapted = strings.ReplaceAll(adapted, "::date", "")
	adapted = strings.ReplaceAll(adapted, "::interval", "")
	adapted = strings.ReplaceAll(adapted, " ILIKE ", " LIKE ")
	adapted = strings.ReplaceAll(adapted, " ilike ", " LIKE ")
	return adapted
}

// adaptQueryArgs translates positional parameters ($1, $2, etc.) to MySQL '?' syntax
// and reorders args to match the positional order in which they appear in query.
func adaptQueryArgs(query string, args []any) (string, []any) {
	if len(args) == 0 || !strings.Contains(query, "$") {
		return adaptQuery(query), args
	}

	matches := placeholderRegex.FindAllString(query, -1)
	if len(matches) == 0 {
		return adaptQuery(query), args
	}

	newArgs := make([]any, 0, len(matches))
	for _, m := range matches {
		var idx int
		fmt.Sscanf(m, "$%d", &idx)
		if idx > 0 && idx <= len(args) {
			newArgs = append(newArgs, args[idx-1])
		} else {
			return adaptQuery(query), args
		}
	}

	return adaptQuery(query), newArgs
}

// Exec executes a query with adapted MySQL placeholders.
func (db *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	adaptedQuery, adaptedArgs := adaptQueryArgs(query, args)
	return db.DB.ExecContext(ctx, adaptedQuery, adaptedArgs...)
}

// Query runs a query returning multiple rows with adapted MySQL placeholders.
func (db *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	adaptedQuery, adaptedArgs := adaptQueryArgs(query, args)
	return db.DB.QueryContext(ctx, adaptedQuery, adaptedArgs...)
}

// QueryRow runs a query returning a single row with adapted MySQL placeholders.
func (db *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	adaptedQuery, adaptedArgs := adaptQueryArgs(query, args)
	return db.DB.QueryRowContext(ctx, adaptedQuery, adaptedArgs...)
}

// BeginTx begins a transaction wrapped in Tx.
func (db *DB) BeginTx(ctx context.Context) (*Tx, error) {
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &Tx{Tx: tx}, nil
}

// Exec on Tx
func (tx *Tx) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	adaptedQuery, adaptedArgs := adaptQueryArgs(query, args)
	return tx.Tx.ExecContext(ctx, adaptedQuery, adaptedArgs...)
}

// Query on Tx
func (tx *Tx) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	adaptedQuery, adaptedArgs := adaptQueryArgs(query, args)
	return tx.Tx.QueryContext(ctx, adaptedQuery, adaptedArgs...)
}

// QueryRow on Tx
func (tx *Tx) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	adaptedQuery, adaptedArgs := adaptQueryArgs(query, args)
	return tx.Tx.QueryRowContext(ctx, adaptedQuery, adaptedArgs...)
}

// Rollback on Tx
func (tx *Tx) Rollback(ctx context.Context) error {
	return tx.Tx.Rollback()
}

// Commit on Tx
func (tx *Tx) Commit(ctx context.Context) error {
	return tx.Tx.Commit()
}

// rowsAffected returns the number of rows affected by res, or 0 if res is nil or error.
func rowsAffected(res sql.Result) int64 {
	if res == nil {
		return 0
	}
	n, _ := res.RowsAffected()
	return n
}

// parseMySQLDSN normalizes standard URLs (e.g. mysql://user:pass@host:port/db)
// or raw DSNs into a driver-compatible MySQL DSN with parseTime=true.
func parseMySQLDSN(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "mysql://") {
		u, err := url.Parse(raw)
		if err == nil {
			user := u.User.Username()
			pass, _ := u.User.Password()
			host := u.Host
			if !strings.Contains(host, ":") {
				host += ":3306"
			}
			dbName := strings.TrimPrefix(u.Path, "/")
			dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", user, pass, host, dbName)
			return ensureDSNParams(dsn)
		}
	}
	return ensureDSNParams(raw)
}

func ensureDSNParams(dsn string) string {
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	if !strings.Contains(dsn, "parseTime=") {
		dsn += sep + "parseTime=true"
		sep = "&"
	}
	if !strings.Contains(dsn, "charset=") {
		dsn += sep + "charset=utf8mb4"
		sep = "&"
	}
	if !strings.Contains(dsn, "multiStatements=") {
		dsn += sep + "multiStatements=true"
	}
	return dsn
}

// NewMySQLPool creates a connection pool to MySQL with production-ready connection bounds.
func NewMySQLPool(ctx context.Context, databaseURL string) (*DB, error) {
	dsn := parseMySQLDSN(databaseURL)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("create mysql pool: %w", err)
	}

	db.SetMaxOpenConns(30)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(10 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping mysql db: %w", err)
	}

	return &DB{DB: db}, nil
}
