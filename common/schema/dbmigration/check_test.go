package dbmigration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"slices"
	"testing"
)

func TestCheckHistory(t *testing.T) {
	first := Migration{Version: 1, Checksum: sha256.Sum256([]byte("first migration"))}
	second := Migration{Version: 2, Checksum: sha256.Sum256([]byte("second migration"))}
	expected := []Migration{first, second}
	applied1 := historyEntry{version: 1, checksum: hex.EncodeToString(first.Checksum[:]), state: "applied"}
	applied2 := historyEntry{version: 2, checksum: hex.EncodeToString(second.Checksum[:]), state: "applied"}
	checksumMismatch := applied2
	checksumMismatch.checksum = applied1.checksum
	applying := applied2
	applying.state = "applying"
	failed := applied2
	failed.state = "failed"
	duplicateFailed := applied1
	duplicateFailed.state = "failed"
	unknownState := applied2
	unknownState.state = "unknown"

	tests := []struct {
		name    string
		history []historyEntry
		status  CheckStatus
		reason  string
		current int64
		pending []int64
	}{
		{name: "empty ledger", status: Blocked, reason: "empty_ledger"},
		{name: "verified prefix", history: []historyEntry{applied1}, status: Pending, current: 1, pending: []int64{2}},
		{name: "all applied", history: []historyEntry{applied1, applied2}, status: Current, current: 2},
		{name: "missing first version", history: []historyEntry{applied2}, status: Blocked, reason: "non_contiguous_history"},
		{name: "duplicate with failed row last", history: []historyEntry{applied1, duplicateFailed}, status: Blocked, reason: "non_contiguous_history"},
		{name: "duplicate with failed row first", history: []historyEntry{duplicateFailed, applied1}, status: Blocked, reason: "non_contiguous_history"},
		{name: "newer version", history: []historyEntry{applied1, applied2, {version: 3}}, status: Blocked, reason: "newer_version", current: 2},
		{name: "different checksum", history: []historyEntry{applied1, checksumMismatch}, status: Blocked, reason: "checksum_mismatch", current: 1},
		{name: "application started", history: []historyEntry{applied1, applying}, status: Blocked, reason: "migration_in_progress", current: 1},
		{name: "application failed", history: []historyEntry{applied1, failed}, status: Blocked, reason: "migration_failed", current: 1},
		{name: "unknown state", history: []historyEntry{applied1, unknownState}, status: Blocked, reason: "invalid_state", current: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkHistory(expected, tt.history)
			if got.Status != tt.status || got.Reason != tt.reason || got.CurrentVersion != tt.current ||
				got.TargetVersion != 2 || !slices.Equal(got.PendingVersions, tt.pending) {
				t.Fatalf("checkHistory() = %+v", got)
			}
		})
	}
}

func TestCheckPostgresValidatesBeforeBorrowingConnection(t *testing.T) {
	// No live connector is installed. Invalid input must return before touching
	// the caller's pool.
	db := &sql.DB{}
	step := Migration{Version: 1, Checksum: sha256.Sum256([]byte("migration"))}
	tests := []struct {
		namespace string
		table     string
		manifest  []Migration
	}{
		{namespace: "catalog.table", table: "ledger", manifest: []Migration{step}},
		{namespace: "catalog", table: "ledger-table", manifest: []Migration{step}},
		{namespace: "catalog", table: "ledger"},
		{namespace: "catalog", table: "ledger", manifest: []Migration{{Version: 1}}},
		{namespace: "catalog", table: "ledger", manifest: []Migration{step, step}},
	}
	for _, tt := range tests {
		result, err := CheckPostgres(context.Background(), db, tt.namespace, tt.table, tt.manifest)
		if err == nil || result.Status != Unknown || len(result.PendingVersions) != 0 {
			t.Fatalf("CheckPostgres(%q, %q) = %+v, %v", tt.namespace, tt.table, result, err)
		}
	}
}
