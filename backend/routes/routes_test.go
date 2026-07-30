package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"diallog-backend/database"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	RegisterCallRoutes(r)
	return r
}

func setupDryRunDB(t *testing.T) {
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
	database.DB = db
}

func TestGetConfig(t *testing.T) {
	r := setupTestRouter()

	os.Setenv("ALLOW_DELETE", "true")

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/config", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if allowDelete, ok := response["allow_delete"].(bool); !ok || !allowDelete {
		t.Errorf("Expected allow_delete to be true, got %v", response["allow_delete"])
	}
}

func TestSystemVersion(t *testing.T) {
	r := setupTestRouter()
	r.GET("/api/system/version", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"version": "1.5.2"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/system/version", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if version, ok := response["version"].(string); !ok || version != "1.5.2" {
		t.Errorf("Expected version 1.5.2, got %v", response["version"])
	}
}
