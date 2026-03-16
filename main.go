package main

import (
	"database/sql"
	"log"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:admin@tcp(127.0.0.1:3306)/tt4t"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("❌ Failed to open DB:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("❌ Ping failed:", err)
	}
	log.Println("✅ Successfully connected to the remote MySQL database!")

	excelPath := filepath.Join(
		"/var", "www", "html",
		"12_jan_import",
		"00 ToolImages_ConnectedWithSheet_FiltredECS v1.csv",
	)
	ReadCSVData(db, excelPath)
}

// "07 ToolVersionHistory_filteredECS v1.csv",
// "06 ProductionOrder_ToolVersions_FilteredECS_only POs with assigned tools_v1.csv",
// "05 ProductionOrder_ToolImages_ FilteredECS_v1.csv",
// "04 ProductionOrder_FilteredECS_v1.csv",
// "03 Sheets_ConnectedWithToolImages_FilteredECS v2.csv",
// "01 Sheets_ConnectedWithToolImages_FilteredECS v2.csv",
// "02 ToolVersion_FilteredECS_v1.csv",
// "02 ToolVersion_Dies_v1.csv",
// "00 ToolImages_Dies v1.csv",
// "00 ToolImages_ConnectedWithSheet_FiltredECS v1.csv",
// "01 Sheets_ConnectedWithToolImages_FilteredECS v2.csv",
