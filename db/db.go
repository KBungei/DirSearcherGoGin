package db

import (
	"database/sql"
	"log"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"dirpathsearcher/models"
)

var (
	DB   *sql.DB
	lock sync.Mutex
)

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./dirpaths.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	createTables()
}

func createTables() {
	createRootPathTable := `
	CREATE TABLE IF NOT EXISTS root_paths (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	createAllPathsTable := `
	CREATE TABLE IF NOT EXISTS all_paths (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT NOT NULL UNIQUE,
		root_id INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(root_id) REFERENCES root_paths(id)
	);
	`

	_, err := DB.Exec(createRootPathTable)
	if err != nil {
		log.Fatalf("Failed to create root_paths table: %v", err)
	}

	_, err = DB.Exec(createAllPathsTable)
	if err != nil {
		log.Fatalf("Failed to create all_paths table: %v", err)
	}
}

// AddRootPath adds a new root path if not exists
func AddRootPath(path string) (int64, error) {
	lock.Lock()
	defer lock.Unlock()

	stmt, err := DB.Prepare("INSERT OR IGNORE INTO root_paths(path, created_at) VALUES (?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(path, time.Now())
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	// If id is 0, means path already exists, get its id
	if id == 0 {
		row := DB.QueryRow("SELECT id FROM root_paths WHERE path = ?", path)
		err = row.Scan(&id)
		if err != nil {
			return 0, err
		}
	}

	return id, nil
}

// AddAllPath adds a new directory path linked to a root path
func AddAllPath(path string, rootID int64) error {
	lock.Lock()
	defer lock.Unlock()

	stmt, err := DB.Prepare("INSERT OR IGNORE INTO all_paths(path, root_id, created_at) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(path, rootID, time.Now())
	return err
}

// GetRootPaths returns all root paths
func GetRootPaths() ([]models.RootPath, error) {
	rows, err := DB.Query("SELECT id, path, created_at FROM root_paths")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roots []models.RootPath
	for rows.Next() {
		var r models.RootPath
		err := rows.Scan(&r.ID, &r.Path, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		roots = append(roots, r)
	}
	return roots, nil
}

// GetAllPaths returns all directory paths
func GetAllPaths() ([]models.AllPath, error) {
	rows, err := DB.Query("SELECT id, path, root_id, created_at FROM all_paths")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paths []models.AllPath
	for rows.Next() {
		var p models.AllPath
		err := rows.Scan(&p.ID, &p.Path, &p.RootID, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	return paths, nil
}
