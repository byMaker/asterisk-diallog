package main

import (
	"testing"
)

func TestAppVersion(t *testing.T) {
	if AppVersion == "" {
		t.Error("AppVersion should not be empty")
	}

	expected := "1.5.1"
	if AppVersion != expected {
		t.Errorf("Expected version %s, but got %s", expected, AppVersion)
	}
}
