package main

import (
	"bufio"
	"fmt"
	"os"

	"pairproject-sportify/cli"
	"pairproject-sportify/config"
	"pairproject-sportify/handler"
)

func main() {
	db, err := config.Connect()
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=============================")
	fmt.Println("     SPORTIFY CLI APP         ")
	fmt.Println("=============================")

	for {
		fmt.Println("\n--- Please Login ---")
		customer, err := handler.Login(db, scanner)
		if err != nil {
			fmt.Printf("Login failed: %v\n", err)
			fmt.Println("Please try again.")
			continue
		}
		fmt.Printf("\nWelcome, %s!\n", customer.Name)
		cli.Run(db, scanner)
		fmt.Println("\nGoodbye!")
		break
	}
}
