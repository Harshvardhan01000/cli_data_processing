package main

import (
	"database/sql"
	"fmt"
	"log"
)

func getSetOperator(db *sql.DB, clientID int, operatorName string) (int, error) {
	var operatorID int
	err := db.QueryRow(`
		SELECT id FROM client_operator WHERE client_id = ? AND operator_name = ?
	`, clientID, operatorName).Scan(&operatorID)
	if err == sql.ErrNoRows {
		res, err := db.Exec(`
			INSERT INTO client_operator (operator_name, client_id, lang, date_format)
			VALUES (?, ?, ?, ?)`,
			operatorName, clientID, "en", "yyyy-mm-dd",
		)
		if err != nil {
			return 0, fmt.Errorf("failed to insert operator: %w", err)
		}
		lastID, _ := res.LastInsertId()
		operatorID = int(lastID)
		log.Printf("Inserted new operator %s", operatorName)
	} else if err != nil {
		return 0, fmt.Errorf("failed to lookup operator: %w", err)
	}
	return operatorID, nil
}
