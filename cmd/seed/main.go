package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"pms-be/auth/database"
	"time"
)

var categories = []string{
	"KEBUTUHAN",
	"MAKAN",
	"JAJAN",
	"HIGH_VALUE",
	"WEARABLE",
	"HOUSEHOLD",
	"OPERASIONAL",
	"MAINTENANCE",
	"MODIFIKASI",
}

var titles = []string{
	"Nasi Goreng",
	"Ayam Goreng",
	"Air Mineral",
	"Bensin",
	"Pulsa",
	"Kopi",
	"Sabun",
	"Detergen",
	"Peralatan Rumah",
	"Transportasi",
}

func main() {
	db, appErr := database.ConnectDB()
	if appErr != nil {
		log.Fatal(appErr)
	}
	defer db.Close()

	const (
		total  = 500
		userID = 10
	)

	if err := seedExpenses(db, total, userID); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Successfully inserted %d expenses!\n", total)
}

func seedExpenses(db *sql.DB, total int, userID int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < total; i++ {
		title := titles[rng.Intn(len(titles))]
		category := categories[rng.Intn(len(categories))]
		quantity := rng.Intn(3) + 1
		amount := (rng.Intn(100) + 1) * 1000
		description := "Generated dummy data"

		expenseDate := time.Now().AddDate(
			0,
			0,
			-rng.Intn(90),
		).Format("2006-01-02")

		_, err := tx.Exec(
			`INSERT INTO expenses
			(title, quantity, amount, category, description, user_id, expense_date)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			title,
			quantity,
			amount,
			category,
			description,
			userID,
			expenseDate,
		)

		if err != nil {
			return fmt.Errorf("failed at expense %d: %w", i+1, err)
		}
	}

	return tx.Commit()
}
