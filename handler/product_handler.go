package handler

import (
	"database/sql"
	"fmt"

	"pairproject-sportify/entity"
)

func GetAllProducts(db *sql.DB) ([]entity.Product, error) {
	query := `SELECT p.product_id, p.name, p.price, COALESCE(p.description, ''),
	          COALESCE(p.category_id, 0), COALESCE(c.name, 'Uncategorized'), p.stock
	          FROM products p
	          LEFT JOIN categories c ON p.category_id = c.category_id
	          ORDER BY p.product_id`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next() {
		var p entity.Product
		if err := rows.Scan(&p.ProductID, &p.Name, &p.Price, &p.Description,
			&p.CategoryID, &p.CategoryName, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func GetProductByID(db *sql.DB, id int) (*entity.Product, error) {
	query := `SELECT product_id, name, price, COALESCE(description, ''), COALESCE(category_id, 0), stock
	          FROM products WHERE product_id = ?`
	var p entity.Product
	err := db.QueryRow(query, id).Scan(&p.ProductID, &p.Name, &p.Price, &p.Description, &p.CategoryID, &p.Stock)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("product with ID %d not found", id)
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreateProduct(db *sql.DB, name string, price float64, description string, categoryID, stock int) error {
	if name == "" {
		return fmt.Errorf("product name cannot be empty")
	}
	if price <= 0 {
		return fmt.Errorf("price must be greater than 0")
	}
	if stock < 0 {
		return fmt.Errorf("stock cannot be negative")
	}
	_, err := db.Exec(
		"INSERT INTO products (name, price, description, category_id, stock) VALUES (?, ?, ?, ?, ?)",
		name, price, description, categoryID, stock,
	)
	return err
}

func UpdateProduct(db *sql.DB, id int, name string, price float64, description string, categoryID, stock int) error {
	if name == "" {
		return fmt.Errorf("product name cannot be empty")
	}
	result, err := db.Exec(
		"UPDATE products SET name=?, price=?, description=?, category_id=?, stock=? WHERE product_id=?",
		name, price, description, categoryID, stock, id,
	)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("product with ID %d not found", id)
	}
	return nil
}

func DeleteProduct(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM products WHERE product_id=?", id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("product with ID %d not found", id)
	}
	return nil
}
