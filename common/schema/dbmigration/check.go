// Package dbmigration checks the recorded history of a versioned database schema.
// Callers supply the exact migration manifest for their schema and backend.
package dbmigration

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const maxMigrations = 4096

// Migration identifies a manifest step by its position and the SHA-256 of
// its exact SQL bytes. Manifest versions start at one and are contiguous.
type Migration struct {
	Version  int64
	Checksum [sha256.Size]byte
}

type CheckStatus string

const (
	Unknown   CheckStatus = "unknown"
	Unmanaged CheckStatus = "unmanaged"
	Current   CheckStatus = "current"
	Pending   CheckStatus = "pending"
	Blocked   CheckStatus = "blocked"
)

// CheckResult describes the migration ledger, independently of physical schema
// drift and runtime compatibility. PendingVersions is populated only when the
// ledger is a verified, clean prefix of the caller's manifest.
type CheckResult struct {
	Status          CheckStatus `json:"status"`
	Reason          string      `json:"reason,omitempty"`
	CurrentVersion  int64       `json:"current_version"`
	TargetVersion   int64       `json:"target_version"`
	PendingVersions []int64     `json:"pending_versions,omitempty"`
}

type historyEntry struct {
	version  int64
	checksum string
	state    string
}

func validateManifest(expected []Migration) error {
	if len(expected) == 0 || len(expected) > maxMigrations {
		return fmt.Errorf("dbmigration: manifest must contain 1 to %d steps", maxMigrations)
	}
	for i, step := range expected {
		if step.Version != int64(i+1) || step.Checksum == ([sha256.Size]byte{}) {
			return fmt.Errorf("dbmigration: invalid manifest step at position %d", i+1)
		}
	}
	return nil
}

func checkHistory(expected []Migration, history []historyEntry) CheckResult {
	result := CheckResult{Status: Blocked, TargetVersion: int64(len(expected))}
	if len(history) == 0 {
		result.Reason = "empty_ledger"
		return result
	}
	for i, entry := range history {
		switch {
		case entry.version > result.TargetVersion:
			result.Reason = "newer_version"
		case entry.version != result.CurrentVersion+1:
			result.Reason = "non_contiguous_history"
		case i+1 < len(history) && history[i+1].version == entry.version:
			result.Reason = "non_contiguous_history"
		case entry.checksum != hex.EncodeToString(expected[entry.version-1].Checksum[:]):
			result.Reason = "checksum_mismatch"
		default:
			switch entry.state {
			case "applied":
				result.CurrentVersion = entry.version
				continue
			case "applying":
				result.Reason = "migration_in_progress"
			case "failed":
				result.Reason = "migration_failed"
			default:
				result.Reason = "invalid_state"
			}
		}
		return result
	}
	result.Status = Current
	if result.CurrentVersion < result.TargetVersion {
		result.Status = Pending
		for _, step := range expected[result.CurrentVersion:] {
			result.PendingVersions = append(result.PendingVersions, step.Version)
		}
	}
	return result
}
