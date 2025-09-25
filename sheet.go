package main

import (
	"database/sql"
	"fmt"
)

func createSheet(db *sql.DB, sheet string, operatorID int64) (int64, error) {
	var sheetID int64

	err := db.QueryRow(`SELECT id FROM sheets WHERE sheet_name = ?`, sheet).Scan(&sheetID)
	if err != nil {
		if err == sql.ErrNoRows {
			res, insertErr := db.Exec(`
				INSERT INTO sheets 
					(Sheet_client,sheet_operator,sheet_name, sheet_creation_date, sheet_active) 
				VALUES (1,1,?, NOW(), 'Yes')`, sheet)
			if insertErr != nil {
				return 0, fmt.Errorf("failed to insert sheet: %w", insertErr)
			}

			sheetID, err = res.LastInsertId()
			if err != nil {
				return 0, fmt.Errorf("failed to get last insert id: %w", err)
			}

			_, logErr := db.Exec(`
				INSERT INTO sheet_actions
					(sheet_id, Action, creation_datetime, operator_id, notes)
				VALUES (?, 'Sheet Created', NOW(), ?, 'Sheet Created')`,
				sheetID, operatorID)
			if logErr != nil {
				return sheetID, fmt.Errorf("sheet created but failed to insert action log: %w", logErr)
			}

			return sheetID, nil
		}
		return 0, fmt.Errorf("failed to query sheet_name: %w", err)
	}

	return sheetID, nil
}

func createToolAssignLog(db *sql.DB, sheetID, toolID int64, color string, operatorID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	var position int
	err = tx.QueryRow(`
		SELECT COUNT(*) + 1 
		FROM sheet_toolimages 
		WHERE sheet_id = ?`, sheetID).Scan(&position)
	if err != nil {
		return fmt.Errorf("failed to determine next position: %w", err)
	}

	_, err = tx.Exec(`
		INSERT INTO sheet_toolimages
			(sheet_id, sti_toolimage_id, sheet_toolimages_position, sheet_toolimages_color)
		VALUES (?, ?, ?, ?)`,
		sheetID, toolID, position, color)
	if err != nil {
		return fmt.Errorf("failed to insert into sheet_toolimages: %w", err)
	}

	action := fmt.Sprintf("Assigned to sheet into position %d", position)
	_, err = tx.Exec(`
		INSERT INTO sheet_actions
			(sheet_id, sheet_toolimage_id, Action, creation_datetime, operator_id)
		VALUES (?, ?, ?, NOW(), ?)`,
		sheetID, toolID, action, operatorID)
	if err != nil {
		return fmt.Errorf("failed to insert into sheet_actions: %w", err)
	}

	return nil
}

func getSheetID(db *sql.DB, sheetName string) (int64, error) {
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

	var sheetID int64
	err = tx.QueryRow(`
		SELECT id 
		FROM sheets 
		WHERE sheet_name = ?`, sheetName).Scan(&sheetID)
	if err != nil {
		return 0, fmt.Errorf("failed to find a sheet: %w", err)
	}

	return sheetID, nil
}
