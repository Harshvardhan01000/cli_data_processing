package main

import (
	"database/sql"
	"fmt"
)

func GetOrCreateMaterial(db *sql.DB, printingMethodID int, materialName string) (int, error) {
	var id int

	err := db.QueryRow(`
		SELECT id FROM client_tool_material
		WHERE material_name = ? AND printing_method_id = ?
	`, materialName, printingMethodID).Scan(&id)

	if err == nil {
		return id, nil // Already exists
	} else if err != sql.ErrNoRows {
		return 0, fmt.Errorf("query error: %w", err)
	}

	query := `
		INSERT INTO client_tool_material (
			client_id,
			printing_method_id,
			material_id,
			material_name,
			material_type,
			material_thickness,
			material_manufacturer,
			material_scancode
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	// Default values
	clientID := 1
	materialID := "DEFAULT_ID"
	materialType := "DEFAULT_TYPE"
	materialThickness := "DEFAULT_THICKNESS"
	manufacturer := "DEFAULT_MANUFACTURER"
	scanCode := "DEFAULT_SCAN"

	result, err := db.Exec(query,
		clientID,
		printingMethodID,
		materialID,
		materialName,
		materialType,
		materialThickness,
		manufacturer,
		scanCode,
	)
	if err != nil {
		return 0, fmt.Errorf("insert error: %w", err)
	}

	newID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get insert id: %w", err)
	}

	return int(newID), nil
}
