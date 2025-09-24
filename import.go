package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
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

		data := VersionData{
			Version:      safeGet(row, 3),
			Tool:         safeGet(row, 1),
			CreationDate: safeGet(row, 4),
		}
		toolID, err := getToolImageId(db, data.Tool)
		if err != nil {
			fmt.Println(err)
			continue
		}
		err = createToolVersion(db, data, 1, toolID)
		if err != nil {
			fmt.Println(err)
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
