package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func parseDatetime(dateStr string) (string, error) {
	layout := "2006-01-02 15:04:05.9999999"
	t, err := time.Parse(layout, dateStr)
	if err != nil {
		return "", err
	}
	return t.Format("2006-01-02 15:04:05"), nil
}

func insertToolImage(db *sql.DB, row RowData, printingID, materialID, sizeID int) (int64, error) {
	parsedDate, err := parseDatetime(row.CreationDate)
	if err != nil {
		return 0, fmt.Errorf("invalid date: %v", err)
	}

	query := `
INSERT INTO toolimages (
    toolimage_client,
    toolimage_id,
    material,
    toolimage_size,
    toolimage_creator,
    toolimage_printingmethod,
    current_datetime,
    change_datetime,
    toolimage_RIPSet_Name
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`

	res, err := db.Exec(
		query,
		"1",
		row.Tool,
		materialID,
		sizeID,
		"1",
		printingID,
		parsedDate,
		parsedDate,
		row.ToolImageRIPSetName,
	)

	if err != nil {
		return 0, fmt.Errorf("insert failed: %v", err)
	}

	return res.LastInsertId()
}

func updateToolImage(
	db *sql.DB,
	row RowData,
) (int64, error) {

	query := `
		UPDATE toolimages
		SET
			toolimage_RIPSet_Name = ?,
			toolimage_RIP_Mirrored = ?,
			toolimage_RIP_Invert = ?,
			toolimage_RIP_OutputFormat = ?,
			toolimage_RIP_Resolution = ?,
			toolimage_RIP_PlateDGC = ?,
			toolimage_RIP_PressDGC = ?
		WHERE toolimage_id = ?
	`

	res, err := db.Exec(
		query,
		row.ToolImageRIPSetName,
		row.ToolImageRIPMirrored,
		row.ToolImageRIPInvert,
		row.ToolImageRIPOutputFormat,
		row.ToolImageRIPResolution,
		row.ToolImageRIPPlateDGC,
		row.ToolImageRIPPressDGC,
		row.Tool,
	)
	if err != nil {
		return 0, fmt.Errorf("update failed: %v", err)
	}

	return res.RowsAffected()
}

func toolimageLog(db *sql.DB, row RowData) error {
	parsedDate, err := parseDatetime(row.CreationDate)
	if err != nil {
		return fmt.Errorf("invalid date: %v", err)
	}

	var toolImageID int64

	err = db.QueryRow(`SELECT id FROM toolimages WHERE toolimage_id = ?`, row.Tool).Scan(&toolImageID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("no toolimage found with toolimage_id %v", row.Tool)
		}
		return fmt.Errorf("failed to query toolimage_id: %w", err)
	}

	insertQuery := `
INSERT INTO toolimage_actions 
    (tool_image_id, action, type, creation_date, operator_id, note) 
VALUES (?, 'Tool Created', 'info', ?, 1, 'Tool is created')
`

	_, err = db.Exec(
		insertQuery,
		toolImageID,
		parsedDate,
	)
	if err != nil {
		return fmt.Errorf("failed to insert into toolimage_actions: %w", err)
	}
	return nil
}

func getToolImageId(db *sql.DB, tool string) (int64, error) {

	var toolImageID int64

	err := db.QueryRow(`SELECT id FROM toolimages WHERE toolimage_id = ?`, tool).Scan(&toolImageID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no toolimage found with toolimage_id %v", tool)
		}
		return 0, fmt.Errorf("failed to query toolimage_id: %w", err)
	}

	return toolImageID, nil
}
