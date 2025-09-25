package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"strings"
)

func InsertToolHistoryRecord(
	db *sql.DB,
	toolID string,
	status1 string,
	status2 string,
	creationDate string,
	S1, S2, S3, S4 string,
) error {
	statusMap := map[string]string{
		"Entfernt":             "Destroyed",
		"checked in":           "CheckIn",
		"Mounted":              "Tool mount",
		"Werkzeug entfernen":   "destroyed",
		"Ready for production": "PreCreate",
		"In Vorbereitung":      "PreCreate",
		"In production":        "In production",
		"STA_CHECKED_OUT":      "Checkout",
		"STA_CHECKED_IN":       "CheckIn",
		"In Produktion":        "In production",
	}

	// Normalize status
	rawStatus := strings.TrimSpace(status1)
	if rawStatus == "" {
		rawStatus = strings.TrimSpace(status2)
	}
	finalStatus, ok := statusMap[rawStatus]
	if !ok {
		return fmt.Errorf("invalid status: %s", rawStatus)
	}

	// Begin transaction
	tx, txErr := db.Begin()
	if txErr != nil {
		return fmt.Errorf("begin tx failed: %w", txErr)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// Lookup tool ID
	var toolVersionID int
	err := tx.QueryRow(`SELECT id FROM tools WHERE tool_id = ?`, toolID).Scan(&toolVersionID)
	if err == sql.ErrNoRows {
		tx.Rollback()
		return fmt.Errorf("tool_id %s not found", toolID)
	} else if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to query tools: %w", err)
	}

	// Insert into tools_actions
	res, err := tx.Exec(`
		INSERT INTO tools_actions (tool_id, action, type, creation_datetime, operator_id)
		VALUES (?, ?, ?, ?, ?)
	`, toolVersionID, finalStatus, "status", creationDate, 1)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to insert tool action: %w", err)
	}

	// Get last inserted ID
	toolActionID64, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to get tool action ID: %w", err)
	}
	toolActionID := int(toolActionID64)

	// Insert into archive if CheckIn
	if finalStatus == "CheckIn" {
		_, err = tx.Exec(`
			INSERT INTO tools_archive (
				tool_id, storage_1, storage_2, storage_3, storage_4, toolaction_ID
			) VALUES (?, ?, ?, ?, ?, ?)
		`, toolVersionID, S1, S2, S3, S4, toolActionID)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to insert into tools_archive: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	fmt.Printf("✅ Tool history inserted for tool_id %s with status %s\n", toolID, finalStatus)
	return nil
}
