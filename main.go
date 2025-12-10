package main

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := "root:admin@tcp(127.0.0.1:3306)/10_dec_2025_tt4t"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("❌ Failed to open DB:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("❌ Ping failed:", err)
	}
	log.Println("✅ Successfully connected to the remote MySQL database!")

	exePath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	exeDir := filepath.Dir(exePath)

	// Build path to CSV in that directory
	excelPath := filepath.Join(exeDir, "toolimage.csv")
	ReadCSVData(db, excelPath)
}
