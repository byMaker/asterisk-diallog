package database

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"regexp"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB            *gorm.DB
	STTColumnName string
	HasSTTColumn  bool
)

var validIdentifierRegex = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// ValidateIdentifier checks whether a SQL column identifier is safe to interpolate.
func ValidateIdentifier(name string) bool {
	return validIdentifierRegex.MatchString(name)
}

// InitSTTConfig resolves the configured STT column name and checks if it exists in the cdr table.
func InitSTTConfig() {
	col := os.Getenv("STT_COLUMN_NAME")
	if col == "" {
		col = os.Getenv("PUBLIC_STT_COLUMN_NAME")
	}
	if col == "" {
		col = "transcript"
	}

	if !ValidateIdentifier(col) {
		log.Printf("WARNING: Invalid STT column name %q; disabling STT support", col)
		STTColumnName = ""
		HasSTTColumn = false
		return
	}

	STTColumnName = col
	if DB != nil && !DB.DryRun {
		HasSTTColumn = DB.Migrator().HasColumn("cdr", STTColumnName)
		if HasSTTColumn {
			log.Printf("STT support enabled using column %q", STTColumnName)
		}
	} else {
		HasSTTColumn = false
	}
}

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

	var gormLogger logger.Interface
	if os.Getenv("DB_DEBUG") == "true" {
		gormLogger = logger.Default.LogMode(logger.Info)
	} else {
		gormLogger = logger.Default.LogMode(logger.Warn)
	}

	for i := 0; i < maxRetries; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: gormLogger,
		})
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
	InitSTTConfig()
}
