package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func insertClientSize(db *sql.DB, clientID, printingMethodID int, sizeXmm, sizeYmm, sizeXinch, sizeYinch string) (int64, error) {
	// 1. Check if a record with the given sizes exists
	var existingID int64
	queryCheck := `
        SELECT id FROM client_size
        WHERE size_x_mm = ? AND size_y_mm = ? AND size_x_inch = ? AND size_y_inch = ?
        LIMIT 1
    `
	err := db.QueryRow(queryCheck, sizeXmm, sizeYmm, sizeXinch, sizeYinch).Scan(&existingID)
	if err == nil {
		// Found existing record, return its ID
		return existingID, nil
	} else if err != sql.ErrNoRows {
		// Unexpected error during query
		return 0, fmt.Errorf("query existing client_size failed: %v", err)
	}

	// 2. No existing record found — insert new record
	queryInsert := `
        INSERT INTO client_size (
            client_id,
            printing_method_id,
            size_x_mm,
            size_y_mm,
            size_x_inch,
            size_y_inch
        )
        VALUES (?, ?, ?, ?, ?, ?)
    `
	res, err := db.Exec(queryInsert, clientID, printingMethodID, sizeXmm, sizeYmm, sizeXinch, sizeYinch)
	if err != nil {
		return 0, fmt.Errorf("insert into client_size failed: %v", err)
	}

	return res.LastInsertId()
}
