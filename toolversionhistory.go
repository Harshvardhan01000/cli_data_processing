package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func InsertToolHistoryRecord(
	db *sql.DB,
	toolID string,
	status1 string,
	status2 string,
	creationDate string,
	S1, S2, S3, S4 int,
	toolImageID int64,
) error {
	parsedDate, err := parseDatetime(creationDate)
	if err != nil {
		return fmt.Errorf("invalid date: %v", err)
	}

	statusMap := map[string]string{
		"Removed":                "Destroyed",
		"Tool has been assigned": "Ordered",
		"Ready for production":   "Created",
		"checked in":             "CheckIn",
		"In production":          "In production",
		"Ordered":                "Ordered",
		// "Mounted":                "Tool mount",
		// "Werkzeug entfernen":     "destroyed",
		// "In Vorbereitung":        "PreCreate",
		// "STA_CHECKED_OUT":        "Checkout",
		// "STA_CHECKED_IN":         "CheckIn",
		// "In Produktion":          "In production",
	}

	// Normalize status
	rawStatus := strings.TrimSpace(status1)
	if rawStatus == "" || rawStatus == "NULL" {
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
	err = tx.QueryRow(`SELECT id FROM tools WHERE tool_id = ?`, toolID).Scan(&toolVersionID)
	if err == sql.ErrNoRows {
		data := VersionData{
			Version:      toolID,
			CreationDate: parsedDate,
		}
		tempID, err := createToolVersion(db, data, 1, toolImageID)
		toolVersionID = int(tempID)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to query tools: %w", err)
		}

	} else if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to query tools: %w", err)
	}

	// Insert into tools_actions
	res, err := tx.Exec(`
		INSERT INTO tools_actions (tool_id, action, type, creation_datetime, operator_id)
		VALUES (?, ?, ?, ?, ?)
	`, toolVersionID, finalStatus, "status", parsedDate, 1)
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

func getToolVersion(db *sql.DB, Tool_version string) (int, error) {
	var toolImageID int
	err := db.QueryRow(`SELECT id FROM tools WHERE tool_id = ?`, Tool_version).Scan(&toolImageID)
	if err != nil {
		return 0, err
	}
	return toolImageID, nil
}

func tool_version_history(db *sql.DB, tool_version, production_order, creation_date, machine_meter, status, storage_name, s1, s2, s3, oparator string) error {
	statusMapping := map[string]string{
		"Removed":                "Destroyed",
		"Tool has been assigned": "Tool has been assigned",
		"Ready for production":   "Created",
		"checked in":             "CheckIn",
		"In production":          "In production",
		"Ordered":                "Ordered",
		"To be prepared":         "Created",
	}

	var newStatus string
	var po_id int
	// 1. ProductionRun condition
	if machine_meter != "" && production_order != "" {
		newStatus = "ProductionRun"
		po_id, _ = getProdOrder(db, production_order)
		// 2. CheckIn condition when status is empty
	} else if status == "" && storage_name != "" {
		newStatus = "CheckIn"

		// 3. Normal status mapping
	} else {
		mapped, ok := statusMapping[status]
		if !ok {
			return fmt.Errorf("status '%s' is not valid or not in mapping", status)
		}
		newStatus = mapped
	}
	tv_id, err := getToolVersion(db, tool_version)

	if err != nil {
		return fmt.Errorf("error tool version fetching %v", err)
	}

	if newStatus == "Created" {
		var count int
		checkQuery := `SELECT COUNT(*) FROM tools_actions WHERE action = 'Created' AND tool_id = ?`
		err := db.QueryRow(checkQuery, tv_id).Scan(&count)
		if err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("tool already has a 'Created' action")
		}
	}

	operatorID, err := getSetOperator(db, 1, oparator)
	if err != nil {
		return err
	}

	creationDate, err := parseDatetime(creation_date)
	if err != nil {
		return fmt.Errorf("date parsing error %v", err)
	}
	var res sql.Result
	if newStatus == "Tool has been assigned" {
		newStatus = fmt.Sprintf("%s : %s", newStatus, production_order)
		res, err = db.Exec(`
		INSERT INTO tools_actions (tool_id, action, type, creation_datetime, operator_id)
		VALUES (?, ?, ?, ?, ?)
	`, tv_id, newStatus, "info", creationDate, operatorID)
	} else {

		res, err = db.Exec(`
		INSERT INTO tools_actions (tool_id, action, type, creation_datetime, operator_id)
		VALUES (?, ?, ?, ?, ?)
		`, tv_id, newStatus, "status", creationDate, operatorID)
	}

	toolActionID64, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("tool action inserting error %v", err)
	}

	if newStatus == "CheckIn" {
		toolActionID := int(toolActionID64)
		_, err = db.Exec(`
		    INSERT INTO tools_archive (
			tool_id,
			storage_1,
			storage_2,
			storage_3,
			storage_4,
			toolaction_ID,
			press,
			runningmeter,
			cart
		    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			tv_id, s1, s2, s3, "", toolActionID, "0", nil, nil,
		)
		if err != nil {
			return fmt.Errorf("failed to insert into tools_archive: %w", err)
		}
	}
	if newStatus == "ProductionRun" {
		_, err = db.Exec(`
			    INSERT INTO tools_productionruns (
				tool_id,
				operator_id,
				productionorder_id,
				running_meter,
				creation_datetime,
				toolaction_ID
			    ) VALUES (?, ?, ?, ?, ?, ?)
			`,
			tv_id,
			operatorID,
			po_id,
			machine_meter,
			creationDate,
			toolActionID64,
		)
		if err != nil {
			return fmt.Errorf("failed to insert into tools_archive: %w", err)
		}

	}

	return nil
}
