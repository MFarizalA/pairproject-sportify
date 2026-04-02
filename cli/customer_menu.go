package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"pairproject-sportify/handler"
)

func CustomerMenu(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Customer Management ---")
		fmt.Println("1. View All Customers")
		fmt.Println("2. Add Customer")
		fmt.Println("3. Update Customer")
		fmt.Println("4. Delete Customer")
		fmt.Println("0. Back")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			listCustomers(db)
		case "2":
			addCustomer(db, scanner)
		case "3":
			updateCustomer(db, scanner)
		case "4":
			deleteCustomer(db, scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func listCustomers(db *sql.DB) {
	customers, err := handler.GetAllCustomers(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(customers) == 0 {
		fmt.Println("No customers found.")
		return
	}
	fmt.Println("\n=== Customers ===")
	fmt.Printf("%-5s %-20s %-30s %-20s\n", "ID", "Name", "Email", "Address")
	fmt.Println(strings.Repeat("-", 80))
	for _, c := range customers {
		fmt.Printf("%-5d %-20s %-30s %-20s\n", c.CustomerID, c.Name, c.Email, c.Address)
	}
}

func addCustomer(db *sql.DB, scanner *bufio.Scanner) {
	fmt.Print("Name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	fmt.Print("Email: ")
	scanner.Scan()
	email := strings.TrimSpace(scanner.Text())

	fmt.Print("Password: ")
	scanner.Scan()
	password := strings.TrimSpace(scanner.Text())

	fmt.Print("Address: ")
	scanner.Scan()
	address := strings.TrimSpace(scanner.Text())

	if err := handler.CreateCustomer(db, name, email, password, address); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Customer added successfully!")
}

func updateCustomer(db *sql.DB, scanner *bufio.Scanner) {
	listCustomers(db)

	fmt.Print("Enter Customer ID to update: ")
	scanner.Scan()
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	customer, err := handler.GetCustomerByID(db, id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Name [%s]: ", customer.Name)
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		name = customer.Name
	}

	fmt.Printf("Email [%s]: ", customer.Email)
	scanner.Scan()
	email := strings.TrimSpace(scanner.Text())
	if email == "" {
		email = customer.Email
	}

	fmt.Printf("Address [%s]: ", customer.Address)
	scanner.Scan()
	address := strings.TrimSpace(scanner.Text())
	if address == "" {
		address = customer.Address
	}

	if err := handler.UpdateCustomer(db, id, name, email, address); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Customer updated successfully!")
}

func deleteCustomer(db *sql.DB, scanner *bufio.Scanner) {
	listCustomers(db)

	fmt.Print("Enter Customer ID to delete: ")
	scanner.Scan()
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("Are you sure? (y/n): ")
	scanner.Scan()
	if strings.TrimSpace(scanner.Text()) != "y" {
		fmt.Println("Cancelled.")
		return
	}

	if err := handler.DeleteCustomer(db, id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Customer deleted successfully!")
}
