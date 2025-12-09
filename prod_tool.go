package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func insertProductionOrderTool(
	db *sql.DB,
	externalProductionOrderID string,
	externalToolImageID string,
	externalToolID string,
) error {
	var toolImageID, toolID string
	var productionOrderID int
	err := db.QueryRow(`
		SELECT id FROM production_orders
		WHERE old_inter_id = ?
		LIMIT 1
	`, externalProductionOrderID).Scan(&productionOrderID)
	if err == sql.ErrNoRows {
		log.Printf("⚠️ No production_order found for external ID: %s\n", externalProductionOrderID)
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to query production_orders: %w", err)
	}

	err = db.QueryRow(`SELECT id FROM toolimages WHERE toolimage_id = ? LIMIT 1`, externalToolImageID).Scan(&toolImageID)
	if err != nil {
		log.Printf("⚠️ ToolImage ID not found: %s", externalToolImageID)
		return nil
	}

	err = db.QueryRow(`SELECT id FROM tools WHERE tool_id = ? LIMIT 1`, externalToolID).Scan(&toolID)
	if err != nil {
		log.Printf("⚠️ Tool ID not found: %s", externalToolID)
		return nil
	}

	var prod_tool_action_id int
	err = db.QueryRow(`SELECT id FROM productionorder_action_tools WHERE productionorder_id = ? ORDER BY id DESC LIMIT 1`, externalToolID).Scan(&prod_tool_action_id)

	_, err = db.Exec(`
		INSERT INTO productionorders_tools (toolimage_id, tool_id, productionorder_id, active, usebox)
		VALUES (?, ?, ?, 'Yes', 'on')
	`, toolImageID, toolID, productionOrderID)
	if err != nil {
		return fmt.Errorf("failed to insert productionorders_tools: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO productionorder_action_tools (
		    productionorder_action_id,
		    productionorder_id,
		    toolimage_id,
		    tool_id,
		    action_usebox,
		    creation_datetime
		) VALUES (?,?,?,?,?,NOW())
		`,
		prod_tool_action_id,
		productionOrderID,
		toolImageID,
		toolID,
		"on",
	)

	if err != nil {
		return fmt.Errorf("failed to insert productionorder_action_tools: %w", err)
	}

	log.Printf("✅ Inserted into productionorders_tools: PO=%s ToolImage=%s Tool=%s", externalProductionOrderID, externalToolImageID, externalToolID)
	return nil
}
