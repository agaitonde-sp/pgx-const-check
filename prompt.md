I need you to reproduce a pgx version-specific encoding regression as a minimal, runnable demo. This is a real bug I'm validating, not a hypothetical — please actually run the code against a live Postgres, don't just reason about it.

## Background (verified facts — do not re-litigate, just reproduce)
- pgx commit 08c9bb1 ("Fix Stringer types encoded as text instead of numeric value in composite fields"), first released in v5.9.2 (April 2026), pulled fmt.Stringer handling out of TryWrapBuiltinTypeEncodePlan into a new TryWrapStringerEncodePlan, ordered AFTER TryWrapFindUnderlyingTypeEncodePlan.
- Effect: a named integer type (`type Status int`) with a String() method now prefers encoding via its underlying int codec instead of via String(). On v5.7.6 it encoded via String() (text); on v5.9.2 it encodes as an integer.
- Against a Postgres ENUM column (which expects text labels), the v5.9.2 behavior sends an integer and fails.

## What I want you to build
A single Go module that:
1. Defines `type Status int` with iota constants and a `String() method` returning the enum label (e.g. Active -> "active").
2. Connects to Postgres (read connstring from PGX_TEST_DATABASE env var; if unset, print a clear error and exit non-zero — do not silently skip).
3. Creates a throwaway schema: an enum type `demo_status AS ENUM ('updating','pending','scheduled','active','expired','disabling','disabled','delete_pending')` and a table with a column of that enum type. Drop/recreate at start so it's idempotent.
4. Runs `Exec` with an INSERT passing the RAW `data.Status` value (NOT .String()) into the enum column, and reports whether it succeeded and what got stored.
5. Prints the pgx version in use, the outcome (success + stored label, or the exact error), and a one-line verdict.

## The A/B test (this is the point)
Produce TWO runnable variants in the same repo, switched by Go module version:
- Variant A: pinned to `github.com/jackc/pgx/v5 v5.7.6`
- Variant B: pinned to `github.com/jackc/pgx/v5 v5.9.2`

Use a Makefile or shell script with targets `run-old` and `run-new` that each set the pgx version (via a separate go.mod / module dir, or `go get` + `go mod tidy` between runs — your choice, but make it deterministic and re-runnable). The expected result: A succeeds (inserts "active"), B fails with a Postgres error about the enum column receiving an integer / invalid input.

## Then prove the fix
Add a THIRD run target `run-fixed` that, on v5.9.2, makes the raw `data.Status` insert succeed again by implementing `driver.Valuer` on Status (Value() returns the label string, errors on out-of-range). Show that with Value() implemented, the SAME raw-value Exec now works on v5.9.2. This demonstrates driver.Valuer short-circuits the encode-plan ordering.

## Environment
- Use testContainers for running postgres.
- Use Go 1.25+ (v5.9.0 requires it).
- Keep it minimal — one main.go per concern is fine. No ORM, no frameworks.

## Output I want from you
1. The full file tree and contents.
2. The exact commands you ran and their real output for all three targets (run-old success, run-new failure, run-fixed success).
3. A 3-sentence summary confirming whether the plain-enum (non-composite) case reproduces, since the original commit was titled for composite fields — I specifically need to know if a direct enum column is affected too.

If anything doesn't reproduce as I described, tell me what actually happened rather than forcing the narrative — a negative result is useful.
