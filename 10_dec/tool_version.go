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

	for {
		row, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return fmt.Errorf("error reading CSV row %d: %w", rowNumber, err)
		}

		insertRow := VersionData{
			Tool:         safeGet(row, "B"),
			Version:      safeGet(row, "D"),
			CreationDate: safeGet(row, "E"),
		}
		toolID, err := getToolImageId(db, insertRow.Tool)
		if err != nil {
			fmt.Printf("error getting toolimage id %v\n", err)
			continue
		}
		Tool_version, err := createToolVersion(db, insertRow, 34, toolID)
		if err != nil {
			fmt.Printf("error getting log id %v\n", err)
		} else {

			fmt.Printf("%s inserted with flying colours id : %d\n", insertRow.Tool, Tool_version)
		}
	}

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

	if i < 0 || i >= len(row) {
		return ""
	}

	// ---- SANITIZE VALUE ----
	val := strings.TrimSpace(row[i])
	val = strings.ReplaceAll(val, "\u00A0", "")

	if val == "NULL" {
		return ""
	}

	return val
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
