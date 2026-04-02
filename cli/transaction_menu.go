package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"pairproject-sportify/entity"
	"pairproject-sportify/handler"
)

func TransactionMenu(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Transaction Management ---")
		fmt.Println("1. View All Transactions")
		fmt.Println("2. Create Transaction")
		fmt.Println("0. Back")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			listTransactions(db)
		case "2":
			createTransaction(db, scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func listTransactions(db *sql.DB) {
	transactions, err := handler.GetAllTransactions(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(transactions) == 0 {
		fmt.Println("No transactions found.")
		return
	}
	fmt.Println("\n=== Transactions ===")
	fmt.Printf("%-10s %-20s %-15s %-12s %-20s\n", "ID", "Customer", "Payment", "Total", "Date")
	fmt.Println(strings.Repeat("-", 82))
	for _, t := range transactions {
		shortID := t.TransactionID
		if len(shortID) > 8 {
			shortID = shortID[:8] + "..."
		}
		fmt.Printf("%-10s %-20s %-15s %-12.2f %-20s\n",
			shortID, t.CustomerName, t.PaymentMethodName,
			t.TotalPrice, t.TransactionDate.Format("2006-01-02 15:04"))
	}
}

func createTransaction(db *sql.DB, scanner *bufio.Scanner) {
	// Select customer
	listCustomers(db)
	fmt.Print("Enter Customer ID: ")
	scanner.Scan()
	customerID, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid customer ID.")
		return
	}

	// Select payment method
	methods, err := handler.GetAllPaymentMethods(db)
	if err != nil {
		fmt.Println("Error loading payment methods:", err)
		return
	}
	listPaymentMethods(db)
	fmt.Print("Enter payment method number: ")
	scanner.Scan()
	pmNum, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || pmNum < 1 || pmNum > len(methods) {
		fmt.Println("Invalid selection.")
		return
	}
	paymentMethodID := methods[pmNum-1].PaymentMethodID

	// Add items
	var items []entity.TransactionItem
	for {
		listProducts(db)
		fmt.Print("Enter Product ID (0 to finish): ")
		scanner.Scan()
		productID, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil {
			fmt.Println("Invalid product ID.")
			continue
		}
		if productID == 0 {
			break
		}

		fmt.Print("Quantity: ")
		scanner.Scan()
		quantity, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || quantity <= 0 {
			fmt.Println("Invalid quantity.")
			continue
		}

		items = append(items, entity.TransactionItem{
			ProductID: productID,
			Quantity:  quantity,
		})
		fmt.Printf("Added product ID %d x%d\n", productID, quantity)
	}

	if len(items) == 0 {
		fmt.Println("No items added. Transaction cancelled.")
		return
	}

	if err := handler.CreateTransaction(db, customerID, paymentMethodID, items); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Transaction created successfully!")
}
