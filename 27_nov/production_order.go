package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type RowData struct {
	Tool                          string
	CreationDate                  string
	Material                      string
	PrintingMethod                string
	ToolImageRIPSetName           string
	ToolImageRIPMirrored          string
	ToolImageRIPInvert            string
	ToolImageRIPOutputFormat      string
	ToolImageRIPResolution        string
	ToolImageRIPPlateDGC          string
	ToolImageRIPPressDGC          string
	SizeYMM                       string
	SizeXMM                       string
	SizeYInch                     string
	SizeXInch                     string
	Toolimage_T1                  string
	Toolimage_T2                  string
	Toolimage_T3                  string
	ToolSize                      string
	ColorUsage                    string
	ToolImageRIPPrintingCondition string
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

type UpdateSheet struct {
	new string
	old string
}

func ReadCSVData(db *sql.DB, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	rowNumber := 1
	// var errorRows [][]string

	for {
		row, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return fmt.Errorf("error reading CSV row %d: %w", rowNumber, err)
		}
		Id := safeGet(row, "A")
		productionOrderID := safeGet(row, "B")
		creationDateStr := safeGet(row, "D")
		statusRaw := safeGet(row, "E")
		operatorName := safeGet(row, "F")
		pressDateStr := safeGet(row, "I")
		toolReadyDateStr := safeGet(row, "J")
		pressName := safeGet(row, "L")
		sheet := safeGet(row, "M")
		runningMeter := safeGet(row, "K")

		// fmt.Printf(`
		// 	Id:                 %s
		// 	Production Order ID:%s
		// 	Creation Date:      %s
		// 	Status:             %s
		// 	Operator Name:      %s
		// 	Press Date:         %s
		// 	Tool Ready Date:    %s
		// 	Press Name:         %s
		// 	Sheet:              %s
		// 	Running Meter:      %s
		// 	`,
		// 	Id,
		// 	productionOrderID,
		// 	creationDateStr,
		// 	statusRaw,
		// 	operatorName,
		// 	pressDateStr,
		// 	toolReadyDateStr,
		// 	pressName,
		// 	sheet,
		// 	runningMeter,
		// )
		// break
		sheetID, err := getSheetID(db, sheet)

		if err != nil {
			fmt.Printf("erro getting sheet %v\n", err)
		}
		err = insertProductionOrder(
			db,
			Id,
			productionOrderID,
			creationDateStr,
			statusRaw,
			operatorName,
			pressDateStr,
			toolReadyDateStr,
			pressName,
			sheetID,
			runningMeter,
		)

		if err != nil {
			// errorRows = append(errorRows, append(row, fmt.Sprintf("erro getting sheet_tool record %v", err)))
			fmt.Printf("error getting log id %v\n", err)
			continue
		} else {
			fmt.Printf("%s updated with flying colours id : %d\n", productionOrderID, Id)
		}
	}

	// if len(errorRows) > 0 {
	// 	err = writeErrorCSV("errors.csv", errorRows)
	// 	if err != nil {
	// 		return fmt.Errorf("failed writing error CSV: %w", err)
	// 	}
	// 	fmt.Printf("Errors written to errors.csv (%d rows)\n", len(errorRows))
	// }

	return nil
}

func safeGet(row []string, idx interface{}) string {
	var i int

	switch v := idx.(type) {
	case int:
		i = v

	case string:
		i = colToIndex(v)

	case byte:
		if v >= 'A' && v <= 'Z' {
			i = int(v - 'A')
		} else if v >= 'a' && v <= 'z' {
			i = int(v - 'a')
		} else {
			return ""
		}

	default:
		return ""
	}

	if i >= 0 && i < len(row) {
		return row[i]
	}
	return ""
}

func colToIndex(s string) int {
	s = strings.ToUpper(s)
	result := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 'A' || c > 'Z' {
			return -1
		}
		result = result*26 + int(c-'A'+1)
	}
	return result - 1
}

func writeErrorCSV(outputPath string, rows [][]string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	writer.Write([]string{"Original Col A", "B", "C", "D", "Error Message"})

	// Write error rows
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}
