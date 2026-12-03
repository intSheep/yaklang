package irmigrate_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/yaklang/gorm/dbcatalog"
	"github.com/yaklang/yaklang/common/schema/dbmigration"
	"github.com/yaklang/yaklang/common/yak/ssa/ssadb/irmigrate"
)

func TestManagedPostgresLiveMigration(t *testing.T) {
	const fixtureEnv = "YAKLANG_TEST_IR_MIGRATION_POSTGRES_DSN"
	dsn := strings.TrimSpace(os.Getenv(fixtureEnv))
	if dsn == "" {
		t.Skip("set " + fixtureEnv + " to a disposable numeric-loopback PostgreSQL fixture")
	}

	t.Run("concurrent_bootstrap_and_replay", func(t *testing.T) {
		f := newIRMigrationPostgresFixture(t, dsn)
		f.check(t, dbmigration.Unmanaged)
		receipts := f.concurrentBootstrap(t, dsn)
		require.ElementsMatch(t, []string{"bootstrapped", "current"}, []string{receipts[0].Outcome, receipts[1].Outcome})

		before := f.rows(t, "ir_schema_migrations", "version")
		repeat := f.migrate(t, irmigrate.BootstrapPostgres, "current")
		for _, receipt := range receipts {
			receipt.Outcome = "current"
			require.Equal(t, repeat, receipt)
		}
		f.requireCurrent(t, repeat)
		require.Equal(t, before, f.rows(t, "ir_schema_migrations", "version"))
	})

	t.Run("explicit_adoption_preserves_existing_rows", func(t *testing.T) {
		f := newIRMigrationPostgresFixture(t, dsn)
		baseline := f.migrate(t, irmigrate.BootstrapPostgres, "bootstrapped")
		f.exec(t, "DROP TABLE "+f.relation("ir_schema_migrations"))
		f.exec(t, "INSERT INTO "+f.relation("ir_programs")+
			" (program_name, project_id, description) VALUES ($1, $2, $3)", "fixture_program", int64(42), "fixture program row")
		before := f.rows(t, "ir_programs", "program_name")
		check := f.check(t, dbmigration.Unmanaged)
		require.Equal(t, baseline.SchemaSHA256, check.SchemaSHA256)

		f.refuse(t, irmigrate.BootstrapPostgres)
		f.requireRelationMissing(t, "ir_schema_migrations")
		adopted := f.migrate(t, irmigrate.AdoptPostgres, "adopted")
		baseline.Outcome = "adopted"
		require.Equal(t, baseline, adopted)
		require.Equal(t, before, f.rows(t, "ir_programs", "program_name"))

		ledger := f.rows(t, "ir_schema_migrations", "version")
		repeat := f.migrate(t, irmigrate.AdoptPostgres, "current")
		adopted.Outcome = "current"
		require.Equal(t, adopted, repeat)
		f.requireCurrent(t, repeat)
		require.Equal(t, ledger, f.rows(t, "ir_schema_migrations", "version"))
		require.Equal(t, before, f.rows(t, "ir_programs", "program_name"))
	})

	t.Run("unknown_nonempty_namespace", func(t *testing.T) {
		f := newIRMigrationPostgresFixture(t, dsn)
		collation := f.relation("fixture_order")
		f.exec(t, "CREATE COLLATION "+collation+` FROM pg_catalog."C"`)
		f.refuse(t, irmigrate.BootstrapPostgres)
		f.requireRelationMissing(t, "ir_schema_migrations")
		f.exec(t, "DROP COLLATION "+collation)
		notes := f.relation("fixture_notes")
		f.exec(t, "CREATE TABLE "+notes+" (id BIGINT PRIMARY KEY, note TEXT NOT NULL)")
		f.exec(t, "INSERT INTO "+notes+" VALUES (1, 'fixture note')")
		before := f.rows(t, "fixture_notes", "id")
		check := f.check(t, dbmigration.Unmanaged)

		for _, mode := range []irmigrate.PostgresMigrationMode{irmigrate.BootstrapPostgres, irmigrate.AdoptPostgres} {
			f.refuse(t, mode)
			f.requireRelationMissing(t, "ir_schema_migrations")
			f.requireRelationMissing(t, "ir_programs")
			require.Equal(t, before, f.rows(t, "fixture_notes", "id"))
			require.Equal(t, check, f.check(t, dbmigration.Unmanaged))
		}
	})

	t.Run("managed_drift_does_not_rewrite_ledger", func(t *testing.T) {
		f := newIRMigrationPostgresFixture(t, dsn)
		f.exec(t, "CREATE TEMPORARY TABLE ir_programs (fixture text)")
		f.exec(t, "INSERT INTO pg_temp.ir_programs VALUES ('temporary row')")
		baseline := f.migrate(t, irmigrate.BootstrapPostgres, "bootstrapped")
		var temporary string
		require.NoError(t, f.db.QueryRowContext(f.ctx, "SELECT fixture FROM pg_temp.ir_programs").Scan(&temporary))
		require.Equal(t, "temporary row", temporary)
		f.exec(t, "ALTER TABLE "+f.relation("ir_programs")+" SET UNLOGGED")
		require.Equal(t, "physical_schema_mismatch", f.check(t, dbmigration.Blocked).History.Reason)
		f.exec(t, "ALTER TABLE "+f.relation("ir_programs")+" SET LOGGED")
		f.requireCurrent(t, baseline)
		f.exec(t, "ALTER TABLE "+f.relation("ir_programs")+" ADD COLUMN fixture_drift TEXT")
		ledger := f.rows(t, "ir_schema_migrations", "version")
		drift := f.check(t, dbmigration.Blocked)
		require.Equal(t, "physical_schema_mismatch", drift.History.Reason)
		require.Equal(t, baseline.SchemaSHA256, drift.ExpectedSHA256)
		require.NotEqual(t, drift.ExpectedSHA256, drift.SchemaSHA256)

		for _, mode := range []irmigrate.PostgresMigrationMode{irmigrate.BootstrapPostgres, irmigrate.AdoptPostgres} {
			f.refuse(t, mode)
			require.Equal(t, ledger, f.rows(t, "ir_schema_migrations", "version"))
			require.Equal(t, drift, f.check(t, dbmigration.Blocked))
		}
	})
}

