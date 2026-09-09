package main

import (
	"embed"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"diallog-backend/database"
	"diallog-backend/routes"

	"github.com/gin-gonic/gin"
)

//go:embed all:frontend/build
var frontendFS embed.FS

// AppVersion is the current version of the application
const AppVersion = "1.7.0"

func main() {
	database.Connect()

	// Switch to production mode if GIN_MODE is set
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	
	r := gin.Default()
	
	// Configure trusted proxies
	trustedProxies := os.Getenv("TRUSTED_PROXIES")
	if trustedProxies != "" {
		proxies := strings.Split(trustedProxies, ",")
		for i := range proxies {
			proxies[i] = strings.TrimSpace(proxies[i])
		}
		r.SetTrustedProxies(proxies)
	} else {
		r.SetTrustedProxies([]string{"127.0.0.1"})
	}

	r.GET("/api/system/version", func(c *gin.Context) {
		tz := os.Getenv("ASTERISK_CDR_TIMEZONE")
		if tz == "" {
			tz = "UTC"
		}
		c.JSON(http.StatusOK, gin.H{"version": AppVersion, "timezone": tz})
	})

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	routes.RegisterCallRoutes(r)

	// Serve embedded Svelte frontend
	distFS, err := fs.Sub(frontendFS, "frontend/build")
	if err != nil {
		log.Printf("Warning: Failed to load frontend/build from embedded FS (ignore in dev mode): %v", err)
	} else {
		// Fallback route to serve frontend for any non-API routes
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/audio") {
				c.JSON(http.StatusNotFound, gin.H{"error": "API route not found"})
				return
			}

			// Clean the path for fs.Stat
			cleanPath := strings.TrimPrefix(path, "/")
			if cleanPath == "" {
				cleanPath = "."
			}

			// Try to serve the requested file, but ONLY if it's not a directory.
			// If it's a directory (like /settings), we skip and fallback to index.html
			// to prevent http.FileServer from issuing a 301 trailing-slash redirect!
			if info, err := fs.Stat(distFS, cleanPath); err == nil && !info.IsDir() {
				c.FileFromFS(path, http.FS(distFS))
				return
			}

			// Fallback to index.html for SPA routing
			// We MUST read and serve the file manually instead of using c.FileFromFS.
			// Using c.FileFromFS("index.html") causes http.FileServer to issue a 301 redirect back to "/"!
			indexFile, err := distFS.Open("index.html")
			if err != nil {
				c.String(http.StatusNotFound, "Frontend index not found")
				return
			}
			defer indexFile.Close()

			indexContent, _ := io.ReadAll(indexFile)
			c.Data(http.StatusOK, "text/html; charset=utf-8", indexContent)
		})
	}

	port := os.Getenv("HOST_APP_PORT")
	if port == "" {
		port = "8080"
	}

	host := os.Getenv("LISTEN_ON")
	if host == "*" {
		host = ""
	}

	addr := host + ":" + port

	log.Printf("🚀 [SYSTEM] Asterisk DialLog Backend v%s started on %s\n", AppVersion, addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
