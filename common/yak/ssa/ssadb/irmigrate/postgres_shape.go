package irmigrate

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"

	"github.com/yaklang/gorm/dbcatalog"
)

const migrationLedgerTable = "ir_schema_migrations"

// postgresV1Tables freezes the catalog scope of the embedded v1 baseline.
var postgresV1Tables = []string{
	"audit_edges",
	"audit_nodes",
	"audit_results",
	"ir_codes",
	"ir_const_pool_v1",
	"ir_indices_v1",
	"ir_name_pool_v1",
	"ir_offsets",
	"ir_programs",
	"ir_sources",
	"ir_types_v2",
	"project_general_storages",
	"report_records",
	"ssa_diff_results",
	"ssa_report_record_files",
	"ssa_report_records",
	"ssa_risk_disposals",
	"ssa_risks",
	"syntax_flow_scan_tasks",
	"ir_consts_v1",
}

// postgresV1Catalog defines the catalog facts serialized for the v1 digest.
type postgresV1Catalog struct {
	Tables     []dbcatalog.Table
	Relations  []dbcatalog.PostgresRelation
	Collations []dbcatalog.PostgresCollation
	Sequences  []dbcatalog.PostgresSequence
}

func postgresV1ShapeDigest(ctx context.Context, tx *sql.Tx, namespace string) ([sha256.Size]byte, error) {
	snapshot, err := dbcatalog.InspectPostgresTx(ctx, tx, namespace, postgresV1Tables)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	details := snapshot.PostgresDetails
	raw, err := json.Marshal(postgresV1Catalog{
		Tables: snapshot.Tables, Relations: details.Relations,
		Collations: details.Collations, Sequences: details.Sequences,
	})
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(raw), nil
}