type irMigrationPostgresFixture struct {
	ctx       context.Context
	db        *sql.DB
	namespace string
}

func newIRMigrationPostgresFixture(t *testing.T, dsn string) irMigrationPostgresFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	f := irMigrationPostgresFixture{
		ctx: ctx, db: openIRMigrationPostgres(t, dsn),
		namespace: "ir_migrate_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
	}
	quoted := pq.QuoteIdentifier(f.namespace)
	f.exec(t, "CREATE SCHEMA "+quoted)
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, err := f.db.ExecContext(cleanupCtx, "DROP SCHEMA "+quoted+" CASCADE")
		require.NoError(t, err)
	})
	return f
}

func openIRMigrationPostgres(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	connector, err := pq.NewConnector(dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL fixture DSN")
	}
	connector.Dialer(irMigrationLoopbackDialer{})
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

type irMigrationLoopbackDialer struct{}

func (d irMigrationLoopbackDialer) Dial(network, address string) (net.Conn, error) {
	return d.DialTimeout(network, address, 5*time.Second)
}

func (d irMigrationLoopbackDialer) DialTimeout(network, address string, timeout time.Duration) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return d.DialContext(ctx, network, address)
}

func (irMigrationLoopbackDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	ip, parseErr := netip.ParseAddr(host)
	if network != "tcp" || err != nil || parseErr != nil || !ip.Unmap().IsLoopback() {
		return nil, errors.New("PostgreSQL fixture must use numeric TCP loopback")
	}
	return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, address)
}

