package main

import (
	"database/sql"
	"log"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:admin@tcp(127.0.0.1:3306)/new_to_import_tt4t"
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
		"/home", "harshvardhan", "Documents", "CCLHOL", "CCLHOL", "CCLHOL Production orders assigned tool images.csv",
	)
	ReadCSVData(db, excelPath)
}
