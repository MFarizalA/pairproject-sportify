package handler

import (
	"bufio"
	"database/sql"
	"fmt"
	"strings"

	"pairproject-sportify/entity"
)

func Login(db *sql.DB, scanner *bufio.Scanner) (*entity.Customer, error) {
	fmt.Print("Email: ")
	scanner.Scan()
	email := strings.TrimSpace(scanner.Text())

	fmt.Print("Password: ")
	scanner.Scan()
	password := strings.TrimSpace(scanner.Text())

	return GetCustomerByCredentials(db, email, password)
}

func GetCustomerByCredentials(db *sql.DB, email, password string) (*entity.Customer, error) {
	if email == "" || password == "" {
		return nil, fmt.Errorf("email and password are required")
	}

	var customer entity.Customer
	query := `SELECT customer_id, name, email, password, COALESCE(address, '')
	          FROM customers WHERE email = ? AND password = ?`
	err := db.QueryRow(query, email, password).Scan(
		&customer.CustomerID,
		&customer.Name,
		&customer.Email,
		&customer.Password,
		&customer.Address,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid email or password")
	}
	if err != nil {
		return nil, fmt.Errorf("login error: %w", err)
	}

	return &customer, nil
}
