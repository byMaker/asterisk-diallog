package routes

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// ServeAudio handles serving the audio file securely.
func ServeAudio(c *gin.Context) {
	relPath := c.Param("filepath")
	relPath = strings.TrimPrefix(relPath, "/")

	if relPath == "none" || relPath == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "No audio file for this call"})
		return
	}

	monitorDir := os.Getenv("MONITOR_DIR")
	if monitorDir == "" {
		monitorDir = "/var/spool/asterisk/monitor"
	}

	// Prevent directory traversal
	cleanPath := filepath.Clean(filepath.Join(monitorDir, relPath))
	if !strings.HasPrefix(cleanPath, filepath.Clean(monitorDir)+string(os.PathSeparator)) && cleanPath != filepath.Clean(monitorDir) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Invalid path"})
		return
	}

	info, err := os.Stat(cleanPath)
	if os.IsNotExist(err) || info.IsDir() {
		// Try universal search just in case the path was wrong but the base name is known
		baseFilename := filepath.Base(relPath)
		baseFilename = strings.TrimSuffix(baseFilename, filepath.Ext(baseFilename))
		
		// We don't have the call date here unless we look it up.
		// Since we want universal search as a fallback, let's just do a recursive search without date (or look up the call).
		// Looking up the call by filename:
		var call models.CDR
		if err := database.DB.Where("filename = ? OR filename = ? OR filename = ?", 
			baseFilename, baseFilename+".wav", baseFilename+".mp3").First(&call).Error; err == nil {
			
			foundRel, foundInfo, errF := FindAudioFile(monitorDir, baseFilename, call.Calldate)
			if errF == nil {
				cleanPath = filepath.Join(monitorDir, foundRel)
				info = foundInfo
				err = nil
			}
		}
	}

	if err != nil || info.IsDir() {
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
		c.Writer.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(cleanPath)+`"`)
	}

	c.File(cleanPath)
}
