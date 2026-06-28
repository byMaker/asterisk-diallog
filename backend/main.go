package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"diallog-backend/database"
	"diallog-backend/routes"

	"github.com/gin-gonic/gin"
)

//go:embed all:frontend/build
var frontendFS embed.FS

func main() {
	database.Connect()

	r := gin.Default()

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

			// Try to serve the requested file
			if _, err := fs.Stat(distFS, strings.TrimPrefix(path, "/")); err == nil {
				c.FileFromFS(path, http.FS(distFS))
				return
			}

			// Fallback to index.html for SPA routing
			c.FileFromFS("index.html", http.FS(distFS))
		})
	}

	log.Println("Starting backend on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
