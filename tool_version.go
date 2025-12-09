package main

import (
	"database/sql"
	"fmt"
	"strings"
)

func createToolVersion(db *sql.DB, data VersionData, operatorID, toolID int64) (int64, error) {
	parsedDate, err := parseDatetime(data.CreationDate)
	if err != nil {
		return 0, fmt.Errorf("failed to parse creation date: %w", err)
	}

	parts := strings.Split(data.Version, "_")
	toolName := data.Version
	if len(parts) > 1 {
		toolName = parts[1]
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("failed to start transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	res, err := tx.Exec(`
		INSERT INTO tools
			(toolimage_id, tool_id, tool_active, creation_datetime, operator_id, tool_name, tool_id_number)
		VALUES (?, ?, 'Yes', ?, ?, ?, ?)`,
		toolID,
		data.Version,
		parsedDate,
		operatorID,
		toolName,
		1,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert tool version: %w", err)
	}

	newToolID, err := res.LastInsertId()

	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	fmt.Println("inserted record id:", newToolID)

	_, err = tx.Exec(`
		INSERT INTO tools_actions
			(tool_id, action, type, creation_datetime, operator_id)
		VALUES (?, 'Created', 'status', NOW(), ?)`,
		newToolID,
		operatorID,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert tool action log: %w", err)
	}

	return newToolID, nil
}
