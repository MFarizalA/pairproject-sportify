package entity

import "time"

type Transaction struct {
	TransactionID     string
	CustomerID        int
	CustomerName      string
	PaymentMethodID   string
	PaymentMethodName string
	TransactionDate   time.Time
	TotalPrice        float64
}

type TransactionItem struct {
	TransactionID string
	ProductID     int
	ProductName   string
	Quantity      int
	Price         float64
}
