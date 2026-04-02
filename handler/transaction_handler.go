package handler

import (
	"database/sql"
	"fmt"

	"pairproject-sportify/entity"
)

func GetAllTransactions(db *sql.DB) ([]entity.Transaction, error) {
	query := `SELECT t.transaction_id, t.customer_id, c.name,
	          t.payment_method_id, pm.name, t.transaction_date,
	          COALESCE(pay.total_price, 0)
	          FROM transactions t
	          JOIN customers c ON t.customer_id = c.customer_id
	          JOIN payment_methods pm ON t.payment_method_id = pm.payment_method_id
	          LEFT JOIN payments pay ON t.transaction_id = pay.transaction_id
	          ORDER BY t.transaction_date DESC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []entity.Transaction
	for rows.Next() {
		var t entity.Transaction
		if err := rows.Scan(
			&t.TransactionID, &t.CustomerID, &t.CustomerName,
			&t.PaymentMethodID, &t.PaymentMethodName, &t.TransactionDate,
			&t.TotalPrice,
		); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}

func GetTransactionItems(db *sql.DB, transactionID string) ([]entity.TransactionItem, error) {
	query := `SELECT pt.transaction_id, pt.product_id, p.name, pt.quantity, pt.price
	          FROM product_transactions pt
	          JOIN products p ON pt.product_id = p.product_id
	          WHERE pt.transaction_id = ?`
	rows, err := db.Query(query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.TransactionItem
	for rows.Next() {
		var item entity.TransactionItem
		if err := rows.Scan(&item.TransactionID, &item.ProductID, &item.ProductName,
			&item.Quantity, &item.Price); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func CreateTransaction(db *sql.DB, customerID int, paymentMethodID string, items []entity.TransactionItem) error {
	if len(items) == 0 {
		return fmt.Errorf("transaction must have at least one item")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var transactionID string
	if err := tx.QueryRow("SELECT UUID()").Scan(&transactionID); err != nil {
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO transactions (transaction_id, customer_id, payment_method_id) VALUES (?, ?, ?)",
		transactionID, customerID, paymentMethodID,
	)
	if err != nil {
		return err
	}

	var totalPrice float64
	for _, item := range items {
		var price float64
		var stock int
		err = tx.QueryRow("SELECT price, stock FROM products WHERE product_id = ?", item.ProductID).
			Scan(&price, &stock)
		if err == sql.ErrNoRows {
			return fmt.Errorf("product with ID %d not found", item.ProductID)
		}
		if err != nil {
			return err
		}
		if stock < item.Quantity {
			return fmt.Errorf("insufficient stock for product ID %d (available: %d)", item.ProductID, stock)
		}

		_, err = tx.Exec(
			"INSERT INTO product_transactions (transaction_id, product_id, quantity, price) VALUES (?, ?, ?, ?)",
			transactionID, item.ProductID, item.Quantity, price,
		)
		if err != nil {
			return err
		}

		_, err = tx.Exec("UPDATE products SET stock = stock - ? WHERE product_id = ?", item.Quantity, item.ProductID)
		if err != nil {
			return err
		}

		totalPrice += price * float64(item.Quantity)
	}

	_, err = tx.Exec(
		"INSERT INTO payments (transaction_id, payment_method_id, total_price) VALUES (?, ?, ?)",
		transactionID, paymentMethodID, totalPrice,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}
