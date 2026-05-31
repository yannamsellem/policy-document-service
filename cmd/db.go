package main

import (
	"fmt"
	"log/slog"

	"github.com/urfave/cli/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DBFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "db-url",
			Usage:   "Full database connection URL (overrides individual DB settings)",
			Sources: cli.EnvVars("DB_URL"),
		},
		&cli.StringFlag{
			Name:    "db-host",
			Usage:   "Database host address",
			Value:   "localhost",
			Sources: cli.EnvVars("DB_HOST"),
		},
		&cli.StringFlag{
			Name:    "db-port",
			Usage:   "Database port",
			Value:   "5432",
			Sources: cli.EnvVars("DB_PORT"),
		},
		&cli.StringFlag{
			Name:    "db-user",
			Usage:   "Database username",
			Sources: cli.EnvVars("DB_USER"),
		},
		&cli.StringFlag{
			Name:    "db-password",
			Usage:   "Database password",
			Sources: cli.EnvVars("DB_PASSWORD"),
		},
		&cli.StringFlag{
			Name:    "db-name",
			Usage:   "Database name",
			Value:   "policy_document_service",
			Sources: cli.EnvVars("DB_NAME"),
		},
	}
}

func InitDB(cmd *cli.Command) (*gorm.DB, error) {
	dbURL := cmd.String("db-url")
	if dbURL == "" {
		host := cmd.String("db-host")
		port := cmd.String("db-port")
		user := cmd.String("db-user")
		password := cmd.String("db-password")
		dbname := cmd.String("db-name")
		dbURL = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC", host, user, password, dbname, port)
	}

	slog.Info("Connecting to database...")
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
