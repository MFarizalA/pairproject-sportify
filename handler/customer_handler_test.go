package handler

import (
	"fmt"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCreateCustomer_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO customers").
		WithArgs("Alice", "alice@email.com", "pass123", "123 Main St").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := CreateCustomer(db, "Alice", "alice@email.com", "pass123", "123 Main St"); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestCreateCustomer_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO customers").
		WillReturnError(fmt.Errorf("duplicate entry for email"))

	if err := CreateCustomer(db, "Alice", "alice@email.com", "pass123", ""); err == nil {
		t.Error("expected error, got nil")
	}
}

func TestCreateCustomer_MissingFields(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := CreateCustomer(db, "", "alice@email.com", "pass123", ""); err == nil {
		t.Error("expected error for empty name, got nil")
	}
}

func TestGetAllCustomers_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"customer_id", "name", "email", "address"}).
		AddRow(1, "Alice", "alice@email.com", "123 Main St").
		AddRow(2, "Bob", "bob@email.com", "456 Oak Ave")

	mock.ExpectQuery("SELECT customer_id").WillReturnRows(rows)

	customers, err := GetAllCustomers(db)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if len(customers) != 2 {
		t.Errorf("expected 2 customers, got %d", len(customers))
	}
}

func TestGetAllCustomers_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT customer_id").WillReturnError(fmt.Errorf("db error"))

	customers, err := GetAllCustomers(db)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if customers != nil {
		t.Error("expected nil customers on error")
	}
}

func TestDeleteCustomer_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM customers").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := DeleteCustomer(db, 1); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestDeleteCustomer_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM customers").
		WithArgs(999).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := DeleteCustomer(db, 999); err == nil {
		t.Error("expected error for non-existent customer, got nil")
	}
}
