package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/yaklang/yaklang/common/schema/dbmigration"
	"github.com/yaklang/yaklang/common/yak/ssa/ssadb/irmigrate"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected check, bootstrap, or adopt")
	}
	action := args[0]
	switch action {
	case "check", "bootstrap", "adopt":
	default:
		return errors.New("expected check, bootstrap, or adopt")
	}
	flags := flag.NewFlagSet(action, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	namespace := flags.String("namespace", "", "PostgreSQL schema name")
	dsnFile := flags.String("dsn-file", "", "file containing the PostgreSQL connection string")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if *namespace == "" || *dsnFile == "" || flags.NArg() != 0 {
		return errors.New("namespace and dsn-file are required")
	}
	dsn, err := readDSN(*dsnFile)
	if err != nil {
		return err
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return errors.New("could not initialize the PostgreSQL connection")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	encoder := json.NewEncoder(output)
	if action == "check" {
		state, err := irmigrate.CheckManagedPostgres(ctx, db, *namespace)
		if err != nil {
			return err
		}
		if err := encoder.Encode(state); err != nil {
			return err
		}
		if state.History.Status != dbmigration.Current {
			return errors.New("PostgreSQL IR schema requires maintenance")
		}
		return nil
	}
	receipt, err := irmigrate.MigratePostgres(ctx, db, *namespace, irmigrate.PostgresMigrationMode(action))
	if err != nil {
		return err
	}
	return encoder.Encode(receipt)
}

func readDSN(path string) (string, error) {
	const maxDSNBytes = 16 << 10
	file, err := os.Open(path)
	if err != nil {
		return "", errors.New("could not open the database connection file")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxDSNBytes+1))
	if err != nil || len(raw) > maxDSNBytes {
		return "", errors.New("could not read the database connection file")
	}
	dsn := strings.TrimSpace(string(raw))
	if dsn == "" {
		return "", errors.New("database connection file is empty")
	}
	return dsn, nil
}
