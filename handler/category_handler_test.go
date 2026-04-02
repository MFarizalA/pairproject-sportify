package handler

import (
	"fmt"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCreateCategory_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO categories").
		WithArgs("Sports").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := CreateCategory(db, "Sports"); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestCreateCategory_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("INSERT INTO categories").
		WithArgs("Sports").
		WillReturnError(fmt.Errorf("duplicate entry"))

	if err := CreateCategory(db, "Sports"); err == nil {
		t.Error("expected error, got nil")
	}
}

func TestGetAllCategories_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"category_id", "name"}).
		AddRow(1, "Sports").
		AddRow(2, "Equipment")

	mock.ExpectQuery("SELECT category_id").WillReturnRows(rows)

	categories, err := GetAllCategories(db)
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if len(categories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(categories))
	}
}

func TestGetAllCategories_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT category_id").WillReturnError(fmt.Errorf("db error"))

	categories, err := GetAllCategories(db)
	if err == nil {
		t.Error("expected error, got nil")
	}
	if categories != nil {
		t.Error("expected nil categories on error")
	}
}

func TestUpdateCategory_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("UPDATE categories").
		WithArgs("New Name", 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := UpdateCategory(db, 1, "New Name"); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestUpdateCategory_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("UPDATE categories").
		WithArgs("New Name", 999).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := UpdateCategory(db, 999, "New Name"); err == nil {
		t.Error("expected error for non-existent category, got nil")
	}
}

func TestDeleteCategory_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM categories").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := DeleteCategory(db, 1); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestDeleteCategory_Failure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec("DELETE FROM categories").
		WithArgs(999).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := DeleteCategory(db, 999); err == nil {
		t.Error("expected error for non-existent category, got nil")
	}
}
