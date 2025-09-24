package main

import (
	"database/sql"
	"fmt"
)

func GetOrCreatePrintingMethod(db *sql.DB, methodName string) (int, error) {
	var id int

	err := db.QueryRow(`
		SELECT id FROM client_printingmethods WHERE printing_method = ?
	`, methodName).Scan(&id)

	if err == nil {
		return id, nil
	} else if err != sql.ErrNoRows {
		return 0, fmt.Errorf("query error: %w", err)
	}

	insertQuery := `
		INSERT INTO client_printingmethods (
			client_id,
			printing_method,
			toolversion_support,
			max_name,
			max_impressions,
			max_amountofusages,
			toolversion_support_separationcharacter,
			toolversion_support_separationrange,
			tool_order_by,
			tool_require_vertical_size,
			tool_material_require,
			sort_id,
			during_tool_ordering,
			initial_tool_version_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.Exec(insertQuery,
		"1",        // client_id
		methodName, // printing_method (dynamic)
		"Yes",      // toolversion_support
		"Standard", // max_name
		55000,      // max_impressions
		3,          // max_amountofusages
		"_",        // separation char
		"3",        // separation range
		"TT4T",     // tool_order_by
		"Yes",      // require vertical size
		"No",       // material require
		1,          // sort_id
		0,          // during_tool_ordering
		5,          // initial_tool_version_count
	)
	if err != nil {
		return 0, fmt.Errorf("insert error: %w", err)
	}

	newID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("fetch inserted ID error: %w", err)
	}

	return int(newID), nil
}
