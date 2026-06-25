package routes

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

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

	limitStr := c.Query("limit")
	pageStr := c.Query("page")

	limit := 100
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
		limit = l
	}
	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var summary struct {
		AnsweredCount int64 `json:"answered_count"`
		NoAnswerCount int64 `json:"no_answer_count"`
		BusyCount     int64 `json:"busy_count"`
		FailedCount   int64 `json:"failed_count"`
		TotalTalkTime int64 `json:"total_talk_time"`
	}

	if err := buildFilterQuery(c).Select(`
		COALESCE(SUM(CASE WHEN disposition = 'ANSWERED' THEN 1 ELSE 0 END), 0) as answered_count,
		COALESCE(SUM(CASE WHEN disposition = 'NO ANSWER' THEN 1 ELSE 0 END), 0) as no_answer_count,
		COALESCE(SUM(CASE WHEN disposition = 'BUSY' THEN 1 ELSE 0 END), 0) as busy_count,
		COALESCE(SUM(CASE WHEN disposition = 'FAILED' THEN 1 ELSE 0 END), 0) as failed_count,
		COALESCE(SUM(billsec), 0) as total_talk_time
	`).Scan(&summary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	offset := (page - 1) * limit
	if err := query.Order("calldate desc").Offset(offset).Limit(limit).Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    calls,
		"total":   total,
		"page":    page,
		"limit":   limit,
		"summary": summary,
	})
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
