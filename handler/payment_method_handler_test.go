package handler

import (
	"fmt"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCreatePaymentMethod_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO payment_methods").
		WithArgs("Credit Card").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := CreatePaymentMethod(db, "Credit Card"); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestCreatePaymentMethod_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO payment_methods").
		WillReturnError(fmt.Errorf("db error"))

	if err := CreatePaymentMethod(db, "Credit Card"); err == nil {
		t.Error("expected error, got nil")
	}
}

func TestCreatePaymentMethod_EmptyName(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := CreatePaymentMethod(db, ""); err == nil {
		t.Error("expected error for empty name, got nil")
	}
}

func TestGetAllPaymentMethods_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"payment_method_id", "name"}).
		AddRow("uuid-1", "Credit Card").
		AddRow("uuid-2", "Bank Transfer")

	mock.ExpectQuery("SELECT payment_method_id").WillReturnRows(rows)

	methods, err := GetAllPaymentMethods(db)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if len(methods) != 2 {
		t.Errorf("expected 2 methods, got %d", len(methods))
	}
}

func TestGetAllPaymentMethods_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT payment_method_id").WillReturnError(fmt.Errorf("db error"))

	methods, err := GetAllPaymentMethods(db)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if methods != nil {
		t.Error("expected nil methods on error")
	}
}
