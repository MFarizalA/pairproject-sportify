package config

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func Connect() (*sql.DB, error) {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		// fmt.Print("Enter database URL (user:password@tcp(host:port)/dbname): ")
		fmt.Print("Enter database URL (root:haffasb123@tcp(localhost:3306)/pair_project_phase_1): ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		dsn = strings.TrimSpace(input)
	}

	if !strings.Contains(dsn, "parseTime") {
		if strings.Contains(dsn, "?") {
			dsn += "&parseTime=true"
		} else {
			dsn += "?parseTime=true"
		}
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	fmt.Println("Connected to database successfully!")
	return db, nil
}
