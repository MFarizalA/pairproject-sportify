package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strings"

	"pairproject-sportify/handler"
)

func ReportMenu(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Reports ---")
		fmt.Println("1. Stock Report")
		fmt.Println("2. Customer Report")
		fmt.Println("3. Transaction Report")
		fmt.Println("0. Back")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			showStockReport(db)
		case "2":
			showCustomerReport(db)
		case "3":
			showTransactionReport(db)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func showStockReport(db *sql.DB) {
	report, err := handler.GetStockReport(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("\n========== STOCK REPORT ==========")
	fmt.Printf("%-5s %-25s %-15s %-10s %-10s\n", "ID", "Product", "Category", "Stock", "Price")
	fmt.Println(strings.Repeat("-", 70))
	for _, r := range report {
		status := ""
		if r.Stock == 0 {
			status = " [OUT OF STOCK]"
		} else if r.Stock < 10 {
			status = " [LOW STOCK]"
		}
		fmt.Printf("%-5d %-25s %-15s %-10d %-10.2f%s\n",
			r.ProductID, r.ProductName, r.CategoryName, r.Stock, r.Price, status)
	}
	fmt.Println(strings.Repeat("=", 70))
}

func showCustomerReport(db *sql.DB) {
	report, err := handler.GetCustomerReport(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("\n========== CUSTOMER REPORT ==========")
	fmt.Printf("%-5s %-20s %-30s %-12s\n", "ID", "Name", "Email", "Total Orders")
	fmt.Println(strings.Repeat("-", 72))
	for _, r := range report {
		fmt.Printf("%-5d %-20s %-30s %-12d\n", r.CustomerID, r.Name, r.Email, r.TotalOrders)
	}
	fmt.Println(strings.Repeat("=", 72))
}

func showTransactionReport(db *sql.DB) {
	report, err := handler.GetTransactionReport(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("\n========== TRANSACTION REPORT ==========")
	fmt.Printf("%-12s %-20s %-15s %-12s %-20s\n", "ID", "Customer", "Payment", "Total", "Date")
	fmt.Println(strings.Repeat("-", 82))

	var grandTotal float64
	for _, r := range report {
		shortID := r.TransactionID
		if len(shortID) > 8 {
			shortID = shortID[:8] + "..."
		}
		fmt.Printf("%-12s %-20s %-15s %-12.2f %-20s\n",
			shortID, r.CustomerName, r.PaymentMethodName,
			r.TotalPrice, r.TransactionDate.Format("2006-01-02 15:04"))
		grandTotal += r.TotalPrice
	}
	fmt.Println(strings.Repeat("-", 82))
	fmt.Printf("%-49s GRAND TOTAL: %.2f\n", "", grandTotal)
	fmt.Println(strings.Repeat("=", 82))
}
