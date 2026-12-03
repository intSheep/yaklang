package dbmigration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"
)

const checkTimeout = 30 * time.Second

var postgresIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

// ReadError identifies which operation failed without formatting driver
// details. Use errors.Is or errors.As for cancellation or driver identity.
type ReadError struct {
	Operation string
	cause     error
}

func (e *ReadError) Error() string { return "dbmigration: " + e.Operation }
func (e *ReadError) Unwrap() error { return e.cause }

// CheckPostgres reads an explicitly qualified ledger in one bounded read-only
// transaction. It pins the ledger relation for the duration of the check.
// The caller owns the database pool.
// The ledger uses version (bigint), checksum (lowercase hex SHA-256), and
// state (applied, applying, or failed). A missing table in an observed
// namespace is unmanaged. A failed read returns Unknown and an error.
func CheckPostgres(
	ctx context.Context,
	db *sql.DB,
	namespace, table string,
	expected []Migration,
) (CheckResult, error) {
	unknown := CheckResult{Status: Unknown, TargetVersion: int64(len(expected))}
	if ctx == nil || db == nil || !postgresIdentifier.MatchString(namespace) || !postgresIdentifier.MatchString(table) {
		return unknown, errors.New("dbmigration: invalid PostgreSQL check input")
	}
	if err := validateManifest(expected); err != nil {
		return unknown, err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: true})
	if err != nil {
		return unknown, &ReadError{Operation: "begin ledger check", cause: err}
	}
	defer tx.Rollback()

	result, err := checkPostgresLedger(ctx, tx, namespace, table, expected)
	if err != nil {
		return unknown, err
	}
	if err := tx.Commit(); err != nil {
		return unknown, &ReadError{Operation: "finish ledger check", cause: err}
	}
	return result, nil
}

// CheckPostgresTx checks the ledger on a caller-owned PostgreSQL transaction.
// The transaction must use read committed isolation so a relation recheck
// observes concurrent catalog commits after acquiring the read lock.
func CheckPostgresTx(ctx context.Context, tx *sql.Tx, namespace, table string, expected []Migration) (CheckResult, error) {
	unknown := CheckResult{Status: Unknown, TargetVersion: int64(len(expected))}
	if ctx == nil || tx == nil || !postgresIdentifier.MatchString(namespace) || !postgresIdentifier.MatchString(table) {
		return unknown, errors.New("dbmigration: invalid PostgreSQL check input")
	}
	if err := validateManifest(expected); err != nil {
		return unknown, err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	var isolation string
	if err := tx.QueryRowContext(ctx, "SHOW transaction_isolation").Scan(&isolation); err != nil {
		return unknown, &ReadError{Operation: "read transaction isolation", cause: err}
	}
	if isolation != "read committed" {
		return unknown, errors.New("dbmigration: transaction must use read committed isolation")
	}
	result, err := checkPostgresLedger(ctx, tx, namespace, table, expected)
	if err != nil {
		return unknown, err
	}
	return result, nil
}

func checkPostgresLedger(ctx context.Context, tx *sql.Tx, namespace, table string, expected []Migration) (CheckResult, error) {
	observed, err := lookupPostgresLedger(ctx, tx, namespace, table)
	if err != nil {
		return CheckResult{}, err
	}
	if !observed.oid.Valid {
		return CheckResult{Status: Unmanaged, TargetVersion: int64(len(expected))}, nil
	}
	if !observed.supported.Bool {
		return CheckResult{Status: Blocked, Reason: "unsupported_ledger_relation", TargetVersion: int64(len(expected))}, nil
	}

	// The identifier checks in CheckPostgres admit only unescaped ASCII
	// identifiers. Quoting here preserves exact case and ignores search_path.
	qualified := fmt.Sprintf(`"%s"."%s"`, namespace, table)
	if _, err := tx.ExecContext(ctx, "LOCK TABLE ONLY "+qualified+" IN ACCESS SHARE MODE"); err != nil {
		return CheckResult{}, &ReadError{Operation: "pin ledger relation", cause: err}
	}
	pinned, err := lookupPostgresLedger(ctx, tx, namespace, table)
	if err != nil {
		return CheckResult{}, err
	}
	if pinned.oid != observed.oid {
		return CheckResult{}, &ReadError{Operation: "ledger relation changed during check"}
	}
	if !pinned.supported.Bool {
		return CheckResult{Status: Blocked, Reason: "unsupported_ledger_relation", TargetVersion: int64(len(expected))}, nil
	}
	if !pinned.expectedColumns {
		return CheckResult{Status: Blocked, Reason: "unexpected_ledger_columns", TargetVersion: int64(len(expected))}, nil
	}

	query := fmt.Sprintf(`SELECT tableoid::text, COALESCE(version, 0), COALESCE(CASE WHEN pg_catalog.octet_length(checksum) = 64 THEN checksum END, ''),
	COALESCE(CASE WHEN state IN ('applied', 'applying', 'failed') THEN state END, '')
FROM ONLY %s ORDER BY version LIMIT $1`, qualified)
	rows, err := tx.QueryContext(ctx, query, len(expected)+1)
	if err != nil {
		return CheckResult{}, &ReadError{Operation: "read ledger history", cause: err}
	}
	defer rows.Close()
	history := make([]historyEntry, 0, len(expected))
	for rows.Next() {
		var entry historyEntry
		var tableOID string
		if err := rows.Scan(&tableOID, &entry.version, &entry.checksum, &entry.state); err != nil {
			return CheckResult{}, &ReadError{Operation: "read ledger row", cause: err}
		}
		// A concurrent namespace rename can change name resolution even while
		// the original table relation remains locked.
		if tableOID != pinned.oid.String {
			return CheckResult{}, &ReadError{Operation: "ledger relation changed during check"}
		}
		history = append(history, entry)
	}
	if err := rows.Err(); err != nil {
		return CheckResult{}, &ReadError{Operation: "finish reading ledger history", cause: err}
	}
	return checkHistory(expected, history), nil
}

type postgresLedger struct {
	oid             sql.NullString
	supported       sql.NullBool
	expectedColumns bool
}

func lookupPostgresLedger(ctx context.Context, tx *sql.Tx, namespace, table string) (postgresLedger, error) {
	const query = `SELECT c.oid::text,
	c.relkind = 'r' AND c.relpersistence = 'p' AND NOT c.relrowsecurity
		AND NOT EXISTS (SELECT FROM pg_catalog.pg_inherits i WHERE i.inhparent = c.oid OR i.inhrelid = c.oid),
	(SELECT count(*) = 3 FROM pg_catalog.pg_attribute a
	WHERE a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
		AND ((a.attname = 'version' AND a.atttypid = 'pg_catalog.int8'::pg_catalog.regtype)
		OR (a.attname IN ('checksum', 'state') AND a.atttypid = 'pg_catalog.text'::pg_catalog.regtype)))
FROM pg_catalog.pg_namespace n
LEFT JOIN pg_catalog.pg_class c ON c.relnamespace = n.oid AND c.relname = $2
WHERE n.nspname = $1`
	var ledger postgresLedger
	err := tx.QueryRowContext(ctx, query, namespace, table).Scan(&ledger.oid, &ledger.supported, &ledger.expectedColumns)
	if errors.Is(err, sql.ErrNoRows) {
		return postgresLedger{}, &ReadError{Operation: "namespace was not observed", cause: err}
	}
	if err != nil {
		return postgresLedger{}, &ReadError{Operation: "read ledger catalog entry", cause: err}
	}
	return ledger, nil
}
