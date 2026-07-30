package services

import (
	"testing"

	"diallog-backend/database"
	"diallog-backend/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestGetPatternCondition(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectedSQL    string
		expectedPattern string
	}{
		{
			name:           "Exact match (no wildcards)",
			input:          "1234",
			expectedSQL:    "src = ?",
			expectedPattern: "1234",
		},
		{
			name:           "Prefix match with asterisk",
			input:          "123*",
			expectedSQL:    "src LIKE ?",
			expectedPattern: "123%",
		},
		{
			name:           "Suffix match with asterisk",
			input:          "*123",
			expectedSQL:    "src LIKE ?",
			expectedPattern: "%123",
		},
		{
			name:           "Match with question mark",
			input:          "12?4",
			expectedSQL:    "src LIKE ?",
			expectedPattern: "12_4",
		},
		{
			name:           "Match with multiple wildcards",
			input:          "*12?4*",
			expectedSQL:    "src LIKE ?",
			expectedPattern: "%12_4%",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sql, pattern := getPatternCondition("src", tt.input)

			if sql != tt.expectedSQL {
				t.Errorf("Expected SQL: %s, got: %s", tt.expectedSQL, sql)
			}

			// getPatternCondition returns an interface{}, so we cast to string for testing
			patternStr, ok := pattern.(string)
			if !ok {
				t.Errorf("Expected pattern to be string, got %T", pattern)
			} else if patternStr != tt.expectedPattern {
				t.Errorf("Expected pattern: %s, got: %s", tt.expectedPattern, patternStr)
			}
		})
	}
}

func TestBuildFilterQuery(t *testing.T) {
	// Setup a DryRun DB to safely test SQL generation without a real connection
	dialector := mysql.New(mysql.Config{
		DSN: "asterisk:asterisk@tcp(mysql:3306)/ats?charset=utf8mb4&parseTime=True&loc=Local",
		SkipInitializeWithVersion: true,
	})
	db, err := gorm.Open(dialector, &gorm.Config{
		DryRun: true,
	})
	if err != nil {
		t.Fatalf("Failed to initialize dry run db: %v", err)
	}

	// Override global DB temporarily
	originalDB := database.DB
	database.DB = db
	defer func() { database.DB = originalDB }()

	tests := []struct {
		name          string
		params        CallFilterParams
		expectedSQL   string
		expectedArgs  int
	}{
		{
			name: "No filters",
			params: CallFilterParams{},
			expectedSQL: "SELECT * FROM `cdr`",
			expectedArgs: 0,
		},
		{
			name: "Src and Dst with AND",
			params: CallFilterParams{Src: "100", Dst: "200"},
			expectedSQL: "SELECT * FROM `cdr` WHERE src = ? AND dst = ?",
			expectedArgs: 2,
		},
		{
			name: "Src and Dst with OR",
			params: CallFilterParams{Src: "100", Dst: "200", SrcDstOp: "or"},
			expectedSQL: "SELECT * FROM `cdr` WHERE src = ? OR dst = ?",
			expectedArgs: 2,
		},
		{
			name: "Wildcards and Disposition",
			params: CallFilterParams{Src: "10*", Disposition: "ANSWERED"},
			expectedSQL: "SELECT * FROM `cdr` WHERE src LIKE ? AND disposition = ?",
			expectedArgs: 2,
		},
		{
			name: "Hide Duplicates",
			params: CallFilterParams{HideDuplicates: true},
			expectedSQL: "SELECT * FROM `cdr` WHERE NOT (disposition = 'NO ANSWER' AND EXISTS (SELECT 1 FROM cdr c2 WHERE c2.uniqueid = cdr.uniqueid AND c2.id != cdr.id AND c2.disposition IN ('ANSWERED', 'NORMAL_CLEARING', 'NORMAL_UNSPECIFIED')))",
			expectedArgs: 0,
		},
		{
			name: "Global Date From",
			params: CallFilterParams{GlobalDateFrom: "2023-01-01"},
			expectedSQL: "SELECT * FROM `cdr` WHERE calldate >= ?",
			expectedArgs: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := BuildFilterQuery(tt.params)
			// Execute a dummy Find to generate the SQL
			stmt := query.Find(&[]models.CDR{}).Statement

			// Validate generated SQL (strip backticks if needed, but MySQL dialect uses them)
			if stmt.SQL.String() != tt.expectedSQL {
				t.Errorf("Expected SQL:\n%s\nGot:\n%s", tt.expectedSQL, stmt.SQL.String())
			}

			if len(stmt.Vars) != tt.expectedArgs {
				t.Errorf("Expected %d args, got %d", tt.expectedArgs, len(stmt.Vars))
			}
		})
	}
}
