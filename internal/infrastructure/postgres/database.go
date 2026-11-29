package postgres

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func Initialize(ctx context.Context, databaseURL string) error {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("parse database config: %w", err)
	}

	username := config.User
	password := config.Password
	databaseName := config.Database

	config.User = os.Getenv("POSTGRES_ADMIN_USER")
	config.Password = os.Getenv("POSTGRES_ADMIN_PASSWORD")
	config.Database = "postgres"

	if config.User == "" || config.Password == "" {
		return fmt.Errorf("administrator credentials are required")
	}

	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("connect as administrator: %w", err)
	}

	defer conn.Close(context.Background())

	if err := ensureUser(ctx, conn, username, password); err != nil {
		return err
	}

	if err := ensureDatabase(ctx, conn, databaseName, username); err != nil {
		return err
	}

	return nil
}

func ensureUser(
	ctx context.Context,
	conn *pgx.Conn,
	username string,
	password string,
) error {
	var exists bool

	err := conn.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname = $1)",
		username,
	).Scan(&exists)

	if err != nil {
		return fmt.Errorf("check user: %w", err)
	}

	if exists {
		fmt.Println("User already exists:", username)
		return nil
	}

	var query string

	err = conn.QueryRow(ctx,
		"SELECT format('CREATE ROLE %I WITH LOGIN PASSWORD %L', $1::text, $2::text)",
		username,
		password,
	).Scan(&query)

	if err != nil {
		return fmt.Errorf("prepare user creation: %w", err)
	}

	if _, err := conn.Exec(ctx, query); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	fmt.Println("User created:", username)

	return nil
}

func ensureDatabase(
	ctx context.Context,
	conn *pgx.Conn,
	databaseName string,
	username string,
) error {
	var exists bool

	err := conn.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)",
		databaseName,
	).Scan(&exists)

	if err != nil {
		return fmt.Errorf("check database: %w", err)
	}

	if exists {
		fmt.Println("Database already exists:", databaseName)
		return nil
	}

	query := fmt.Sprintf(
		"CREATE DATABASE %s OWNER %s",
		pgx.Identifier{databaseName}.Sanitize(),
		pgx.Identifier{username}.Sanitize(),
	)

	if _, err := conn.Exec(ctx, query); err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	fmt.Println("Database created:", databaseName)

	return nil
}
