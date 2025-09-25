package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

var statusMap = map[string]string{
	"STA_WAITING_FOR_PREPARATION": "Created",
	"STA_WAITING_FOR_PLANNING":    "Created",
	"STA_ARCHIVED":                "Finished",
	"STA_DELETED":                 "Deleted",
}

func insertProductionOrder(
	db *sql.DB,
	productionOrderID string,
	creationDateStr string,
	statusRaw string,
	operatorName string,
	pressDateStr string,
	toolReadyDateStr string,
	pressName string,
	sheetID int64,
) error {
	clientID := "1"
	status, ok := statusMap[statusRaw]
	if !ok {
		return fmt.Errorf("invalid status")
	}
	creationDate, err := parseDatetime(creationDateStr)
	if err != nil {
		return fmt.Errorf("invalid creation date: %w", err)
	}
	pressDate, err := parseDatetime(pressDateStr)
	if err != nil {
		return fmt.Errorf("invalid press date: %w", err)
	}
	toolReadyDate, err := parseDatetime(toolReadyDateStr)
	if err != nil {
		return fmt.Errorf("invalid tool ready date: %w", err)
	}

	var pressID int
	err = db.QueryRow(`
		SELECT id FROM client_press WHERE client_id = ? AND press_name = ?
	`, clientID, pressName).Scan(&pressID)
	if err == sql.ErrNoRows {
		res, err := db.Exec(`
			INSERT INTO client_press (client_id, press_name, press_amountofunits)
			VALUES (?, ?, ?)`,
			clientID, pressName, "1",
		)
		if err != nil {
			return fmt.Errorf("failed to insert press: %w", err)
		}
		tempID, _ := res.LastInsertId()
		pressID = int(tempID)
		log.Printf("Inserted new press %s", pressName)
	} else if err != nil {
		return fmt.Errorf("failed to lookup press: %w", err)
	}

	// --- Insert or get operator ---
	var operatorID int
	err = db.QueryRow(`
		SELECT id FROM client_operator WHERE client_id = ? AND operator_name = ?
	`, clientID, operatorName).Scan(&operatorID)
	if err == sql.ErrNoRows {
		res, err := db.Exec(`
			INSERT INTO client_operator (operator_name, client_id, lang, date_format)
			VALUES (?, ?, ?, ?)`,
			operatorName, clientID, "en", "yyyy-mm-dd",
		)
		if err != nil {
			return fmt.Errorf("failed to insert operator: %w", err)
		}
		lastID, _ := res.LastInsertId()
		operatorID = int(lastID)
		log.Printf("Inserted new operator %s", operatorName)
	} else if err != nil {
		return fmt.Errorf("failed to lookup operator: %w", err)
	}

	// --- Insert production order ---
	prod_res, err := db.Exec(`
		INSERT INTO production_orders (
			productionorder_id,
			productionorder_client,
			productionorder_running_meter,
			productionorder_press_date,
			productionorder_toolready_date,
			productionorder_status,
			productionorder_creation_datetime,
			productionorder_update_datetime,
			productionorder_operator,
			productionorder_press,
			productionorder_sheet_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), ?, ?, ?)`,
		productionOrderID,
		clientID,
		"",
		pressDate,
		toolReadyDate,
		status,
		creationDate,
		operatorID,
		pressID,
		sheetID,
	)
	if err != nil {
		return fmt.Errorf("failed to insert production_order: %w", err)
	}

	prod_id, err := prod_res.LastInsertId()
	if err != nil {
		return fmt.Errorf("error retriviting id of prod: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO productionorder_actions (
		productionorder_id,
		sheet_id,
		action,
		operator_id,
		creation_datetime
		) VALUES (?,?,?,?,?)`,
		prod_id,
		sheetID,
		status,
		operatorID,
		creationDate,
	)

	log.Printf("✅ Inserted production_order %s", productionOrderID)
	return nil
}
