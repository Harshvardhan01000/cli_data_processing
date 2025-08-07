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

func insertToolImage(db *sql.DB, row RowData, printingID, materialID int) (int64, error) {
	parsedDate, err := parseDatetime(row.CreationDate)
	if err != nil {
		return 0, fmt.Errorf("invalid date: %v", err)
	}

	query := `
		INSERT INTO toolimages (
			toolimage_client,
			toolimage_id,
			material,
			toolimage_creator,
			toolimage_printingmethod,
			current_datetime,
			change_datetime,
			toolimage_RIPSet_Name
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	res, err := db.Exec(
		query,
		"1",                 // toolimage_client
		row.ImageNumber,     // toolimage_id
		materialID,          // material
		"1",                 // toolimage_creator
		printingID,          // toolimage_printingmethod
		parsedDate,          // current_datetime
		parsedDate,          // change_datetime
		row.RippsettingName, // toolimage_RIPSet_Name
	)

	if err != nil {
		return 0, fmt.Errorf("insert failed: %v", err)
	}

	return res.LastInsertId()
}
