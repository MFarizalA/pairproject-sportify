package handler

import (
	"fmt"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestGetCustomerByCredentials_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"customer_id", "name", "email", "password", "address"}).
		AddRow(1, "John Doe", "john@email.com", "secret123", "123 Street")

	mock.ExpectQuery("SELECT customer_id").
		WithArgs("john@email.com", "secret123").
		WillReturnRows(rows)

	customer, err := GetCustomerByCredentials(db, "john@email.com", "secret123")
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if customer == nil || customer.Name != "John Doe" {
		t.Errorf("expected customer 'John Doe', got: %v", customer)
	}
}

func TestGetCustomerByCredentials_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT customer_id").
		WithArgs("wrong@email.com", "wrongpass").
		WillReturnError(fmt.Errorf("sql: no rows in result set"))

	customer, err := GetCustomerByCredentials(db, "wrong@email.com", "wrongpass")
	if err == nil {
		t.Error("expected error, got nil")
	}
	if customer != nil {
		t.Error("expected nil customer on failure")
	}
}

func TestGetCustomerByCredentials_EmptyCredentials(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	customer, err := GetCustomerByCredentials(db, "", "")
	if err == nil {
		t.Error("expected error for empty credentials, got nil")
	}
	if customer != nil {
		t.Error("expected nil customer for empty credentials")
	}
}
