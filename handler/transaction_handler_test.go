package handler

import (
	"fmt"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"pairproject-sportify/entity"
)

func TestCreateTransaction_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT UUID").
		WillReturnRows(sqlmock.NewRows([]string{"UUID()"}).AddRow("test-uuid-1234"))
	mock.ExpectExec("INSERT INTO transactions").
		WithArgs("test-uuid-1234", 1, "pm-uuid-1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT price, stock").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"price", "stock"}).AddRow(99.99, 50))
	mock.ExpectExec("INSERT INTO product_transactions").
		WithArgs("test-uuid-1234", 1, 2, 99.99).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE products SET stock").
		WithArgs(2, 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO payments").
		WithArgs("test-uuid-1234", "pm-uuid-1", 199.98).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	items := []entity.TransactionItem{{ProductID: 1, Quantity: 2}}
	if err := CreateTransaction(db, 1, "pm-uuid-1", items); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestCreateTransaction_Failure_EmptyItems(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := CreateTransaction(db, 1, "pm-uuid-1", []entity.TransactionItem{}); err == nil {
		t.Error("expected error for empty items, got nil")
	}
}

func TestCreateTransaction_Failure_DBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT UUID").WillReturnError(fmt.Errorf("db error"))
	mock.ExpectRollback()

	items := []entity.TransactionItem{{ProductID: 1, Quantity: 2}}
	if err := CreateTransaction(db, 1, "pm-uuid-1", items); err == nil {
		t.Error("expected error, got nil")
	}
}

func TestGetAllTransactions_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{
		"transaction_id", "customer_id", "customer_name",
		"payment_method_id", "payment_method_name", "transaction_date", "total_price",
	}).AddRow("uuid-1", 1, "Alice", "pm-1", "Credit Card", time.Now(), 199.98)

	mock.ExpectQuery("SELECT t.transaction_id").WillReturnRows(rows)

	transactions, err := GetAllTransactions(db)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if len(transactions) != 1 {
		t.Errorf("expected 1 transaction, got %d", len(transactions))
	}
}

func TestGetAllTransactions_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT t.transaction_id").WillReturnError(fmt.Errorf("db error"))

	transactions, err := GetAllTransactions(db)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if transactions != nil {
		t.Error("expected nil transactions on error")
	}
}
