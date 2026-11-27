package routes

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"diallog-backend/services"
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
	api.GET("/calls/legs/:linkedid", GetCallLegs)
	api.PUT("/calls/:id/comment", UpdateComment)
	api.GET("/audio/*filepath", ServeAudio)
	api.HEAD("/audio/*filepath", ServeAudio)
	
	api.DELETE("/calls/:id", DeleteCall)
	api.GET("/config", GetConfig)
	
	api.GET("/reports/stats", GetStats)
	api.GET("/reports/csv", ExportCSV)
	
	api.GET("/system/db-stats", GetDBStats)
}

func GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"allow_delete":  os.Getenv("ALLOW_DELETE") == "true",
		"stt_available": database.HasSTTColumn,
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
		
		baseFilename := strings.TrimSuffix(call.Filename, filepath.Ext(call.Filename))
		relPath, info, err := FindAudioFile(monitorDir, baseFilename, call.Calldate)

		if err == nil {
			filePath := filepath.Join(monitorDir, relPath)
			forceDeleteTiny := false
			
			minSizeStr := os.Getenv("MIN_AUDIO_SIZE_BYTES")
			if minSizeStr != "" {
				if minSize, err := strconv.ParseInt(minSizeStr, 10, 64); err == nil {
					if info.Size() < minSize {
						forceDeleteTiny = true
					}
				}
			}

			if deleteFile || forceDeleteTiny {
				fileDeleteErr = os.Remove(filePath)
			}
		}
	}

	if err := database.DB.Delete(&models.CDR{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := gin.H{"message": "Record deleted"}
	if fileDeleteErr != nil {
		if os.IsNotExist(fileDeleteErr) {
			response["warning_code"] = "err_file_not_found"
		} else if os.IsPermission(fileDeleteErr) {
			response["warning_code"] = "err_no_permission"
		} else {
			response["warning_code"] = "err_delete_failed"
		}
	}

	c.JSON(http.StatusOK, response)
}

// Removed local buildFilterQuery and getPatternCondition

func GetDBStats(c *gin.Context) {
	var stats struct {
		TotalRecords    int64      `json:"total_records"`
		TotalCalls      int64      `json:"total_calls"`
		FilteredRecords *int64     `json:"filtered_records,omitempty"`
		FirstRecord     *time.Time `json:"first_record"`
		LastRecord      *time.Time `json:"last_record"`
		AudioRecords    int64      `json:"audio_records"`
		TotalTalkTime   int64      `json:"total_talk_time"`
	}

	if err := database.DB.Model(&models.CDR{}).Select("COUNT(id) as total_records, MIN(calldate) as first_record, MAX(calldate) as last_record, SUM(CASE WHEN filename != '' AND filename != 'none' THEN 1 ELSE 0 END) as audio_records").Scan(&stats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var agg struct {
		TotalCalls    int64 `json:"total_calls"`
		TotalTalkTime int64 `json:"total_talk_time"`
	}
	query := `
		SELECT 
			COUNT(*) as total_calls, 
			SUM(max_billsec) as total_talk_time 
		FROM (
			SELECT 
				MAX(billsec) as max_billsec 
			FROM cdr 
			GROUP BY CASE WHEN linkedid != '' THEN linkedid ELSE CAST(id AS CHAR) END
		) as sub
	`
	database.DB.Raw(query).Scan(&agg)
	stats.TotalCalls = agg.TotalCalls
	stats.TotalTalkTime = agg.TotalTalkTime
	
	if globalDateFrom := c.Query("global_date_from"); globalDateFrom != "" {
		var filteredCount int64
		database.DB.Model(&models.CDR{}).Where("calldate >= ?", globalDateFrom).Count(&filteredCount)
		stats.FilteredRecords = &filteredCount
	}

	c.JSON(http.StatusOK, stats)
}

func GetCalls(c *gin.Context) {
	var calls []models.CDR
	
	params := services.CallFilterParams{
		Src:            c.Query("src"),
		Dst:            c.Query("dst"),
		SrcDstOp:       c.Query("src_dst_op"),
		Disposition:    c.Query("disposition"),
		Search:         c.Query("search"),
		DateFrom:       c.Query("date_from"),
		DateTo:         c.Query("date_to"),
		HideDuplicates: c.Query("hide_duplicates") == "true",
		GlobalDateFrom: c.Query("global_date_from"),
		Timezone:       c.Query("tz"),
		GroupByLinkedid: c.Query("group_by_linkedid") == "true",
	}

	sttEnabled := c.Query("stt_enabled") == "true" && database.HasSTTColumn && database.ValidateIdentifier(database.STTColumnName)
	sttColumn := database.STTColumnName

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
	if params.GroupByLinkedid {
		if err := services.BuildFilterQuery(params).Select("COUNT(DISTINCT IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid))").Scan(&total).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		if err := services.BuildFilterQuery(params).Count(&total).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	var summary struct {
		AnsweredCount   int64 `json:"answered_count"`
		AutoAnswerCount int64 `json:"auto_answer_count"`
		NoAnswerCount   int64 `json:"no_answer_count"`
		BusyCount       int64 `json:"busy_count"`
		FailedCount     int64 `json:"failed_count"`
		TotalTalkTime   int64 `json:"total_talk_time"`
	}

	if params.GroupByLinkedid {
		matchingGroupsQuery := services.BuildFilterQuery(params).Select("IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid)")
		
		subQuery := database.DB.Model(&models.CDR{}).
			Where("IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid) IN (?)", matchingGroupsQuery).
			Select(`
			SUM(CASE 
				WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN billsec 
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN billsec 
				ELSE 0 
			END) as total_billsec,
			CASE 
				WHEN SUM(CASE WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN 1 ELSE 0 END) > 0 THEN 'ANSWERED'
				WHEN SUM(CASE WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN 1 ELSE 0 END) > 0 THEN 'AUTOANSWER'
				WHEN SUM(CASE WHEN disposition = 'BUSY' THEN 1 ELSE 0 END) > 0 THEN 'BUSY'
				WHEN SUM(CASE WHEN disposition = 'FAILED' THEN 1 ELSE 0 END) > 0 THEN 'FAILED'
				ELSE 'NO ANSWER'
			END as final_disp
		`).Group("IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid)")

		if err := database.DB.Table("(?) as grouped_cdr", subQuery).Select(`
			COALESCE(SUM(CASE WHEN final_disp = 'ANSWERED' THEN 1 ELSE 0 END), 0) as answered_count,
			COALESCE(SUM(CASE WHEN final_disp = 'AUTOANSWER' THEN 1 ELSE 0 END), 0) as auto_answer_count,
			COALESCE(SUM(CASE WHEN final_disp = 'NO ANSWER' THEN 1 ELSE 0 END), 0) as no_answer_count,
			COALESCE(SUM(CASE WHEN final_disp = 'BUSY' THEN 1 ELSE 0 END), 0) as busy_count,
			COALESCE(SUM(CASE WHEN final_disp = 'FAILED' THEN 1 ELSE 0 END), 0) as failed_count,
			COALESCE(SUM(total_billsec), 0) as total_talk_time
		`).Scan(&summary).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		if err := services.BuildFilterQuery(params).Select(`
			COALESCE(SUM(CASE WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN 1 ELSE 0 END), 0) as answered_count,
			COALESCE(SUM(CASE WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN 1 ELSE 0 END), 0) as auto_answer_count,
			COALESCE(SUM(CASE WHEN disposition = 'BUSY' THEN 1 ELSE 0 END), 0) as busy_count,
			COALESCE(SUM(CASE WHEN disposition = 'FAILED' THEN 1 ELSE 0 END), 0) as failed_count,
			COALESCE(SUM(CASE WHEN disposition = 'NO ANSWER' OR (disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) IN ('hangup', 'queue', 'appqueue')) THEN 1 ELSE 0 END), 0) as no_answer_count,
			COALESCE(SUM(CASE 
				WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN billsec 
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN billsec 
				ELSE 0 
			END), 0) as total_talk_time
		`).Scan(&summary).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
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
	
	var query *gorm.DB
	if params.GroupByLinkedid {
		subQuery := services.BuildFilterQuery(params).Select("IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid)")
		query = database.DB.Model(&models.CDR{}).Where("IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid) IN (?)", subQuery)
		
		aggSelect := `MIN(id) as id,
			linkedid,
			MIN(calldate) as calldate,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(src, '') ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) as src,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(dst, '') ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) as dst,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(dcontext, '') ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) as dcontext,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(channel, '') ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) as channel,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(dstchannel, '') ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) as dstchannel,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(lastapp, '') ORDER BY calldate DESC, id DESC SEPARATOR '|'), '|', 1) as lastapp,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(remoteip, '') ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) as remoteip,
			(CAST(SUBSTRING_INDEX(GROUP_CONCAT(duration - billsec ORDER BY calldate ASC, id ASC SEPARATOR '|'), '|', 1) AS SIGNED) + MAX(billsec)) as duration,
			SUM(CASE 
				WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN billsec 
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN billsec 
				ELSE 0 
			END) as billsec,
			GROUP_CONCAT(disposition ORDER BY calldate ASC SEPARATOR ' -> ') as disposition,
			COUNT(id) as legs_count,
			COUNT(DISTINCT NULLIF(dst, '')) as unique_dst_count,
			COUNT(DISTINCT NULLIF(NULLIF(filename, ''), 'none')) as recordings_count,
			CASE 
				WHEN SUM(CASE WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN 1 ELSE 0 END) > 0 THEN 'ANSWERED'
				WHEN SUM(CASE WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN 1 ELSE 0 END) > 0 THEN 'AUTOANSWER'
				WHEN SUM(CASE WHEN disposition = 'BUSY' THEN 1 ELSE 0 END) > 0 THEN 'BUSY'
				WHEN SUM(CASE WHEN disposition = 'FAILED' THEN 1 ELSE 0 END) > 0 THEN 'FAILED'
				ELSE 'NO ANSWER'
			END as business_status,
			SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(userfield, '') ORDER BY calldate DESC, id DESC SEPARATOR '|'), '|', 1) as userfield,
			SUBSTRING_INDEX(GROUP_CONCAT(filename ORDER BY CASE WHEN filename != '' AND filename != 'none' THEN 0 ELSE 1 END, calldate ASC SEPARATOR '|'), '|', 1) as filename`
		
		if sttEnabled {
			aggSelect += ", SUBSTRING_INDEX(GROUP_CONCAT(NULLIF(`" + sttColumn + "`, '') ORDER BY calldate DESC, id DESC SEPARATOR '|'), '|', 1) as transcript"
		}

		if err := query.Select(aggSelect).Group("IF(linkedid = '' OR linkedid IS NULL, CAST(id AS CHAR), linkedid)").Order(orderClause).Offset(offset).Limit(limit).Find(&calls).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		selectClause := `cdr.*, CASE 
				WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN 'ANSWERED'
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN 'AUTOANSWER'
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) IN ('hangup', 'queue', 'appqueue') THEN 'NO ANSWER'
				ELSE disposition 
			END as business_status`
		
		if sttEnabled {
			selectClause += ", `" + sttColumn + "` as transcript"
		}

		query = services.BuildFilterQuery(params).Select(selectClause)
		if err := query.Order(orderClause).Offset(offset).Limit(limit).Find(&calls).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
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
			baseFilename := strings.TrimSuffix(calls[i].Filename, filepath.Ext(calls[i].Filename))
			
			// Avoid full recursive disk scan per row to prevent excessive I/O on large pages
			relPath, info, err := FindAudioFile(monitorDir, baseFilename, calls[i].Calldate)

			if err == nil {
				if info.Size() >= minSize {
					calls[i].Filename = relPath
				} else {
					calls[i].HiddenFilename = relPath
					calls[i].MinSizeLimit = minSize
					calls[i].Filename = "" // too small
				}
			} else {
				calls[i].Filename = "" // not found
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

func GetCallLegs(c *gin.Context) {
	linkedid := c.Param("linkedid")
	if linkedid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "linkedid required"})
		return
	}

	var legs []models.CDR
	sttEnabled := c.Query("stt_enabled") == "true" && database.HasSTTColumn && database.ValidateIdentifier(database.STTColumnName)
	sttColumn := database.STTColumnName
	
	selectClause := `cdr.*, CASE 
				WHEN disposition = 'ANSWERED' AND dstchannel != '' THEN 'ANSWERED'
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') THEN 'AUTOANSWER'
				WHEN disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) IN ('hangup', 'queue', 'appqueue') THEN 'NO ANSWER'
				ELSE disposition 
			END as business_status`
			
	if sttEnabled {
		selectClause += ", `" + sttColumn + "` as transcript"
	}

	if err := database.DB.Model(&models.CDR{}).Select(selectClause).Where("linkedid = ?", linkedid).Order("calldate ASC").Find(&legs).Error; err != nil {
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

	for i := range legs {
		if legs[i].Filename != "" && legs[i].Filename != "none" {
			baseFilename := strings.TrimSuffix(legs[i].Filename, filepath.Ext(legs[i].Filename))
			relPath, info, err := FindAudioFile(monitorDir, baseFilename, legs[i].Calldate)

			if err == nil {
				if info.Size() >= minSize {
					legs[i].Filename = relPath
				} else {
					legs[i].HiddenFilename = relPath
					legs[i].MinSizeLimit = minSize
					legs[i].Filename = "" // too small
				}
			} else {
				legs[i].Filename = "" // not found
			}
		}
	}

	c.JSON(http.StatusOK, legs)
}
