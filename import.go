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

		data := ToolStatusRow{
			ToolID:       safeGet(row, 2),  // Tool column (100090, 100091, etc.)
			Status2:      safeGet(row, 4),  // STA_CHECKED_IN
			CreationDate: safeGet(row, 5),  // Date column
			Status1:      safeGet(row, 14), // Ready for production
			S1:           safeGet(row, 15), // N
			S2:           safeGet(row, 22), // V
			S3:           safeGet(row, 23), // W
			S4:           safeGet(row, 24),
		}

		err = InsertToolHistoryRecord(db, data.ToolID, data.Status1, data.Status2, data.CreationDate, data.S1, data.S2, data.S3, data.S4)
		if err != nil {
			log.Printf("❌ Row %d insert failed (ToolID %s): %v\n", rowNumber, data.ToolID, err)
		} else {
			log.Printf("✅ Row %d inserted: ToolID %s\n", rowNumber, data.ToolID)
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
