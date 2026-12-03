package dbmigration_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/yaklang/yaklang/common/schema/dbmigration"
)

func TestCheckPostgresLiveMigrationLedger(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("YAKLANG_TEST_MIGRATION_POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("set YAKLANG_TEST_MIGRATION_POSTGRES_DSN to an isolated PostgreSQL fixture")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	writer, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, writer.Close()) })

	namespace := "yak_Migration_Check_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	const ledgerTable = "Migration_Ledger"
	quotedSchema := pq.QuoteIdentifier(namespace)
	ledger := quotedSchema + "." + pq.QuoteIdentifier(ledgerTable)
	sample := quotedSchema + "." + pq.QuoteIdentifier("sample_rows")
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := writer.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	exec("CREATE SCHEMA " + quotedSchema)
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, err := writer.ExecContext(cleanupCtx, "DROP SCHEMA "+quotedSchema+" CASCADE")
		require.NoError(t, err)
	})
	exec("CREATE TABLE " + sample + " (id BIGINT PRIMARY KEY, note TEXT NOT NULL)")
	exec("INSERT INTO "+sample+" (id, note) VALUES ($1, $2)", int64(1), "fixture data")

	reader, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	// Use one connection with a read-only default and an unrelated search path
	// so the check exercises the explicitly selected schema.
	reader.SetMaxOpenConns(1)
	reader.SetMaxIdleConns(1)
	_, err = reader.ExecContext(ctx, "SET default_transaction_read_only TO on")
	require.NoError(t, err)
	_, err = reader.ExecContext(ctx, "SET search_path TO pg_catalog")
	require.NoError(t, err)

	expected := []dbmigration.Migration{
		{Version: 1, Checksum: sha256.Sum256([]byte("fixture step one"))},
		{Version: 2, Checksum: sha256.Sum256([]byte("fixture step two"))},
		{Version: 3, Checksum: sha256.Sum256([]byte("fixture step three"))},
	}
	type fixtureState struct {
		tables, sampleRows, ledgerRows string
	}
	observe := func(ledgerExists bool) fixtureState {
		t.Helper()
		var out fixtureState
		require.NoError(t, writer.QueryRowContext(ctx, `
			SELECT COALESCE(string_agg(table_name, ',' ORDER BY table_name), '')
			FROM information_schema.tables WHERE table_schema = $1
		`, namespace).Scan(&out.tables))
		require.NoError(t, writer.QueryRowContext(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(r) ORDER BY id), '[]')::text FROM "+sample+" r").Scan(&out.sampleRows))
		if ledgerExists {
			require.NoError(t, writer.QueryRowContext(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(r) ORDER BY version, state), '[]')::text FROM "+ledger+" r").Scan(&out.ledgerRows))
		}
		return out
	}
	check := func(want dbmigration.CheckStatus, ledgerExists bool) dbmigration.CheckResult {
		t.Helper()
		before := observe(ledgerExists)
		result, err := dbmigration.CheckPostgres(ctx, reader, namespace, ledgerTable, expected)
		require.NoError(t, err)
		require.Equal(t, want, result.Status)
		require.Equal(t, before, observe(ledgerExists), "checking must leave the fixture catalog and rows unchanged")
		return result
	}

	result, err := dbmigration.CheckPostgres(ctx, reader, namespace+"_absent", ledgerTable, expected)
	require.Error(t, err)
	require.Equal(t, dbmigration.Unknown, result.Status)
	check(dbmigration.Unmanaged, false)

	exec("CREATE VIEW " + ledger + " AS SELECT id FROM " + sample)
	require.Equal(t, "unsupported_ledger_relation", check(dbmigration.Blocked, false).Reason)
	exec("DROP VIEW " + ledger)
	exec("CREATE TABLE " + ledger + " (version TEXT PRIMARY KEY, checksum TEXT NOT NULL, state TEXT NOT NULL)")
	exec("INSERT INTO "+ledger+" VALUES ('1', $1, 'applied')", hex.EncodeToString(expected[0].Checksum[:]))
	require.Equal(t, "unexpected_ledger_columns", check(dbmigration.Blocked, true).Reason)
	exec("DROP TABLE " + ledger)

	exec("CREATE TABLE " + ledger + " (version BIGINT, checksum TEXT NOT NULL, state TEXT NOT NULL)")
	exec("INSERT INTO "+ledger+" VALUES (1, $1, 'applied'), (1, $1, 'failed')", hex.EncodeToString(expected[0].Checksum[:]))
	duplicate := check(dbmigration.Blocked, true)
	require.Equal(t, "non_contiguous_history", duplicate.Reason)
	require.Zero(t, duplicate.CurrentVersion)
	exec("UPDATE " + ledger + " SET version = NULL WHERE state = 'failed'")
	require.Equal(t, "non_contiguous_history", check(dbmigration.Blocked, true).Reason)
	exec("DROP TABLE " + ledger)

	exec("CREATE TABLE " + ledger + " (version BIGINT PRIMARY KEY, checksum TEXT NOT NULL, state TEXT NOT NULL)")
	require.Equal(t, "empty_ledger", check(dbmigration.Blocked, true).Reason)
	insert := func(migration dbmigration.Migration) {
		t.Helper()
		exec("INSERT INTO "+ledger+" (version, checksum, state) VALUES ($1, $2, 'applied')",
			migration.Version, hex.EncodeToString(migration.Checksum[:]))
	}
	insert(expected[0])
	pending := check(dbmigration.Pending, true)
	require.EqualValues(t, 1, pending.CurrentVersion)
	require.EqualValues(t, 3, pending.TargetVersion)
	require.Equal(t, []int64{2, 3}, pending.PendingVersions)

	insert(expected[1])
	insert(expected[2])
	current := check(dbmigration.Current, true)
	require.EqualValues(t, 3, current.CurrentVersion)
	require.EqualValues(t, 3, current.TargetVersion)
	require.Empty(t, current.PendingVersions)

	exec("UPDATE "+ledger+" SET checksum = $1 WHERE version = $2",
		hex.EncodeToString(expected[0].Checksum[:]), expected[1].Version)
	require.Equal(t, "checksum_mismatch", check(dbmigration.Blocked, true).Reason)
	exec("UPDATE "+ledger+" SET checksum = $1 WHERE version = $2",
		hex.EncodeToString(expected[1].Checksum[:]), expected[1].Version)

	exec("UPDATE "+ledger+" SET state = 'applying' WHERE version = $1", expected[2].Version)
	require.Equal(t, "migration_in_progress", check(dbmigration.Blocked, true).Reason)
	exec("UPDATE "+ledger+" SET state = 'failed' WHERE version = $1", expected[2].Version)
	require.Equal(t, "migration_failed", check(dbmigration.Blocked, true).Reason)

	exec("UPDATE "+ledger+" SET state = 'applied' WHERE version = $1", expected[2].Version)
	exec("ALTER TABLE " + ledger + " RENAME TO ir_schema_migrations")
	ledger = quotedSchema + ".ir_schema_migrations"
	before := observe(true)
	result, err = dbmigration.CheckPostgres(ctx, reader, namespace, "ir_schema_migrations", expected)
	require.NoError(t, err)
	require.Equal(t, current, result)
	require.Equal(t, before, observe(true))
}
