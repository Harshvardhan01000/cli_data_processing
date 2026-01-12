package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"regexp"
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
	// reader.Comma = '\t'
	// reader.FieldsPerRecord = -1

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
		insertData := RowData{
			Tool:                          safeGet(row, "U"),
			CreationDate:                  safeGet(row, "I"),
			Material:                      safeGet(row, "C"),
			PrintingMethod:                safeGet(row, "E"),
			ToolImageRIPSetName:           safeGet(row, "AC"),
			ToolImageRIPMirrored:          safeGet(row, "AE"),
			ToolImageRIPInvert:            safeGet(row, "AD"),
			ToolImageRIPOutputFormat:      safeGet(row, "AF"),
			ToolImageRIPResolution:        safeGet(row, "AG"),
			ToolImageRIPPlateDGC:          safeGet(row, "AI"),
			ToolImageRIPPressDGC:          safeGet(row, "AK"),
			ToolImageRIPPrintingCondition: safeGet(row, "AS"),
			SizeYMM:                       safeGet(row, "AM"),
			SizeXMM:                       safeGet(row, "AN"),
			SizeYInch:                     safeGet(row, "AP"),
			SizeXInch:                     safeGet(row, "AO"),
			Toolimage_T1:                  safeGet(row, "AQ"),
			Toolimage_T2:                  safeGet(row, "BB"),
			ColorUsage:                    safeGet(row, "AU"),
			ToolSize:                      safeGet(row, "AM"),
		}
		if insertData.ToolImageRIPPrintingCondition != "" && insertData.ToolImageRIPOutputFormat == "len" {
			insertData.ToolImageRIPOutputFormat = "lenx"
		}

		if insertData.Toolimage_T1 != "" {
			insertData.Toolimage_T1 = GetPressValue(insertData.Toolimage_T1)
		}

		if insertData.ToolImageRIPInvert == "positive" {
			insertData.ToolImageRIPInvert = "0"
		} else {
			insertData.ToolImageRIPInvert = "1"
		}

		if insertData.ToolImageRIPMirrored == "wrong" {
			insertData.ToolImageRIPMirrored = "1"
		} else {
			insertData.ToolImageRIPMirrored = "0"
		}

		fmt.Println("Scan completed for row:", rowNumber)
		printingID, err := GetOrCreatePrintingMethod(db, insertData.PrintingMethod)
		if err != nil {
			fmt.Printf("error getting printing method id %v", err)
		}
		materialID, err := GetOrCreateMaterial(db, printingID, insertData.Material)
		if err != nil {
			fmt.Printf("error getting material id %v", err)
			materialID = 0
		}

		sizeID, err := findSize(db, printingID, insertData.SizeYInch)
		if err != nil {
			fmt.Printf("error getting size id %v", err)
			sizeID = 0
		}
		toolID, err := insertToolImage(db, insertData, printingID, materialID, int(sizeID))
		if err != nil {
			fmt.Printf("error getting toolID id %v", err)
		}
		err = toolimageLog(db, insertData.CreationDate, toolID)
		if err != nil {
			fmt.Printf("error getting log id %v", err)
		} else {

			fmt.Printf("%d inserted with flying colours", toolID)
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

func GetPressValue(input string) string {
	re := regexp.MustCompile(`Press:([^|]+)`)
	match := re.FindStringSubmatch(input)

	if len(match) > 1 {
		return match[1]
	}
	return ""
}
