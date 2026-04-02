package handler

import (
	"database/sql"
	"time"
)

type StockReport struct {
	ProductID    int
	ProductName  string
	CategoryName string
	Stock        int
	Price        float64
}

type CustomerReport struct {
	CustomerID  int
	Name        string
	Email       string
	TotalOrders int
}

type TransactionReport struct {
	TransactionID     string
	CustomerName      string
	PaymentMethodName string
	TotalPrice        float64
	TransactionDate   time.Time
}

func GetStockReport(db *sql.DB) ([]StockReport, error) {
	query := `SELECT p.product_id, p.name, COALESCE(c.name, 'Uncategorized'), p.stock, p.price
	          FROM products p
	          LEFT JOIN categories c ON p.category_id = c.category_id
	          ORDER BY p.stock ASC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var report []StockReport
	for rows.Next() {
		var r StockReport
		if err := rows.Scan(&r.ProductID, &r.ProductName, &r.CategoryName, &r.Stock, &r.Price); err != nil {
			return nil, err
		}
		report = append(report, r)
	}
	return report, nil
}

func GetCustomerReport(db *sql.DB) ([]CustomerReport, error) {
	query := `SELECT c.customer_id, c.name, c.email, COUNT(t.transaction_id) as total_orders
	          FROM customers c
	          LEFT JOIN transactions t ON c.customer_id = t.customer_id
	          GROUP BY c.customer_id, c.name, c.email
	          ORDER BY total_orders DESC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var report []CustomerReport
	for rows.Next() {
		var r CustomerReport
		if err := rows.Scan(&r.CustomerID, &r.Name, &r.Email, &r.TotalOrders); err != nil {
			return nil, err
		}
		report = append(report, r)
	}
	return report, nil
}

func GetTransactionReport(db *sql.DB) ([]TransactionReport, error) {
	query := `SELECT t.transaction_id, c.name, pm.name, pay.total_price, t.transaction_date
	          FROM transactions t
	          JOIN customers c ON t.customer_id = c.customer_id
	          JOIN payment_methods pm ON t.payment_method_id = pm.payment_method_id
	          JOIN payments pay ON t.transaction_id = pay.transaction_id
	          ORDER BY t.transaction_date DESC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var report []TransactionReport
	for rows.Next() {
		var r TransactionReport
		if err := rows.Scan(&r.TransactionID, &r.CustomerName, &r.PaymentMethodName,
			&r.TotalPrice, &r.TransactionDate); err != nil {
			return nil, err
		}
		report = append(report, r)
	}
	return report, nil
}
