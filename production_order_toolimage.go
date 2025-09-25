package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

func insertProductionOrderToolImage(
	db *sql.DB,
	externalProductionOrderID string,
	externalToolImageID string,
	sheetPosition int,
	colorName string,
) error {
	var productionOrderID int
	err := db.QueryRow(`
		SELECT id FROM production_orders
		WHERE productionorder_id = ?
		LIMIT 1
	`, externalProductionOrderID).Scan(&productionOrderID)
	if err == sql.ErrNoRows {
		log.Printf("⚠️ No production_order found for external ID: %s\n", externalProductionOrderID)
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to query production_orders: %w", err)
	}

	var toolImageID int
	err = db.QueryRow(`
		SELECT id FROM toolimages
		WHERE toolimage_id = ?
		LIMIT 1
	`, externalToolImageID).Scan(&toolImageID)
	if err == sql.ErrNoRows {
		log.Printf("⚠️ No toolimage found for external ID: %s\n", externalToolImageID)
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to query toolimages: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO productionorders_toolimages (
			productionorder_id,
			toolimage_id,
			sheet_position,
			press_position,
			productionorders_toollmages_color,
			productionorders_toolImages_color_recipe,
			deleted_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, productionOrderID, toolImageID, sheetPosition, nil, colorName, "", nil)
	if err != nil {
		return fmt.Errorf("failed to insert into productionorders_toolimages: %w", err)
	}

	log.Printf("✅ Inserted tool image (ToolImageID: %s) for production order %s\n", externalToolImageID, externalProductionOrderID)
	return nil
}
