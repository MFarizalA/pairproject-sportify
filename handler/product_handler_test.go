package handler

import (
	"fmt"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCreateProduct_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO products").
		WithArgs("Running Shoes", 99.99, "Great shoes", 1, 50).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := CreateProduct(db, "Running Shoes", 99.99, "Great shoes", 1, 50); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestCreateProduct_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO products").
		WillReturnError(fmt.Errorf("duplicate entry 'Running Shoes'"))

	if err := CreateProduct(db, "Running Shoes", 99.99, "Great shoes", 1, 50); err == nil {
		t.Error("expected error, got nil")
	}
}

func TestCreateProduct_InvalidInput(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := CreateProduct(db, "", 99.99, "", 1, 10); err == nil {
		t.Error("expected error for empty name, got nil")
	}
	if err := CreateProduct(db, "Shoes", -1, "", 1, 10); err == nil {
		t.Error("expected error for negative price, got nil")
	}
}

func TestGetAllProducts_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"product_id", "name", "price", "description", "category_id", "category_name", "stock"}).
		AddRow(1, "Running Shoes", 99.99, "Great shoes", 1, "Footwear", 50).
		AddRow(2, "Sports Bag", 49.99, "Durable bag", 2, "Accessories", 30)

	mock.ExpectQuery("SELECT p.product_id").WillReturnRows(rows)

	products, err := GetAllProducts(db)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestGetAllProducts_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT p.product_id").WillReturnError(fmt.Errorf("db error"))

	products, err := GetAllProducts(db)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if products != nil {
		t.Error("expected nil products on error")
	}
}

func TestDeleteProduct_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM products").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := DeleteProduct(db, 1); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestDeleteProduct_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM products").
		WithArgs(999).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := DeleteProduct(db, 999); err == nil {
		t.Error("expected error for non-existent product, got nil")
	}
}
