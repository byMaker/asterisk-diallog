package routes

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterCallRoutes(r *gin.Engine) {
	api := r.Group("/api")
	
	api.GET("/calls", GetCalls)
	api.PUT("/calls/:id/comment", UpdateComment)
	api.GET("/audio/:filename", ServeAudio)
	
	api.GET("/reports/stats", GetStats)
	api.GET("/reports/csv", ExportCSV)
}

func buildFilterQuery(c *gin.Context) *gorm.DB {
	query := database.DB.Model(&models.CDR{})

	if src := c.Query("src"); src != "" {
		query = query.Where("src LIKE ?", "%"+src+"%")
	}
	if dst := c.Query("dst"); dst != "" {
		query = query.Where("dst LIKE ?", "%"+dst+"%")
	}
	if disposition := c.Query("disposition"); disposition != "" {
		query = query.Where("disposition = ?", disposition)
	}
	if dateFrom := c.Query("date_from"); dateFrom != "" {
		query = query.Where("calldate >= ?", dateFrom)
	}
	if dateTo := c.Query("date_to"); dateTo != "" {
		query = query.Where("calldate <= ?", dateTo)
	}
	return query
}

func GetCalls(c *gin.Context) {
	var calls []models.CDR
	query := buildFilterQuery(c)

	if err := query.Order("calldate desc").Limit(100).Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, calls)
}

func UpdateComment(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Comment string `json:"comment"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Model(&models.CDR{}).Where("id = ?", id).Update("comment", input.Comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comment updated"})
}

func ServeAudio(c *gin.Context) {
	filename := c.Param("filename")
	if filename == "none" || filename == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "No audio file for this call"})
		return
	}

	monitorDir := os.Getenv("MONITOR_DIR")
	if monitorDir == "" {
		monitorDir = "/var/spool/asterisk/monitor"
	}

	filePath := filepath.Join(monitorDir, filename)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Audio file not found on server"})
		return
	}

	c.File(filePath)
}
