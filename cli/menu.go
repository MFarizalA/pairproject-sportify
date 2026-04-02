package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strings"
)

func Run(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n=============================")
		fmt.Println("         MAIN MENU           ")
		fmt.Println("=============================")
		fmt.Println(" 1. Product Management")
		fmt.Println(" 2. Category Management")
		fmt.Println(" 3. Customer Management")
		fmt.Println(" 4. Transaction Management")
		fmt.Println(" 5. Payment Method Management")
		fmt.Println(" 6. Reports")
		fmt.Println(" 0. Logout")
		fmt.Println("=============================")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			ProductMenu(db, scanner)
		case "2":
			CategoryMenu(db, scanner)
		case "3":
			CustomerMenu(db, scanner)
		case "4":
			TransactionMenu(db, scanner)
		case "5":
			PaymentMethodMenu(db, scanner)
		case "6":
			ReportMenu(db, scanner)
		case "0":
			fmt.Println("Logging out...")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}
