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

		data := RowData{
			Tool:                     safeGet(row, 1),
			CreationDate:             safeGet(row, 3),
			Material:                 safeGet(row, 6),
			PrintingMethod:           safeGet(row, 8),
			ToolImageRIPSetName:      safeGet(row, 9),
			ToolImageRIPMirrored:     "",
			ToolImageRIPInvert:       "",
			ToolImageRIPOutputFormat: "",
			ToolImageRIPResolution:   "",
			ToolImageRIPPlateDGC:     "",
			ToolImageRIPPressDGC:     "",
			SizeYMM:                  safeGet(row, 14),
			SizeXMM:                  safeGet(row, 15),
			SizeYInch:                safeGet(row, 16),
			SizeXInch:                safeGet(row, 17),
		}

		fmt.Printf("%+v\n", data)
		err = toolimageLog(db, data)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("log inserted of toolimage:", data.Tool)
		}
		continue

		printingID, err := GetOrCreatePrintingMethod(db, data.PrintingMethod)
		if err != nil {
			fmt.Printf("Failed to get/create printing method for %v: %v\n", data.Tool, err)
			continue
		}

		sizeID, err := insertClientSize(
			db,
			1,
			printingID,
			data.SizeXMM,
			data.SizeYMM,
			data.SizeXInch,
			data.SizeYInch,
		)
		if err != nil {
			fmt.Printf("Failed to insert client size for %v: %v\n", data.Tool, err)
			continue
		}

		materialID, err := GetOrCreateMaterial(db, printingID, data.Material)

		id, err := insertToolImage(db, data, printingID, materialID, int(sizeID))

		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("toolimage id is inserted", id)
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
