# IR schema maintenance

The IR migration package owns the versioned baseline and the rules for
initializing or adopting IR storage. It uses the shared
`github.com/yaklang/gorm/dbcatalog` reader for physical facts and
`common/schema/dbmigration` for ledger checks.

## PostgreSQL maintenance

`cmd/yak-ir-migrator` exposes three operations for an explicitly selected
PostgreSQL namespace. Supply the connection string in `-dsn-file`.

| Operation | Behavior |
| --- | --- |
| `check` | Compares the recorded migration and the physical IR schema against the embedded baseline. |
| `bootstrap` | Builds the baseline in an empty namespace and commits the schema and ledger together. |
| `adopt` | Records the baseline for a matching IR schema and preserves existing rows and unrelated tables. |

The initial baseline uses the 19 registered IR models and their PostgreSQL
patches from Yaklang `da709803bace1545f6abc0c46d94e78f9fa2215d`. The migration
baseline and its catalog fingerprint were verified on PostgreSQL 18.6. The
fingerprint covers tables, columns, indexes, constraints, collations,
persistence, and owned sequences. The frozen scope also observes the historical
`ir_consts_v1` table. Index definitions are relative to the target namespace.

Both maintenance modes take the same database-local exclusive advisory lock
for a namespace. A check takes the shared form for its transaction. Operators
drain legacy workers before maintenance. Runtime connection lifetime
coordination and DM are separate rollout requirements.
