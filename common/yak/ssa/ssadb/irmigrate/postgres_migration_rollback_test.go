package irmigrate

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func TestMigratePostgresRollsBackPartialBootstrap(t *testing.T) {
	dsn := os.Getenv("YAKLANG_TEST_IR_MIGRATION_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set YAKLANG_TEST_IR_MIGRATION_POSTGRES_DSN to a disposable PostgreSQL database")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	namespace := "yak_ir_migrate_rollback_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := db.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := db.ExecContext(cleanup, "DROP SCHEMA "+namespace+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()

	validSQL := postgresV1SQL
	defer func() { postgresV1SQL = validSQL }()
	postgresV1SQL = append(append([]byte{}, validSQL...), "\nSELECT 1 / 0;\n"...)
	_, err = MigratePostgres(ctx, db, namespace, BootstrapPostgres)
	var typed *Error
	if !errors.As(err, &typed) || typed.Operation != "postgres.apply_baseline" {
		t.Fatalf("expected failure while applying the baseline, got %v", err)
	}
	var relations int
	query := `SELECT count(*) FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = $1`
	if err := db.QueryRowContext(ctx, query, namespace).Scan(&relations); err != nil {
		t.Fatal(err)
	}
	if relations != 0 {
		t.Fatalf("bootstrap failure left %d relations behind", relations)
	}
	postgresV1SQL = validSQL
	receipt, err := MigratePostgres(ctx, db, namespace, BootstrapPostgres)
	if err != nil || receipt.Outcome != "bootstrapped" {
		t.Fatalf("bootstrap retry = %+v, %v", receipt, err)
	}
}
