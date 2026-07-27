package routes

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterCallRoutes(r *gin.Engine) {
	api := r.Group("/api")
	
	api.GET("/calls", GetCalls)
	api.PUT("/calls/:id/comment", UpdateComment)
	api.GET("/audio/:filename", ServeAudio)
	api.HEAD("/audio/:filename", ServeAudio)
	
	api.DELETE("/calls/:id", DeleteCall)
	api.GET("/config", GetConfig)
	
	api.GET("/reports/stats", GetStats)
	api.GET("/reports/csv", ExportCSV)
	
	api.GET("/system/db-stats", GetDBStats)
}

func GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"allow_delete": os.Getenv("ALLOW_DELETE") == "true",
	})
}

func DeleteCall(c *gin.Context) {
	if os.Getenv("ALLOW_DELETE") != "true" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Delete not allowed"})
		return
	}

	id := c.Param("id")
	deleteFile := c.Query("delete_file") == "true"

	var call models.CDR
	if err := database.DB.First(&call, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	var fileDeleteErr error
	if call.Filename != "" && call.Filename != "none" {
		monitorDir := os.Getenv("MONITOR_DIR")
		if monitorDir == "" {
			monitorDir = "/var/spool/asterisk/monitor"
		}
		filePath := filepath.Join(monitorDir, call.Filename)
		
		forceDeleteTiny := false
		if info, err := os.Stat(filePath); err == nil {
			minSizeStr := os.Getenv("MIN_AUDIO_SIZE_BYTES")
			if minSizeStr != "" {
				if minSize, err := strconv.ParseInt(minSizeStr, 10, 64); err == nil {
					if info.Size() < minSize {
						forceDeleteTiny = true
					}
				}
			}
		}

		if deleteFile || forceDeleteTiny {
			fileDeleteErr = os.Remove(filePath)
		}
	}

	if err := database.DB.Delete(&models.CDR{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := gin.H{"message": "Record deleted"}
	if fileDeleteErr != nil {
		if os.IsNotExist(fileDeleteErr) {
			response["warning"] = "file not found, but record deleted"
		} else if os.IsPermission(fileDeleteErr) {
			response["warning"] = "no permission to delete audio file, but record deleted"
		} else {
			response["warning"] = "failed to delete audio file, but record deleted"
		}
	}

	c.JSON(http.StatusOK, response)
}

func getPatternCondition(field string, input string) (string, interface{}) {
	if strings.Contains(input, "*") || strings.Contains(input, "?") {
		pattern := strings.ReplaceAll(input, "*", "%")
		pattern = strings.ReplaceAll(pattern, "?", "_")
		return field + " LIKE ?", pattern
	}
	return field + " = ?", input
}

func buildFilterQuery(c *gin.Context) *gorm.DB {
	query := database.DB.Model(&models.CDR{})

	src := c.Query("src")
	dst := c.Query("dst")
	srcDstOp := c.Query("src_dst_op")

	if src != "" && dst != "" && srcDstOp == "or" {
		srcSQL, srcArg := getPatternCondition("src", src)
		dstSQL, dstArg := getPatternCondition("dst", dst)
		query = query.Where(database.DB.Where(srcSQL, srcArg).Or(dstSQL, dstArg))
	} else {
		if src != "" {
			sql, arg := getPatternCondition("src", src)
			query = query.Where(sql, arg)
		}
		if dst != "" {
			sql, arg := getPatternCondition("dst", dst)
			query = query.Where(sql, arg)
		}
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
	if search := c.Query("search"); search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("dcontext LIKE ? OR lastapp LIKE ? OR channel LIKE ? OR dstchannel LIKE ? OR remoteip LIKE ?", 
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm)
	}
	
	if hideDuplicates := c.Query("hide_duplicates"); hideDuplicates == "true" {
		query = query.Where("NOT (disposition = 'NO ANSWER' AND EXISTS (SELECT 1 FROM cdr c2 WHERE c2.uniqueid = cdr.uniqueid AND c2.id != cdr.id AND c2.disposition IN ('ANSWERED', 'NORMAL_CLEARING', 'NORMAL_UNSPECIFIED')))")
	}
	
	if globalDateFrom := c.Query("global_date_from"); globalDateFrom != "" {
		query = query.Where("calldate >= ?", globalDateFrom)
	}
	
	return query
}

func GetDBStats(c *gin.Context) {
	var stats struct {
		TotalRecords    int64      `json:"total_records"`
		FilteredRecords *int64     `json:"filtered_records,omitempty"`
		FirstRecord     *time.Time `json:"first_record"`
		LastRecord      *time.Time `json:"last_record"`
		AudioRecords    int64      `json:"audio_records"`
		TotalTalkTime   int64      `json:"total_talk_time"`
	}

	if err := database.DB.Model(&models.CDR{}).Select("COUNT(id) as total_records, MIN(calldate) as first_record, MAX(calldate) as last_record, SUM(CASE WHEN filename != '' AND filename != 'none' THEN 1 ELSE 0 END) as audio_records, SUM(billsec) as total_talk_time").Scan(&stats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	if globalDateFrom := c.Query("global_date_from"); globalDateFrom != "" {
		var filteredCount int64
		database.DB.Model(&models.CDR{}).Where("calldate >= ?", globalDateFrom).Count(&filteredCount)
		stats.FilteredRecords = &filteredCount
	}

	c.JSON(http.StatusOK, stats)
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

	sortBy := c.DefaultQuery("sort_by", "calldate")
	sortDir := c.DefaultQuery("sort_dir", "desc")

	allowedSortColumns := map[string]bool{
		"calldate":    true,
		"disposition": true,
		"src":         true,
		"dst":         true,
		"dcontext":    true,
		"duration":    true,
		"billsec":     true,
		"lastapp":     true,
		"channel":     true,
		"dstchannel":  true,
		"remoteip":    true,
	}
	if !allowedSortColumns[sortBy] {
		sortBy = "calldate"
	}
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}

	orderClause := sortBy + " " + sortDir

	offset := (page - 1) * limit
	if err := query.Order(orderClause).Offset(offset).Limit(limit).Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	monitorDir := os.Getenv("MONITOR_DIR")
	if monitorDir == "" {
		monitorDir = "/var/spool/asterisk/monitor"
	}
	minSizeStr := os.Getenv("MIN_AUDIO_SIZE_BYTES")
	var minSize int64 = 0
	if minSizeStr != "" {
		minSize, _ = strconv.ParseInt(minSizeStr, 10, 64)
	}

	for i := range calls {
		if calls[i].Filename != "" && calls[i].Filename != "none" {
			// Strip any existing audio extension from the filename just in case it mismatches
			baseFilename := strings.TrimSuffix(calls[i].Filename, ".wav")
			baseFilename = strings.TrimSuffix(baseFilename, ".mp3")
			
			filePath := filepath.Join(monitorDir, calls[i].Filename)
			info, err := os.Stat(filePath)
			
			// If not found with exact db name, try guessing the correct extension
			if os.IsNotExist(err) {
				basePath := filepath.Join(monitorDir, baseFilename)
				if infoWav, errWav := os.Stat(basePath + ".wav"); errWav == nil {
					calls[i].Filename = baseFilename + ".wav"
					info = infoWav
					err = nil
				} else if infoMp3, errMp3 := os.Stat(basePath + ".mp3"); errMp3 == nil {
					calls[i].Filename = baseFilename + ".mp3"
					info = infoMp3
					err = nil
				}
			}

			if os.IsNotExist(err) || (err == nil && info.Size() < minSize) {
				calls[i].Filename = ""
			}
		}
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

	// Strip any existing extension to handle mismatches
	baseFilename := strings.TrimSuffix(filename, ".wav")
	baseFilename = strings.TrimSuffix(baseFilename, ".mp3")
	
	filePath := filepath.Join(monitorDir, filename)

	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		basePath := filepath.Join(monitorDir, baseFilename)
		if infoWav, errWav := os.Stat(basePath + ".wav"); errWav == nil {
			filePath = basePath + ".wav"
			filename = baseFilename + ".wav"
			info = infoWav
			err = nil
		} else if infoMp3, errMp3 := os.Stat(basePath + ".mp3"); errMp3 == nil {
			filePath = basePath + ".mp3"
			filename = baseFilename + ".mp3"
			info = infoMp3
			err = nil
		}
	}

	if os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Audio file not found on server"})
		return
	}

	minSizeStr := os.Getenv("MIN_AUDIO_SIZE_BYTES")
	if minSizeStr != "" {
		if minSize, err := strconv.ParseInt(minSizeStr, 10, 64); err == nil {
			if info.Size() < minSize {
				c.JSON(http.StatusNotFound, gin.H{"error": "Audio file too small"})
				return
			}
		}
	}

	if c.Query("download") == "true" {
		c.Writer.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	}

	c.File(filePath)
}
