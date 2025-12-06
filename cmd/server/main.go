package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/tazer/years-in-review/internal/db"
)

//go:embed dist/*
var staticFiles embed.FS

func main() {
	port := flag.String("port", "8080", "Port to run the server on")
	dbPath := flag.String("db", "./data/github.db", "Path to SQLite database")
	flag.Parse()

	// Initialize database
	database, err := db.New(*dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Check if database has data
	lastSync, err := database.GetSyncStatus("last_sync")
	if err != nil || lastSync == "" {
		log.Println("⚠️  Warning: No data in database. Run the sync command first:")
		log.Println("   go run ./cmd/sync -org YOUR_ORG_NAME")
	} else {
		log.Printf("📅 Last sync: %s", lastSync)
	}

	// API routes
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	http.HandleFunc("/api/org", func(w http.ResponseWriter, r *http.Request) {
		overview, err := database.GetOrgInfo()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if overview == nil {
			http.Error(w, "No organization data. Run sync first.", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(overview)
	})

	http.HandleFunc("/api/year/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/year/")
		year, err := strconv.Atoi(path)
		if err != nil {
			http.Error(w, "Invalid year", http.StatusBadRequest)
			return
		}

		stats, err := database.GetYearStats(year)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	})

	http.HandleFunc("/api/total", func(w http.ResponseWriter, r *http.Request) {
		stats, err := database.GetAllTimeStats()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	})

	// Serve static files from embedded filesystem
	distFS, err := fs.Sub(staticFiles, "dist")
	if err != nil {
		log.Fatal(err)
	}

	fileServer := http.FileServer(http.FS(distFS))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		_, err := fs.Stat(distFS, strings.TrimPrefix(path, "/"))
		if err != nil {
			r.URL.Path = "/"
		}

		fileServer.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf(":%s", *port)
	log.Printf("🚀 Server starting on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
