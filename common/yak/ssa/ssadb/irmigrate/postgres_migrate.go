// Package irmigrate owns the versioned IR database migration.
package irmigrate

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/yaklang/gorm/dbcatalog"
	"github.com/yaklang/yaklang/common/schema/dbmigration"
)

//go:embed migrations/postgres_v1.sql
var postgresV1SQL []byte

//go:embed migrations/postgres_v1.shape.sha256
var postgresV1Shape string

const postgresMigrationTimeout = 2 * time.Minute
const postgresCheckTimeout = 30 * time.Second

var postgresNamespace = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

type PostgresMigrationMode string

const (
	BootstrapPostgres PostgresMigrationMode = "bootstrap"
	AdoptPostgres     PostgresMigrationMode = "adopt"
)

type PostgresManagedCheck struct {
	History        dbmigration.CheckResult `json:"history"`
	SchemaSHA256   string                  `json:"schema_sha256"`
	ExpectedSHA256 string                  `json:"expected_schema_sha256"`
}

type PostgresMigrationReceipt struct {
	Outcome         string `json:"outcome"`
	Namespace       string `json:"namespace"`
	Version         int64  `json:"version"`
	MigrationSHA256 string `json:"migration_sha256"`
	SchemaSHA256    string `json:"schema_sha256"`
}

// PostgresManifest returns the ordered steps owned by the IR schema package.
func PostgresManifest() []dbmigration.Migration {
	return []dbmigration.Migration{{Version: 1, Checksum: sha256.Sum256(postgresV1SQL)}}
}

// CheckManagedPostgres checks the ledger and physical schema under the same
// transaction-level guard used by the migrator. The guard lasts for this check.
func CheckManagedPostgres(ctx context.Context, db *sql.DB, namespace string) (PostgresManagedCheck, error) {
	if err := validatePostgresTarget(ctx, db, namespace); err != nil {
		return PostgresManagedCheck{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, postgresCheckTimeout)
	defer cancel()
	tx, namespaceID, err := beginPostgresMaintenance(ctx, db, namespace, true)
	if err != nil {
		return PostgresManagedCheck{}, err
	}
	defer tx.Rollback()
	history, err := dbmigration.CheckPostgresTx(ctx, tx, namespace, migrationLedgerTable, PostgresManifest())
	if err != nil {
		return PostgresManagedCheck{}, err
	}
	shape, err := postgresV1ShapeDigest(ctx, tx, namespace)
	if err != nil {
		return PostgresManagedCheck{}, err
	}
	check := PostgresManagedCheck{
		History: history, SchemaSHA256: hex.EncodeToString(shape[:]), ExpectedSHA256: strings.TrimSpace(postgresV1Shape),
	}
	if check.History.Status == dbmigration.Current && check.SchemaSHA256 != check.ExpectedSHA256 {
		check.History.Status, check.History.Reason = dbmigration.Blocked, "physical_schema_mismatch"
	}
	if err := verifyPostgresNamespace(ctx, tx, namespace, namespaceID); err != nil {
		return PostgresManagedCheck{}, err
	}
	if err := tx.Commit(); err != nil {
		return PostgresManagedCheck{}, databaseFailure("postgres.check_commit", err)
	}
	return check, nil
}

// MigratePostgres applies the embedded IR baseline to an empty namespace, or
// records an explicit adoption of an exact matching shape. PostgreSQL commits
// the schema and its ledger together. Deployments drain legacy workers before
// using this maintenance entry point. The pool's driver must support executing
// a trusted batch of PostgreSQL statements in a single transaction, as lib/pq does.
func MigratePostgres(ctx context.Context, db *sql.DB, namespace string, mode PostgresMigrationMode) (PostgresMigrationReceipt, error) {
	if err := validatePostgresTarget(ctx, db, namespace); err != nil {
		return PostgresMigrationReceipt{}, err
	}
	if mode != BootstrapPostgres && mode != AdoptPostgres {
		return PostgresMigrationReceipt{}, failure(dbcatalog.InvalidInput, "postgres.migration_mode")
	}
	ctx, cancel := context.WithTimeout(ctx, postgresMigrationTimeout)
	defer cancel()
	tx, namespaceID, err := beginPostgresMaintenance(ctx, db, namespace, false)
	if err != nil {
		return PostgresMigrationReceipt{}, err
	}
	defer tx.Rollback()

	manifest := PostgresManifest()
	history, err := dbmigration.CheckPostgresTx(ctx, tx, namespace, migrationLedgerTable, manifest)
	if err != nil {
		return PostgresMigrationReceipt{}, err
	}
	outcome := "current"
	switch history.Status {
	case dbmigration.Current:
	case dbmigration.Unmanaged:
		if mode == BootstrapPostgres {
			if err := applyPostgresBaseline(ctx, tx, namespace); err != nil {
				return PostgresMigrationReceipt{}, err
			}
			outcome = "bootstrapped"
		} else {
			outcome = "adopted"
		}
	default:
		return PostgresMigrationReceipt{}, failure(dbcatalog.InvalidCatalog, "postgres."+history.Reason)
	}
	shape, err := postgresV1ShapeDigest(ctx, tx, namespace)
	if err != nil {
		return PostgresMigrationReceipt{}, err
	}
	shapeSHA := hex.EncodeToString(shape[:])
	if shapeSHA != strings.TrimSpace(postgresV1Shape) {
		return PostgresMigrationReceipt{}, failure(dbcatalog.InvalidCatalog, "postgres.physical_schema_mismatch")
	}
	step := manifest[0]
	if history.Status == dbmigration.Unmanaged {
		if err := recordPostgresBaseline(ctx, tx, namespace, step); err != nil {
			return PostgresMigrationReceipt{}, err
		}
	}
	if err := verifyPostgresNamespace(ctx, tx, namespace, namespaceID); err != nil {
		return PostgresMigrationReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return PostgresMigrationReceipt{}, databaseFailure("postgres.migrate_commit", err)
	}
	return PostgresMigrationReceipt{
		Outcome: outcome, Namespace: namespace, Version: step.Version,
		MigrationSHA256: hex.EncodeToString(step.Checksum[:]), SchemaSHA256: shapeSHA,
	}, nil
}

func validatePostgresTarget(ctx context.Context, db *sql.DB, namespace string) error {
	if ctx == nil || db == nil || !postgresNamespace.MatchString(namespace) ||
		strings.HasPrefix(namespace, "pg_") || namespace == "information_schema" {
		return failure(dbcatalog.InvalidInput, "postgres.namespace")
	}
	return nil
}

func beginPostgresMaintenance(ctx context.Context, db *sql.DB, namespace string, readOnly bool) (*sql.Tx, string, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: readOnly})
	if err != nil {
		return nil, "", databaseFailure("postgres.begin", err)
	}
	namespaceID, err := acquirePostgresMaintenanceLock(ctx, tx, namespace, readOnly)
	if err != nil {
		tx.Rollback()
		return nil, "", err
	}
	return tx, namespaceID, nil
}

