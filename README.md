# pgx-check

Minimal reproducer for a pgx v5.9.2 encoding regression affecting named integer types with `String()` methods inserted into PostgreSQL ENUM columns.

> Related upstream discussion: [jackc/pgx#2527 (comment)](https://github.com/jackc/pgx/discussions/2527#discussioncomment-16825073)

## The Bug

pgx commit `08c9bb1` ("Fix Stringer types encoded as text instead of numeric value in composite fields"), first released in **v5.9.2**, moved `fmt.Stringer` handling into a new `TryWrapStringerEncodePlan` ordered *after* `TryWrapFindUnderlyingTypeEncodePlan`.

**Effect:** a named integer type (`type Status int`) with a `String()` method now encodes via its underlying `int` codec instead of via `String()`. Against a PostgreSQL ENUM column (which expects text labels), pgx sends an integer and the insert fails.

| Version | Behavior |
|---------|----------|
| v5.7.6  | `Status` encoded as text label via `String()` — ENUM insert succeeds |
| v5.9.2  | `Status` encoded as integer via underlying type — ENUM insert fails |
| v5.9.2 + `driver.Valuer` | `Value()` short-circuits encode-plan ordering — ENUM insert succeeds |

## Variants

```
variant-old/    pgx v5.7.6  — no driver.Valuer  → succeeds (baseline)
variant-new/    pgx v5.9.2  — no driver.Valuer  → fails (regression)
variant-fixed/  pgx v5.9.2  + driver.Valuer     → succeeds (workaround)
```

Each variant spins up a throwaway Postgres 16 container via [testcontainers-go](https://golang.testcontainers.org/), creates a `demo_status` ENUM type and table, and inserts a raw `Status` value (not `.String()`) to observe how pgx encodes it.

## Usage

Requires Docker (for testcontainers) and Go 1.22+.

```sh
make run-old    # pgx v5.7.6, no driver.Valuer  — expect SUCCEED
make run-new    # pgx v5.9.2, no driver.Valuer  — expect FAIL
make run-fixed  # pgx v5.9.2 + driver.Valuer    — expect SUCCEED
```

## The Fix

Implement `driver.Valuer` on your named-integer type:

```go
func (s Status) Value() (driver.Value, error) {
    str := s.String()
    if str == "unknown" {
        return nil, fmt.Errorf("invalid Status value: %d", int(s))
    }
    return str, nil
}
```

`driver.Valuer` is checked before the encode-plan ordering that changed in v5.9.2, so it reliably encodes as the string label regardless of pgx version.
