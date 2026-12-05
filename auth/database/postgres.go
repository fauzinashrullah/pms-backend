package database

import (
	"database/sql"
	"fmt"
	"os"
	"pms-be/shared/errors"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

var dsn string

func init() {
	godotenv.Load()
	dsn = os.Getenv("DATABASE_URL")
}

func ConnectDB() (*sql.DB, *errors.AppError) {

	if dsn == "" {
		return nil, errors.New(errors.CodeDatabaseError, "DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open(
		"pgx", 
		dsn,
	)

	if err != nil {
		return nil, errors.New(errors.CodeDatabaseError, "failed to connect to the database")
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to ping the database",
			Err:     err,
		}
	}

	fmt.Println("Connected to the database successfully!")
	return db, nil
}