func acquirePostgresMaintenanceLock(ctx context.Context, tx *sql.Tx, namespace string, readOnly bool) (string, error) {
	id, err := postgresNamespaceID(ctx, tx, namespace)
	if err != nil {
		return "", err
	}
	// PostgreSQL advisory locks are scoped to a database. Use the namespace
	// OID so the coordination key survives a namespace rename.
	keyHash := sha256.Sum256([]byte("yaklang.ir-schema.postgres.v1:" + id))
	key := int64(binary.BigEndian.Uint64(keyHash[:8]))
	lock := "SELECT pg_catalog.pg_advisory_xact_lock($1)"
	if readOnly {
		lock = "SELECT pg_catalog.pg_advisory_xact_lock_shared($1)"
	}
	if _, err := tx.ExecContext(ctx, lock, key); err != nil {
		return "", databaseFailure("postgres.schema_lock", err)
	}
	if err := verifyPostgresNamespace(ctx, tx, namespace, id); err != nil {
		return "", err
	}
	// Keep the selected namespace ahead of any existing temporary names on
	// the pooled session. PostgreSQL implicitly searches pg_catalog first.
	if _, err := tx.ExecContext(ctx, `SET LOCAL search_path = "`+namespace+`", pg_temp`); err != nil {
		return "", databaseFailure("postgres.search_path", err)
	}
	var selected sql.NullString
	if err := tx.QueryRowContext(ctx, "SELECT pg_catalog.current_schema()::text").Scan(&selected); err != nil {
		return "", databaseFailure("postgres.search_path", err)
	}
	if !selected.Valid || selected.String != namespace {
		return "", failure(dbcatalog.NamespaceMismatch, "postgres.search_path")
	}
	return id, nil
}

func verifyPostgresNamespace(ctx context.Context, tx *sql.Tx, namespace, expectedID string) error {
	id, err := postgresNamespaceID(ctx, tx, namespace)
	if err != nil {
		return err
	}
	if id != expectedID {
		return failure(dbcatalog.NamespaceMismatch, "postgres.namespace")
	}
	return nil
}

func postgresNamespaceID(ctx context.Context, tx *sql.Tx, namespace string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT oid::text FROM pg_catalog.pg_namespace WHERE nspname = $1`, namespace).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", failure(dbcatalog.NamespaceNotObserved, "postgres.namespace")
	}
	if err != nil {
		return "", databaseFailure("postgres.namespace", err)
	}
	return id, nil
}

func applyPostgresBaseline(ctx context.Context, tx *sql.Tx, namespace string) error {
	const query = `SELECT EXISTS (SELECT FROM pg_catalog.pg_class c WHERE c.relnamespace = n.oid)
OR EXISTS (SELECT FROM pg_catalog.pg_proc p WHERE p.pronamespace = n.oid)
OR EXISTS (SELECT FROM pg_catalog.pg_type t WHERE t.typnamespace = n.oid)
OR EXISTS (
	SELECT FROM pg_catalog.pg_depend d
	WHERE d.refclassid = 'pg_catalog.pg_namespace'::pg_catalog.regclass AND d.refobjid = n.oid
)
FROM pg_catalog.pg_namespace n WHERE n.nspname = $1`
	var occupied bool
	if err := tx.QueryRowContext(ctx, query, namespace).Scan(&occupied); err != nil {
		return databaseFailure("postgres.inspect_bootstrap_namespace", err)
	}
	if occupied {
		return failure(dbcatalog.InvalidCatalog, "postgres.bootstrap_namespace_not_empty")
	}
	if _, err := tx.ExecContext(ctx, string(postgresV1SQL)); err != nil {
		return databaseFailure("postgres.apply_baseline", err)
	}
	return nil
}

func recordPostgresBaseline(ctx context.Context, tx *sql.Tx, namespace string, step dbmigration.Migration) error {
	ledger := `"` + namespace + `"."` + migrationLedgerTable + `"`
	if _, err := tx.ExecContext(ctx, "CREATE TABLE "+ledger+` (
		version bigint PRIMARY KEY,
		checksum text NOT NULL,
		state text NOT NULL CHECK (state IN ('applied', 'applying', 'failed'))
	)`); err != nil {
		return databaseFailure("postgres.create_ledger", err)
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO "+ledger+" (version, checksum, state) VALUES ($1, $2, 'applied')",
		step.Version, hex.EncodeToString(step.Checksum[:]))
	if err != nil {
		return databaseFailure("postgres.record_baseline", err)
	}
	return nil
}
