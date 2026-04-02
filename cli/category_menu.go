package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"pairproject-sportify/handler"
)

func CategoryMenu(db *sql.DB, scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Category Management ---")
		fmt.Println("1. View All Categories")
		fmt.Println("2. Add Category")
		fmt.Println("3. Update Category")
		fmt.Println("4. Delete Category")
		fmt.Println("0. Back")
		fmt.Print("Choose option: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			listCategories(db)
		case "2":
			addCategory(db, scanner)
		case "3":
			updateCategory(db, scanner)
		case "4":
			deleteCategory(db, scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func listCategories(db *sql.DB) {
	categories, err := handler.GetAllCategories(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if len(categories) == 0 {
		fmt.Println("No categories found.")
		return
	}
	fmt.Println("\n=== Categories ===")
	fmt.Printf("%-5s %-30s\n", "ID", "Name")
	fmt.Println(strings.Repeat("-", 35))
	for _, c := range categories {
		fmt.Printf("%-5d %-30s\n", c.CategoryID, c.Name)
	}
}

func addCategory(db *sql.DB, scanner *bufio.Scanner) {
	fmt.Print("Category Name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	if err := handler.CreateCategory(db, name); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Category added successfully!")
}

func updateCategory(db *sql.DB, scanner *bufio.Scanner) {
	listCategories(db)

	fmt.Print("Enter Category ID to update: ")
	scanner.Scan()
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("New Name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	if err := handler.UpdateCategory(db, id, name); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Category updated successfully!")
}

func deleteCategory(db *sql.DB, scanner *bufio.Scanner) {
	listCategories(db)

	fmt.Print("Enter Category ID to delete: ")
	scanner.Scan()
	id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}

	fmt.Print("Are you sure? (y/n): ")
	scanner.Scan()
	confirm := strings.TrimSpace(scanner.Text())
	if confirm != "y" {
		fmt.Println("Cancelled.")
		return
	}

	if err := handler.DeleteCategory(db, id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Category deleted successfully!")
}
