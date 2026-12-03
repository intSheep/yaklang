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

func TestCheckPostgresRejectsLedgerReplacedWhileWaitingForReadLock(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("YAKLANG_TEST_MIGRATION_POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("set YAKLANG_TEST_MIGRATION_POSTGRES_DSN to an isolated PostgreSQL fixture")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	writer, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, writer.Close()) })
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)
	reader, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	reader.SetMaxOpenConns(1)
	reader.SetMaxIdleConns(1)

	namespace := "yak_Migration_Check_swap_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	const ledgerName = "migration_ledger"
	qualified := pq.QuoteIdentifier(namespace) + "."
	ledger, replacement := qualified+pq.QuoteIdentifier(ledgerName), qualified+pq.QuoteIdentifier("replacement_ledger")
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := writer.ExecContext(ctx, q, args...)
		require.NoError(t, err)
	}
	exec("CREATE SCHEMA " + pq.QuoteIdentifier(namespace))
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, err := writer.ExecContext(cleanupCtx, "DROP SCHEMA "+pq.QuoteIdentifier(namespace)+" CASCADE")
		require.NoError(t, err)
	})
	const ledgerColumns = " (version BIGINT PRIMARY KEY, checksum TEXT NOT NULL, state TEXT NOT NULL)"
	exec("CREATE TABLE " + ledger + ledgerColumns)
	exec("CREATE TABLE " + replacement + ledgerColumns)
	expected := []dbmigration.Migration{
		{Version: 1, Checksum: sha256.Sum256([]byte("fixture step one"))},
		{Version: 2, Checksum: sha256.Sum256([]byte("fixture step two"))},
	}
	for _, step := range expected {
		exec("INSERT INTO "+replacement+" (version, checksum, state) VALUES ($1, $2, 'applied')",
			step.Version, hex.EncodeToString(step.Checksum[:]))
	}
	exec("INSERT INTO "+ledger+" (version, checksum, state) VALUES (1, $1, 'applied')",
		hex.EncodeToString(expected[1].Checksum[:]))
	before, err := dbmigration.CheckPostgres(ctx, reader, namespace, ledgerName, expected)
	require.NoError(t, err)
	require.Equal(t, dbmigration.Blocked, before.Status)
	require.Equal(t, "checksum_mismatch", before.Reason)

	var readerPID int
	require.NoError(t, reader.QueryRowContext(ctx, "SELECT pg_catalog.pg_backend_pid()").Scan(&readerPID))
	holder, err := writer.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = holder.Rollback() }()
	_, err = holder.ExecContext(ctx, "LOCK TABLE "+ledger+" IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	var holderPID int
	var oldOID int64
	require.NoError(t, holder.QueryRowContext(ctx, "SELECT pg_catalog.pg_backend_pid(), $1::pg_catalog.regclass::oid::bigint", ledger).Scan(&holderPID, &oldOID))
	require.NotEqual(t, holderPID, readerPID)

	checkCtx, stopCheck := context.WithCancel(ctx)
	done := make(chan struct{})
	var raced dbmigration.CheckResult
	var checkErr error
	go func() {
		defer close(done)
		raced, checkErr = dbmigration.CheckPostgres(checkCtx, reader, namespace, ledgerName, expected)
	}()
	defer func() {
		stopCheck()
		_ = holder.Rollback()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("migration checker did not stop after fixture cleanup")
		}
	}()

	require.NoError(t, waitForLedgerAccessShare(t, ctx, holder, holderPID, readerPID, oldOID, done))
	_, err = holder.ExecContext(ctx, "ALTER TABLE "+ledger+" RENAME TO archived_ledger")
	require.NoError(t, err)
	_, err = holder.ExecContext(ctx, "ALTER TABLE "+replacement+" RENAME TO "+pq.QuoteIdentifier(ledgerName))
	require.NoError(t, err)
	require.NoError(t, holder.Commit())

	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("migration check did not finish after replacement")
	}
	require.Error(t, checkErr)
	require.Equal(t, dbmigration.Unknown, raced.Status)
	require.Empty(t, raced.PendingVersions)

	after, err := dbmigration.CheckPostgres(ctx, reader, namespace, ledgerName, expected)
	require.NoError(t, err)
	require.Equal(t, dbmigration.Current, after.Status, "a later check may inspect the new physical ledger")
}

func waitForLedgerAccessShare(
	t *testing.T, ctx context.Context, holder *sql.Tx, holderPID, readerPID int, ledgerOID int64, done <-chan struct{},
) error {
	t.Helper()
	poll, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	const query = `
		SELECT $1 = ANY(pg_catalog.pg_blocking_pids($2))
		       AND EXISTS (SELECT 1 FROM pg_catalog.pg_locks
		                   WHERE locktype = 'relation' AND pid = $2 AND relation = $3::oid
		                     AND mode = 'AccessShareLock' AND NOT granted)
	`
	for {
		var waiting bool
		if err := holder.QueryRowContext(poll, query, holderPID, readerPID, ledgerOID).Scan(&waiting); err != nil || waiting {
			return err
		}
		select {
		case <-done:
			t.Fatal("migration check exited before waiting on the chosen ledger")
		case <-poll.Done():
			return poll.Err()
		case <-ticker.C:
		}
	}
}
