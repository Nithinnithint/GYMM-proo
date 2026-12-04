package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDatabase() {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is missing")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	var err error

	DB, err = pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	if err := DB.Ping(ctx); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("Neon PostgreSQL connected successfully!")
}

func CreateTables() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(150) UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS members (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(150),
		phone BIGINT,
		gender VARCHAR(20),
		join_date DATE DEFAULT CURRENT_DATE,
		status VARCHAR(20) DEFAULT 'Active'
	);

	CREATE TABLE IF NOT EXISTS membership_plans (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		duration_days INT NOT NULL,
		price NUMERIC(10,2) NOT NULL
	);

	CREATE TABLE IF NOT EXISTS memberships (
		id BIGSERIAL PRIMARY KEY,
		member_id BIGINT REFERENCES members(id) ON DELETE CASCADE,
		plan_id BIGINT REFERENCES membership_plans(id),
		start_date DATE NOT NULL,
		end_date DATE NOT NULL,
		status VARCHAR(20) DEFAULT 'Active'
	);

	CREATE TABLE IF NOT EXISTS attendance (
		id BIGSERIAL PRIMARY KEY,
		member_id BIGINT REFERENCES members(id) ON DELETE CASCADE,
		check_in TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(context.Background(), query)
	if err != nil {
		log.Fatal("Table creation failed:", err)
	}

	// Migration: if the members table was created earlier with
	// phone VARCHAR, convert it to BIGINT. This only warns on failure
	// (for example when old rows contain spaces, + or dashes).
	migrate := `ALTER TABLE members ALTER COLUMN phone TYPE BIGINT USING phone::BIGINT;`
	if _, err := DB.Exec(context.Background(), migrate); err != nil {
		log.Println("Phone column migration skipped:", err)
	}

	log.Println("GymPro tables created successfully!")
}
