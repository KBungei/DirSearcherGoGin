package watcher

import (
	"log"
	"os"
	"path/filepath"
	"sync"

	"dirpathsearcher/db"
	"dirpathsearcher/models"

	"github.com/fsnotify/fsnotify"
)

var (
	watcher *fsnotify.Watcher
	mutex   sync.Mutex
	status  models.Status
)

func init() {
	status = models.Status{Scanning: false, Message: ""}
}

// StartWatching initializes the file system watcher
func StartWatching() {
	var err error
	watcher, err = fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	// Load existing root paths and start watching them
	roots, err := db.GetRootPaths()
	if err != nil {
		log.Printf("Error loading root paths: %v", err)
		return
	}

	for _, root := range roots {
		err = watcher.Add(root.Path)
		if err != nil {
			log.Printf("Error watching %s: %v", root.Path, err)
		}
	}

	// Start scanning all existing roots
	go scanAllRoots()

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			handleEvent(event)
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("error:", err)
		}
	}
}

// scanAllRoots scans all root paths and their subdirectories
func scanAllRoots() {
	mutex.Lock()
	status.Scanning = true
	status.Message = "Scanning directories, please wait..."
	mutex.Unlock()

	defer func() {
		mutex.Lock()
		status.Scanning = false
		status.Message = ""
		mutex.Unlock()
	}()

	roots, err := db.GetRootPaths()
	if err != nil {
		log.Printf("Error getting root paths: %v", err)
		return
	}

	for _, root := range roots {
		err = scanDirectory(root.Path, root.ID)
		if err != nil {
			log.Printf("Error scanning %s: %v", root.Path, err)
		}
	}
}

// scanDirectory recursively scans a directory and adds paths to DB
func scanDirectory(dir string, rootID int64) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			err = db.AddAllPath(path, rootID)
			if err != nil {
				log.Printf("Error adding path %s: %v", path, err)
			}
		}
		return nil
	})
}

// handleEvent handles file system events
func handleEvent(event fsnotify.Event) {
	// For simplicity, on any change, rescan all roots
	// In a more advanced implementation, handle specific events
	if event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Remove == fsnotify.Remove || event.Op&fsnotify.Rename == fsnotify.Rename {
		go scanAllRoots()
	}
}

// AddWatch adds a new path to watch
func AddWatch(path string) error {
	return watcher.Add(path)
}

// GetStatus returns the current scanning status
func GetStatus() models.Status {
	mutex.Lock()
	defer mutex.Unlock()
	return status
}

// Export scanDirectory for external use
func ScanDirectory(dir string, rootID int64) error {
	return scanDirectory(dir, rootID)
}
