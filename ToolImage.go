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
	fmt.Println(row.CreationDate)
	parsedDate, err := parseDatetime(row.CreationDate)
	if err != nil {
		return 0, fmt.Errorf("invalid date: %v", err)
	}

	query := `
	INSERT INTO toolimages (
toolimage_id,
toolimage_client,
material,
toolimage_size,
toolimage_creator,
toolimage_width,
toolimage_printingmethod,
toolimage_active,
current_datetime,
change_datetime,
toolimage_T1,
toolimage_T2,
toolimage_RIPSet_Name,
toolimage_RIP_Resolution,
toolimage_RIP_PlateDGC,
toolimage_RIP_PressDGC,
toolimage_RIP_OutputFormat,
toolimage_RIP_Mirrored,
toolimage_RIP_Invert,
toolimage_RIP_Printing_Conditions,
toolimage_colourusage_pct,
toolimage_RIP_Distortion_x,
toolimage_RIP_Distortion_y
	)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'From file','From file')
	`

	res, err := db.Exec(
		query,
		row.Tool,
		1,
		materialID,
		sizeID,
		34,
		row.ToolSize,
		printingID,
		"Yes",
		parsedDate,
		parsedDate,
		row.Toolimage_T1,
		row.Toolimage_T2,
		row.ToolImageRIPSetName,
		row.ToolImageRIPResolution,
		row.ToolImageRIPPlateDGC,
		row.ToolImageRIPPressDGC,
		row.ToolImageRIPOutputFormat,
		row.ToolImageRIPMirrored,
		row.ToolImageRIPInvert,
		row.ToolImageRIPPrintingCondition,
		row.ColorUsage,
	)

	if err != nil {
		return 0, fmt.Errorf("insert failed: %v", err)
	}

	toolimage_id, err := res.LastInsertId()

	insertQuery := `
	INSERT INTO toolimage_actions 
	(tool_image_id, action, type, creation_date, operator_id, note) 
	VALUES (?, 'Tool Created', 'info', ?, 1, 'Tool is created')
	`

	_, err = db.Exec(
		insertQuery,
		toolimage_id,
		parsedDate,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert into toolimage_actions: %w", err)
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

func toolimageLog(db *sql.DB, CreationDate string, toolID int64) error {
	parsedDate, err := parseDatetime(CreationDate)
	if err != nil {
		return fmt.Errorf("invalid date: %v", err)
	}
	insertQuery := `
INSERT INTO toolimage_actions 
    (tool_image_id, action, type, creation_date, operator_id, note) 
VALUES (?, 'Tool Created', 'info', ?, 1, 'Tool is created')
`

	_, err = db.Exec(
		insertQuery,
		toolID,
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

func updateMetaToolimage(db *sql.DB, row RowData) {

	insertQuery := `
INSERT INTO toolimage_actions 
    (tool_image_id, action, type, creation_date, operator_id, note) 
VALUES (?, 'Tool Created', 'info', ?, 1, 'Tool is created')
`

	_, err = db.Exec(
		insertQuery,
		toolID,
		parsedDate,
	)
	if err != nil {
		return fmt.Errorf("failed to insert into toolimage_actions: %w", err)
	}
	return nil
}
