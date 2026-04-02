package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"pairproject-sportify/handler"
)

func ProductMenu(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Product Management ---")
		fmt.Println("1. View All Products")
		fmt.Println("2. Add Product")
		fmt.Println("3. Update Product")
		fmt.Println("4. Delete Product")
		fmt.Println("0. Back")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			listProducts(db)
		case "2":
			addProduct(db, scanner)
		case "3":
			updateProduct(db, scanner)
		case "4":
			deleteProduct(db, scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func listProducts(db *sql.DB) {
	products, err := handler.GetAllProducts(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(products) == 0 {
		fmt.Println("No products found.")
		return
	}
	fmt.Println("\n=== Products ===")
	fmt.Printf("%-5s %-25s %-12s %-15s %-8s\n", "ID", "Name", "Price", "Category", "Stock")
	fmt.Println(strings.Repeat("-", 70))
	for _, p := range products {
		fmt.Printf("%-5d %-25s %-12.2f %-15s %-8d\n",
			p.ProductID, p.Name, p.Price, p.CategoryName, p.Stock)
	}
}

func addProduct(db *sql.DB, scanner *bufio.Scanner) {
	fmt.Print("Product Name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	fmt.Print("Price: ")
	scanner.Scan()
	price, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Invalid price.")
		return
	}

	fmt.Print("Description: ")
	scanner.Scan()
	description := strings.TrimSpace(scanner.Text())

	listCategories(db)
	fmt.Print("Category ID: ")
	scanner.Scan()
	categoryID, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid category ID.")
		return
	}

	fmt.Print("Stock: ")
	scanner.Scan()
	stock, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid stock.")
		return
	}

	if err := handler.CreateProduct(db, name, price, description, categoryID, stock); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Product added successfully!")
}

func updateProduct(db *sql.DB, scanner *bufio.Scanner) {
	listProducts(db)

	fmt.Print("Enter Product ID to update: ")
	scanner.Scan()
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	product, err := handler.GetProductByID(db, id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Name [%s]: ", product.Name)
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		name = product.Name
	}

	fmt.Printf("Price [%.2f]: ", product.Price)
	scanner.Scan()
	priceStr := strings.TrimSpace(scanner.Text())
	price := product.Price
	if priceStr != "" {
		price, err = strconv.ParseFloat(priceStr, 64)
		if err != nil {
			fmt.Println("Invalid price.")
			return
		}
	}

	fmt.Printf("Description [%s]: ", product.Description)
	scanner.Scan()
	description := strings.TrimSpace(scanner.Text())
	if description == "" {
		description = product.Description
	}

	fmt.Printf("Category ID [%d]: ", product.CategoryID)
	scanner.Scan()
	categoryStr := strings.TrimSpace(scanner.Text())
	categoryID := product.CategoryID
	if categoryStr != "" {
		categoryID, err = strconv.Atoi(categoryStr)
		if err != nil {
			fmt.Println("Invalid category ID.")
			return
		}
	}

	fmt.Printf("Stock [%d]: ", product.Stock)
	scanner.Scan()
	stockStr := strings.TrimSpace(scanner.Text())
	stock := product.Stock
	if stockStr != "" {
		stock, err = strconv.Atoi(stockStr)
		if err != nil {
			fmt.Println("Invalid stock.")
			return
		}
	}

	if err := handler.UpdateProduct(db, id, name, price, description, categoryID, stock); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Product updated successfully!")
}

func deleteProduct(db *sql.DB, scanner *bufio.Scanner) {
	listProducts(db)

	fmt.Print("Enter Product ID to delete: ")
	scanner.Scan()
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("Are you sure? (y/n): ")
	scanner.Scan()
	if strings.TrimSpace(scanner.Text()) != "y" {
		fmt.Println("Cancelled.")
		return
	}

	if err := handler.DeleteProduct(db, id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Product deleted successfully!")
}
