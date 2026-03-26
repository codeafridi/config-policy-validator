# Config Policy Validator

CLI tool that validates a JSON configuration file against a JSON policy file. Use it locally or in CI to enforce rules before deployment.

Each policy rule reports `PASS`, `FAIL`, or `SKIP` (skipped rules do not count as failures). The process exits with a non-zero status if any rule fails.

## Usage

Requires Go 1.22 (see `go.mod`).

```bash
go build -o validator ./cmd/validator
./validator -config <config.json> -policy <policy.json>
```

Example inputs are under `testdata/`.

## Policy format

- Root: optional `version` (`1`) and a `rules` array.
- Each rule requires `id` and at least one `require` predicate.
- Optional `when` limits when the rule runs: a single condition, or `all` / `any` over multiple predicates.
- Paths are dot-separated (e.g. `server.port`, `items.0.name`). The config root must be a JSON object.

Supported checks include equality, membership, numeric ordering, regex (`matches`), presence (`exists`), and `type`. See `internal/policy/model.go` for fields.

## Layout

| Path | Responsibility |
|------|----------------|
| `cmd/validator` | Entry point and output |
| `internal/config` | Config loading |
| `internal/policy` | Policy parsing |
| `internal/eval` | Evaluation |

Run tests: `go test ./...`

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | No failures |
| 1 | One or more rules failed |
| 2 | Invalid usage or I/O / parse error |
