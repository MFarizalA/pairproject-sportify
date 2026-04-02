package handler

import (
	"database/sql"
	"fmt"

	"pairproject-sportify/entity"
)

func GetAllCategories(db *sql.DB) ([]entity.Category, error) {
	rows, err := db.Query("SELECT category_id, name FROM categories ORDER BY category_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []entity.Category
	for rows.Next() {
		var c entity.Category
		if err := rows.Scan(&c.CategoryID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func GetCategoryByID(db *sql.DB, id int) (*entity.Category, error) {
	var c entity.Category
	err := db.QueryRow("SELECT category_id, name FROM categories WHERE category_id = ?", id).
		Scan(&c.CategoryID, &c.Name)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("category with ID %d not found", id)
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateCategory(db *sql.DB, name string) error {
	if name == "" {
		return fmt.Errorf("category name cannot be empty")
	}
	_, err := db.Exec("INSERT INTO categories (name) VALUES (?)", name)
	return err
}

func UpdateCategory(db *sql.DB, id int, name string) error {
	if name == "" {
		return fmt.Errorf("category name cannot be empty")
	}
	result, err := db.Exec("UPDATE categories SET name=? WHERE category_id=?", name, id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("category with ID %d not found", id)
	}
	return nil
}

func DeleteCategory(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM categories WHERE category_id=?", id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("category with ID %d not found", id)
	}
	return nil
}
