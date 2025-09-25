package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
)

type RowData struct {
	Tool                     string
	CreationDate             string
	Material                 string
	PrintingMethod           string
	ToolImageRIPSetName      string
	ToolImageRIPMirrored     string
	ToolImageRIPInvert       string
	ToolImageRIPOutputFormat string
	ToolImageRIPResolution   string
	ToolImageRIPPlateDGC     string
	ToolImageRIPPressDGC     string
	SizeYMM                  string
	SizeXMM                  string
	SizeYInch                string
	SizeXInch                string
}

type Sheet struct {
	Sheet string
	Tool  string
	Color string
}

type VersionData struct {
	Tool         string
	Version      string
	CreationDate string
}

type ToolStatusRow struct {
	ToolID       string
	Status2      string
	CreationDate string
	Status1      string
	S1           string
	S2           string
	S3           string
	S4           string
}

func ReadCSVData(db *sql.DB, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	rowNumber := 1
	for {
		row, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return fmt.Errorf("error reading CSV row %d: %w", rowNumber, err)
		}
		rowNumber++

		productionOrderID := safeGet(row, 0)
		creationDateStr := safeGet(row, 3)
		statusRaw := safeGet(row, 4)
		operatorName := safeGet(row, 5)
		pressDateStr := safeGet(row, 8)
		toolReadyDateStr := safeGet(row, 9)
		pressName := safeGet(row, 11)
		sheetName := safeGet(row, 12)

		sheetID, err := getSheetID(db, sheetName)
		if err != nil {
			log.Printf("❌ Row %d finding sheet failed (ToolID %s): %v\n", rowNumber, productionOrderID, err)
		}

		err = insertProductionOrder(
			db,
			productionOrderID,
			creationDateStr,
			statusRaw,
			operatorName,
			pressDateStr,
			toolReadyDateStr,
			pressName,
			sheetID,
		)
		if err != nil {
			log.Printf("❌ Row %d insert failed (ToolID %s): %v\n", rowNumber, productionOrderID, err)
		} else {
			log.Printf("✅ Row %d inserted: ToolID %s\n", rowNumber, productionOrderID)
		}
		fmt.Println("Scan completed for row:", rowNumber)
	}

	return nil
}

func safeGet(row []string, idx int) string {
	if idx >= 0 && idx < len(row) {
		return row[idx]
	}
	return ""
}
