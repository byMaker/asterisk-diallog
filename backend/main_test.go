package main

import (
	"testing"
)

func TestAppVersion(t *testing.T) {
	if AppVersion == "" {
		t.Error("AppVersion should not be empty")
	}

	expected := "1.7.2"
	if AppVersion != expected {
		t.Errorf("Expected version %s, but got %s", expected, AppVersion)
	}
}
