package main

import (
	"context"
	"database/sql/driver"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const pgxVersion = "v5.9.2"

type Status int

const (
	Updating Status = iota
	Pending
	Scheduled
	Active
	Expired
	Disabling
	Disabled
	DeletePending
)

func (s Status) String() string {
	names := []string{
		"updating", "pending", "scheduled", "active",
		"expired", "disabling", "disabled", "delete_pending",
	}
	if int(s) < 0 || int(s) >= len(names) {
		return "unknown"
	}
	return names[s]
}

// Value implements driver.Valuer so pgx encodes Status as its string label,
// short-circuiting the encode-plan ordering change in v5.9.2.
func (s Status) Value() (driver.Value, error) {
	str := s.String()
	if str == "unknown" {
		return nil, fmt.Errorf("invalid Status value: %d", int(s))
	}
	return str, nil
}

func main() {
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "testdb",
			"POSTGRES_USER":     "postgres",
			"POSTGRES_PASSWORD": "password",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(30 * time.Second),
	}
	pg, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		log.Fatalf("start container: %v", err)
	}
	defer pg.Terminate(ctx) //nolint:errcheck

	host, err := pg.Host(ctx)
	if err != nil {
		log.Fatalf("host: %v", err)
	}
	mappedPort, err := pg.MappedPort(ctx, "5432")
	if err != nil {
		log.Fatalf("port: %v", err)
	}
	connStr := fmt.Sprintf(
		"host=%s port=%s user=postgres password=password dbname=testdb sslmode=disable",
		host, mappedPort.Port(),
	)

	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, `
		drop type if exists demo_status cascade;
		create type demo_status as enum (
			'updating','pending','scheduled','active',
			'expired','disabling','disabled','delete_pending'
		);
		drop table if exists demo;
		create table demo (id serial primary key, status demo_status);
	`)
	if err != nil {
		log.Fatalf("schema setup: %v", err)
	}

	status := Active

	fmt.Printf("pgx version : %s\n", pgxVersion)
	fmt.Printf("inserting   : Status(%d) — String()=%q\n", int(status), status.String())
	fmt.Printf("note        : driver.Valuer implemented — Value() returns string label\n")

	_, insertErr := conn.Exec(ctx, "insert into demo (status) values ($1)", status)
	if insertErr != nil {
		fmt.Printf("result      : FAIL\n")
		fmt.Printf("error       : %v\n", insertErr)
		fmt.Printf("VERDICT     : pgx %s + driver.Valuer — ENUM insert FAILED (unexpected)\n", pgxVersion)
		return
	}

	var stored string
	if err := conn.QueryRow(ctx, "select status::text from demo limit 1").Scan(&stored); err != nil {
		log.Fatalf("query stored value: %v", err)
	}
	fmt.Printf("result      : OK — stored=%q\n", stored)
	fmt.Printf("VERDICT     : pgx %s + driver.Valuer — ENUM insert SUCCEEDED (driver.Valuer short-circuits encode plan)\n", pgxVersion)
}
