package database

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	if user == "" || dbName == "" {
		log.Println("WARNING: DB_USER or DB_NAME environment variables are missing! Database connection will likely fail.")
	}

	if host == "" {
		host = "mysql" // Default compose service name
	}
	if port == "" {
		port = "3306"
	}

	loc := os.Getenv("ASTERISK_CDR_TIMEZONE")
	if loc == "" {
		loc = "UTC"
	}
	loc = url.QueryEscape(loc)

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=%s", user, password, host, port, dbName, loc)
	
	var db *gorm.DB
	var err error
	maxRetries := 10

	for i := 0; i < maxRetries; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Failed to connect to database (attempt %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Could not connect to database after %d attempts", maxRetries)
	}

	log.Println("Successfully connected to the database")
	DB = db
}
