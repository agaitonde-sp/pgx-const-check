.PHONY: run-old run-new run-fixed tidy-all

tidy-all:
	cd variant-old   && go mod tidy
	cd variant-new   && go mod tidy
	cd variant-fixed && go mod tidy

run-old:
	@echo "=== run-old: pgx v5.7.6, no driver.Valuer ==="
	cd variant-old && go mod tidy && go run .

run-new:
	@echo "=== run-new: pgx v5.9.2, no driver.Valuer ==="
	cd variant-new && go mod tidy && go run .

run-fixed:
	@echo "=== run-fixed: pgx v5.9.2 + driver.Valuer ==="
	cd variant-fixed && go mod tidy && go run .
