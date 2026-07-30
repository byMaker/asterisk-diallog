package services

import (
	"testing"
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
