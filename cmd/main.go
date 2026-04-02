package main

import (
	"fmt"
	"os"
	"pairproject-sportify/config"
	"pairproject-sportify/migration"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("Usage: go run cmd/migrate/main.go <sql-file>")
		return
	}

	filename := args[0]

	commands, err := migration.ReadDocuments(filename)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	db, err := config.Connect()
	if err != nil {
		fmt.Println("Error connecting database:", err)
		return
	}
	defer db.Close()

	err = migration.ExecuteSQLCommands(db, commands)
	if err != nil {
		fmt.Println("Error executing SQL:", err)
		return
	}

	fmt.Println("Migration success 🚀")
}
