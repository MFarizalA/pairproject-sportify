package handler

import (
	"database/sql"
	"fmt"

	"pairproject-sportify/entity"
)

func GetAllCustomers(db *sql.DB) ([]entity.Customer, error) {
	rows, err := db.Query(
		"SELECT customer_id, name, email, COALESCE(address, '') FROM customers ORDER BY customer_id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []entity.Customer
	for rows.Next() {
		var c entity.Customer
		if err := rows.Scan(&c.CustomerID, &c.Name, &c.Email, &c.Address); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	return customers, nil
}

func GetCustomerByID(db *sql.DB, id int) (*entity.Customer, error) {
	var c entity.Customer
	err := db.QueryRow(
		"SELECT customer_id, name, email, COALESCE(address, '') FROM customers WHERE customer_id = ?", id,
	).Scan(&c.CustomerID, &c.Name, &c.Email, &c.Address)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("customer with ID %d not found", id)
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateCustomer(db *sql.DB, name, email, password, address string) error {
	if name == "" || email == "" || password == "" {
		return fmt.Errorf("name, email, and password are required")
	}
	_, err := db.Exec(
		"INSERT INTO customers (name, email, password, address) VALUES (?, ?, ?, ?)",
		name, email, password, address,
	)
	return err
}

func UpdateCustomer(db *sql.DB, id int, name, email, address string) error {
	if name == "" || email == "" {
		return fmt.Errorf("name and email are required")
	}
	result, err := db.Exec(
		"UPDATE customers SET name=?, email=?, address=? WHERE customer_id=?",
		name, email, address, id,
	)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("customer with ID %d not found", id)
	}
	return nil
}

func DeleteCustomer(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM customers WHERE customer_id=?", id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("customer with ID %d not found", id)
	}
	return nil
}