func (f irMigrationPostgresFixture) concurrentBootstrap(t *testing.T, dsn string) [2]irmigrate.PostgresMigrationReceipt {
	t.Helper()
	workers := [2]*sql.DB{openIRMigrationPostgres(t, dsn), openIRMigrationPostgres(t, dsn)}
	var workerPIDs [2]int
	for i, worker := range workers {
		require.NoError(t, worker.QueryRowContext(f.ctx, "SELECT pg_catalog.pg_backend_pid()").Scan(&workerPIDs[i]))
	}
	holder, err := f.db.BeginTx(f.ctx, nil)
	require.NoError(t, err)
	defer func() { _ = holder.Rollback() }()
	var namespaceID string
	var holderPID int
	require.NoError(t, holder.QueryRowContext(f.ctx, "SELECT oid::text, pg_catalog.pg_backend_pid() FROM pg_catalog.pg_namespace WHERE nspname = $1", f.namespace).Scan(&namespaceID, &holderPID))
	require.NotEqual(t, workerPIDs[0], workerPIDs[1])
	require.NotContains(t, workerPIDs, holderPID)

	// Hold the namespace guard to prove both calls reached PostgreSQL before
	// either could read or write the ledger.
	keyHash := sha256.Sum256([]byte("yaklang.ir-schema.postgres.v1:" + namespaceID))
	key := int64(binary.BigEndian.Uint64(keyHash[:8]))
	_, err = holder.ExecContext(f.ctx, "SELECT pg_catalog.pg_advisory_xact_lock($1)", key)
	require.NoError(t, err)

	migrationCtx, cancel := context.WithCancel(f.ctx)
	type result struct {
		receipt irmigrate.PostgresMigrationReceipt
		err     error
	}
	results := make(chan result, len(workers))
	pending := len(workers)
	defer func() {
		cancel()
		_ = holder.Rollback()
		timeout := time.NewTimer(5 * time.Second)
		defer timeout.Stop()
		for pending > 0 {
			select {
			case <-results:
				pending--
			case <-timeout.C:
				t.Error("concurrent PostgreSQL migrations did not stop after cleanup")
				return
			}
		}
	}()
	for _, worker := range workers {
		go func(worker *sql.DB) {
			receipt, err := irmigrate.MigratePostgres(migrationCtx, worker, f.namespace, irmigrate.BootstrapPostgres)
			results <- result{receipt, err}
		}(worker)
	}
	require.NoError(t, waitForIRPostgresBootstrapCalls(f.ctx, holder, holderPID, workerPIDs))
	require.NoError(t, holder.Commit())

	var receipts [2]irmigrate.PostgresMigrationReceipt
	for i := range receipts {
		select {
		case next := <-results:
			pending--
			require.NoError(t, next.err)
			receipts[i] = next.receipt
		case <-f.ctx.Done():
			t.Fatalf("concurrent PostgreSQL migrations did not finish: %v", f.ctx.Err())
		}
	}
	return receipts
}

func waitForIRPostgresBootstrapCalls(ctx context.Context, holder *sql.Tx, holderPID int, workerPIDs [2]int) error {
	poll, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	const query = "SELECT $1 = ANY(pg_catalog.pg_blocking_pids($2)) AND $1 = ANY(pg_catalog.pg_blocking_pids($3))"
	for {
		var bothWaiting bool
		if err := holder.QueryRowContext(poll, query, holderPID, workerPIDs[0], workerPIDs[1]).Scan(&bothWaiting); err != nil {
			return err
		}
		if bothWaiting {
			return nil
		}
		select {
		case <-poll.Done():
			return poll.Err()
		case <-ticker.C:
		}
	}
}

