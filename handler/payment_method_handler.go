package handler

import (
	"database/sql"
	"fmt"

	"pairproject-sportify/entity"
)

func GetAllPaymentMethods(db *sql.DB) ([]entity.PaymentMethod, error) {
	rows, err := db.Query("SELECT payment_method_id, name FROM payment_methods ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var methods []entity.PaymentMethod
	for rows.Next() {
		var pm entity.PaymentMethod
		if err := rows.Scan(&pm.PaymentMethodID, &pm.Name); err != nil {
			return nil, err
		}
		methods = append(methods, pm)
	}
	return methods, nil
}

func GetPaymentMethodByID(db *sql.DB, id string) (*entity.PaymentMethod, error) {
	var pm entity.PaymentMethod
	err := db.QueryRow("SELECT payment_method_id, name FROM payment_methods WHERE payment_method_id = ?", id).
		Scan(&pm.PaymentMethodID, &pm.Name)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment method not found")
	}
	if err != nil {
		return nil, err
	}
	return &pm, nil
}

func CreatePaymentMethod(db *sql.DB, name string) error {
	if name == "" {
		return fmt.Errorf("payment method name cannot be empty")
	}
	_, err := db.Exec("INSERT INTO payment_methods (name) VALUES (?)", name)
	return err
}

func UpdatePaymentMethod(db *sql.DB, id, name string) error {
	if name == "" {
		return fmt.Errorf("payment method name cannot be empty")
	}
	result, err := db.Exec("UPDATE payment_methods SET name=? WHERE payment_method_id=?", name, id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("payment method not found")
	}
	return nil
}

func DeletePaymentMethod(db *sql.DB, id string) error {
	result, err := db.Exec("DELETE FROM payment_methods WHERE payment_method_id=?", id)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("payment method not found")
	}
	return nil
}
