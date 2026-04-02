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
	// Added "No." column, shifted others right
	fmt.Printf("%-4s %-5s %-25s %-15s %-8s %-10s\n", "Rank", "ID", "Product", "Category", "Stock", "Price")
	fmt.Println(strings.Repeat("-", 75))

	for i, r := range report {
		status := ""
		if r.Stock == 0 {
			status = " [OUT OF STOCK]"
		} else if r.Stock < 10 {
			status = " [LOW STOCK]"
		}
		// i+1 for Rank, r.ProductID for the actual Database ID
		fmt.Printf("%-4d %-5d %-25s %-15s %-8d %-10.2f%s\n",
			i+1, r.ProductID, r.ProductName, r.CategoryName, r.Stock, r.Price, status)
	}
	fmt.Println(strings.Repeat("=", 75))
}

func showCustomerReport(db *sql.DB) {
	report, err := handler.GetCustomerReport(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("\n========== CUSTOMER REPORT ==========")
	fmt.Printf("%-4s %-5s %-20s %-30s %-12s\n", "Rank", "ID", "Name", "Email", "Total Orders")
	fmt.Println(strings.Repeat("-", 78))

	for i, r := range report {
		fmt.Printf("%-4d %-5d %-20s %-30s %-12d\n",
			i+1, r.CustomerID, r.Name, r.Email, r.TotalOrders)
	}
	fmt.Println(strings.Repeat("=", 78))
}

func showTransactionReport(db *sql.DB) {
	report, err := handler.GetTransactionReport(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("\n========== TRANSACTION REPORT ==========")
	fmt.Printf("%-4s %-12s %-20s %-15s %-12s %-20s\n", "Rank", "Trans ID", "Customer", "Payment", "Total", "Date")
	fmt.Println(strings.Repeat("-", 90))

	var grandTotal float64
	for i, r := range report {
		shortID := r.TransactionID
		if len(shortID) > 8 {
			shortID = shortID[:8] + "..."
		}
		fmt.Printf("%-4d %-12s %-20s %-15s %-12.2f %-20s\n",
			i+1, shortID, r.CustomerName, r.PaymentMethodName,
			r.TotalPrice, r.TransactionDate.Format("2006-01-02 15:04"))
		grandTotal += r.TotalPrice
	}
	fmt.Println(strings.Repeat("-", 90))
	fmt.Printf("%-52s GRAND TOTAL: %.2f\n", "", grandTotal)
	fmt.Println(strings.Repeat("=", 90))
}