func (f irMigrationPostgresFixture) migrate(t *testing.T, mode irmigrate.PostgresMigrationMode, outcome string) irmigrate.PostgresMigrationReceipt {
	t.Helper()
	receipt, err := irmigrate.MigratePostgres(f.ctx, f.db, f.namespace, mode)
	require.NoError(t, err)
	require.Equal(t, outcome, receipt.Outcome)
	require.Equal(t, f.namespace, receipt.Namespace)
	require.Equal(t, int64(1), receipt.Version)
	manifest := irmigrate.PostgresManifest()
	require.Len(t, manifest, 1)
	require.Equal(t, manifest[0].Version, receipt.Version)
	require.Equal(t, hex.EncodeToString(manifest[0].Checksum[:]), receipt.MigrationSHA256)
	require.Regexp(t, "^[0-9a-f]{64}$", receipt.SchemaSHA256)
	return receipt
}

func (f irMigrationPostgresFixture) refuse(t *testing.T, mode irmigrate.PostgresMigrationMode) {
	t.Helper()
	_, err := irmigrate.MigratePostgres(f.ctx, f.db, f.namespace, mode)
	var refusal *irmigrate.Error
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, dbcatalog.InvalidCatalog, refusal.Code)
}

func (f irMigrationPostgresFixture) check(t *testing.T, want dbmigration.CheckStatus) irmigrate.PostgresManagedCheck {
	t.Helper()
	check, err := irmigrate.CheckManagedPostgres(f.ctx, f.db, f.namespace)
	require.NoError(t, err)
	require.Equal(t, want, check.History.Status)
	require.Regexp(t, "^[0-9a-f]{64}$", check.SchemaSHA256)
	require.Regexp(t, "^[0-9a-f]{64}$", check.ExpectedSHA256)
	return check
}

func (f irMigrationPostgresFixture) requireCurrent(t *testing.T, receipt irmigrate.PostgresMigrationReceipt) {
	t.Helper()
	check := f.check(t, dbmigration.Current)
	require.Equal(t, receipt.SchemaSHA256, check.ExpectedSHA256)
	require.Equal(t, receipt.SchemaSHA256, check.SchemaSHA256)
	require.Equal(t, receipt.Version, check.History.CurrentVersion)
	require.Equal(t, receipt.Version, check.History.TargetVersion)
	require.Empty(t, check.History.PendingVersions)
	rows, err := f.db.QueryContext(f.ctx, "SELECT version, checksum, state FROM "+f.relation("ir_schema_migrations"))
	require.NoError(t, err)
	defer rows.Close()
	var version int64
	var checksum, state string
	require.True(t, rows.Next())
	require.NoError(t, rows.Scan(&version, &checksum, &state))
	require.Equal(t, receipt.Version, version)
	require.Equal(t, receipt.MigrationSHA256, checksum)
	require.Equal(t, "applied", state)
	require.False(t, rows.Next(), "the schema must have exactly one ledger row")
	require.NoError(t, rows.Err())
}

func (f irMigrationPostgresFixture) requireRelationMissing(t *testing.T, table string) {
	t.Helper()
	var exists bool
	require.NoError(t, f.db.QueryRowContext(f.ctx, "SELECT pg_catalog.to_regclass($1) IS NOT NULL", f.relation(table)).Scan(&exists))
	require.False(t, exists, "unexpected relation %s", table)
}

func (f irMigrationPostgresFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	_, err := f.db.ExecContext(f.ctx, query, args...)
	require.NoError(t, err)
}

func (f irMigrationPostgresFixture) relation(table string) string {
	return pq.QuoteIdentifier(f.namespace) + "." + pq.QuoteIdentifier(table)
}

func (f irMigrationPostgresFixture) rows(t *testing.T, table, key string) string {
	t.Helper()
	query := "SELECT jsonb_agg(jsonb_build_array(r.tableoid::text, r.xmin::text, r.ctid::text, to_jsonb(r)) ORDER BY r." +
		pq.QuoteIdentifier(key) + ")::text FROM " + f.relation(table) + " AS r"
	var observed string
	require.NoError(t, f.db.QueryRowContext(f.ctx, query).Scan(&observed))
	return observed
}
