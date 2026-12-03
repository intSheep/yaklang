# Checking a migration ledger

`CheckPostgres` compares a caller-provided manifest against an explicitly
named ledger. The manifest lists contiguous versions starting at one and the
SHA-256 of each step's exact SQL bytes. Each ledger row contains a `bigint`
version, a lowercase hexadecimal SHA-256 checksum, and a text state of
`applied`, `applying`, or `failed`.

| Status | Meaning |
| --- | --- |
| `current` | Every manifest step has a matching applied row. |
| `pending` | Applied rows form an exact nonempty prefix. The result lists the remaining versions. |
| `unmanaged` | The selected namespace exists and has no ledger relation. Legacy adoption and fresh setup require separate verification. |
| `blocked` | The ledger is empty, divergent, unfinished, newer than the manifest, or unsupported. |
| `unknown` | Input or the database read failed. The function also returns an error. |

The check uses a read-only transaction and fully qualified names in a
caller-owned connection pool. It pins a regular persistent ledger,
rechecks its identity and column types, then reads its rows in one statement.
It accepts ledgers without inheritance or row filtering. Migration execution
must recheck the ledger under its own schema lock. Runtime compatibility
also requires validating the physical schema and qualifying the handle used
to access it.
