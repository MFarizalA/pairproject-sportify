package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strings"

	"pairproject-sportify/handler"
)

func PaymentMethodMenu(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Payment Method Management ---")
		fmt.Println("1. View All Payment Methods")
		fmt.Println("2. Add Payment Method")
		fmt.Println("3. Update Payment Method")
		fmt.Println("4. Delete Payment Method")
		fmt.Println("0. Back")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			listPaymentMethods(db)
		case "2":
			addPaymentMethod(db, scanner)
		case "3":
			updatePaymentMethod(db, scanner)
		case "4":
			deletePaymentMethod(db, scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func listPaymentMethods(db *sql.DB) {
	methods, err := handler.GetAllPaymentMethods(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(methods) == 0 {
		fmt.Println("No payment methods found.")
		return
	}
	fmt.Println("\n=== Payment Methods ===")
	fmt.Printf("%-5s %-36s %-20s\n", "No", "ID", "Name")
	fmt.Println(strings.Repeat("-", 65))
	for i, pm := range methods {
		fmt.Printf("%-5d %-36s %-20s\n", i+1, pm.PaymentMethodID, pm.Name)
	}
}

func addPaymentMethod(db *sql.DB, scanner *bufio.Scanner) {
	fmt.Print("Payment Method Name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	if err := handler.CreatePaymentMethod(db, name); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Payment method added successfully!")
}

func updatePaymentMethod(db *sql.DB, scanner *bufio.Scanner) {
	methods, err := handler.GetAllPaymentMethods(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	listPaymentMethods(db)

	fmt.Print("Enter number to update: ")
	scanner.Scan()
	input := strings.TrimSpace(scanner.Text())
	idx := 0
	fmt.Sscanf(input, "%d", &idx)
	if idx < 1 || idx > len(methods) {
		fmt.Println("Invalid selection.")
		return
	}
	selected := methods[idx-1]

	fmt.Printf("New Name [%s]: ", selected.Name)
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		name = selected.Name
	}

	if err := handler.UpdatePaymentMethod(db, selected.PaymentMethodID, name); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Payment method updated successfully!")
}

func deletePaymentMethod(db *sql.DB, scanner *bufio.Scanner) {
	methods, err := handler.GetAllPaymentMethods(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	listPaymentMethods(db)

	fmt.Print("Enter number to delete: ")
	scanner.Scan()
	input := strings.TrimSpace(scanner.Text())
	idx := 0
	fmt.Sscanf(input, "%d", &idx)
	if idx < 1 || idx > len(methods) {
		fmt.Println("Invalid selection.")
		return
	}
	selected := methods[idx-1]

	fmt.Print("Are you sure? (y/n): ")
	scanner.Scan()
	if strings.TrimSpace(scanner.Text()) != "y" {
		fmt.Println("Cancelled.")
		return
	}

	if err := handler.DeletePaymentMethod(db, selected.PaymentMethodID); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Payment method deleted successfully!")
}
