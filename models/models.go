package models

import (
	"time"
)

// RootPath represents a root directory path stored in the database
type RootPath struct {
	ID        int64     `json:"id"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
}

// AllPath represents all directory paths (including subdirectories)
type AllPath struct {
	ID        int       `json:"id"`
	Path      string    `json:"path"`
	RootID    int       `json:"root_id"`
	CreatedAt time.Time `json:"created_at"`
}

// SearchRequest represents a search request from the frontend
type SearchRequest struct {
	Query string `json:"query" binding:"required"`
	Order bool   `json:"order"`
}

// SearchResult represents a search result
type SearchResult struct {
	Path string `json:"path"`
}

// Status represents the current scanning status
type Status struct {
	Scanning bool   `json:"scanning"`
	Message  string `json:"message"`
}
