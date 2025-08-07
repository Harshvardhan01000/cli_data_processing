package main

import (
	"database/sql"
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
)

type RowData struct {
	Tool            string
	ImageNumber     string
	CreationDate    string
	Material        string
	PrintingMethod  string
	RippsettingName string
	User            string
}

func ReadExcelData(db *sql.DB, filePath string) error {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Println("⚠️ warning: failed to close Excel file:", err)
		}
	}()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return fmt.Errorf("failed to read rows from sheet: %w", err)
	}

	for i, row := range rows {
		if i == 0 {
			continue
		}

		data := RowData{
			Tool:            safeGet(row, 0),
			ImageNumber:     safeGet(row, 1),
			CreationDate:    safeGet(row, 3),
			Material:        safeGet(row, 4),
			PrintingMethod:  safeGet(row, 5),
			RippsettingName: safeGet(row, 6),
			User:            safeGet(row, 7),
		}

		printing_id, _ := GetOrCreatePrintingMethod(db, data.PrintingMethod)
		marerial_id, _ := GetOrCreateMaterial(db, printing_id, data.Material)
		tool_inserted, _ := insertToolImage(db, data, printing_id, marerial_id)
		fmt.Printf("inserted %v with id %v", data.ImageNumber, tool_inserted)
	}

	return nil
}

func safeGet(row []string, idx int) string {
	if idx < len(row) {
		return row[idx]
	}
	return ""
}
