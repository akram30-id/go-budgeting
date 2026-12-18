package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectPostgres() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ Tidak bisa load .env, pastikan file ada di root project")
	}

	dbUser := os.Getenv("PG_USER")
	dbPass := os.Getenv("PG_PASS")
	dbHost := os.Getenv("PG_HOST")
	dbPort := os.Getenv("PG_PORT")
	dbName := os.Getenv("PG_NAME")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=require TimeZone=Asia/Jakarta search_path=public default_query_exec_mode=simple_protocol",
		dbHost,
		dbUser,
		dbPass,
		dbName,
		dbPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ gagal connect PostgreSQL:", err)
	}

	DB = db

	fmt.Println("✅ PostgreSQL connected")
}
