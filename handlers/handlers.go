package handlers

import (
	"net/http"
	"strings"

	"dirpathsearcher/db"
	"dirpathsearcher/models"
	"dirpathsearcher/search"
	"dirpathsearcher/watcher"

	"github.com/gin-gonic/gin"
)

// AddPath handles adding a new root path
func AddPath(c *gin.Context) {
	var req struct {
		Path string `json:"path" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Path is required"})
		return
	}

	// Normalize path
	path := strings.TrimSpace(req.Path)
	if path == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Path cannot be empty"})
		return
	}

	// Add root path to DB
	rootID, err := db.AddRootPath(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add root path"})
		return
	}

	// Add watch on the path
	err = watcher.AddWatch(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to watch path"})
		return
	}

	// Start scanning this path asynchronously
	go watcher.ScanDirectory(path, rootID)

	c.JSON(http.StatusOK, gin.H{"message": "Path added and scanning started"})
}

// GetPaths returns all root paths
func GetPaths(c *gin.Context) {
	roots, err := db.GetRootPaths()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get root paths"})
		return
	}
	c.JSON(http.StatusOK, roots)
}

// SearchPaths handles search requests
func SearchPaths(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid search request"})
		return
	}

	// Get all paths from DB
	allPaths, err := db.GetAllPaths()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get paths"})
		return
	}

	// Extract paths as string slice
	paths := make([]string, 0, len(allPaths))
	for _, p := range allPaths {
		paths = append(paths, p.Path)
	}

	// Perform search
	results := search.SearchPaths(paths, req.Query, req.Order)

	c.JSON(http.StatusOK, results)
}

// GetStatus returns current scanning status
func GetStatus(c *gin.Context) {
	status := watcher.GetStatus()
	c.JSON(http.StatusOK, status)
}
