package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	structs "go-iot-simulator/struct"
	_ "modernc.org/sqlite"
)

const (
	listenAddr = ":8080"
	dbPath     = "sensors.db"
)

func main() {
	log.SetFlags(log.LstdFlags)

	db, err := initDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize SQLite database: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sensor/data", handlePostSensorData(db))
	mux.HandleFunc("GET /api/sensor/data", handleGetSensorData(db))
	mux.HandleFunc("GET /{$}", handleDashboard)

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Listen for Ctrl+C (SIGINT) or SIGTERM for graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("IoT monitoring server listening on http://localhost%s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received, closing server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown error: %v", err)
	}
	log.Println("Server stopped cleanly.")
}

// initDB opens the SQLite database and creates the readings table if it does not exist.
func initDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// Serialize SQLite writes through a single connection to avoid lock contention.
	db.SetMaxOpenConns(1)

	schema := `
	PRAGMA journal_mode = WAL;
	PRAGMA busy_timeout = 5000;

	CREATE TABLE IF NOT EXISTS readings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sensor_id TEXT NOT NULL,
		value REAL NOT NULL,
		timestamp TEXT NOT NULL
	);`

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// handlePostSensorData validates incoming JSON readings and stores them in SQLite.
func handlePostSensorData(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var input structs.SensorInput
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&input); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}

		input.SensorID = strings.TrimSpace(input.SensorID)
		if input.SensorID == "" {
			writeJSONError(w, http.StatusBadRequest, "sensorId is required")
			return
		}
		if input.Value == nil {
			writeJSONError(w, http.StatusBadRequest, "value is required")
			return
		}
		if _, err := time.Parse(time.RFC3339, input.Timestamp); err != nil {
			writeJSONError(w, http.StatusBadRequest, "timestamp must be a valid RFC3339 string")
			return
		}

		res, err := db.ExecContext(
			r.Context(),
			`INSERT INTO readings (sensor_id, value, timestamp) VALUES (?, ?, ?)`,
			input.SensorID,
			*input.Value,
			input.Timestamp,
		)
		if err != nil {
			log.Printf("Database insert error: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "failed to store reading")
			return
		}

		id, _ := res.LastInsertId()
		created := structs.Reading{
			ID:        id,
			SensorID:  input.SensorID,
			Value:     *input.Value,
			Timestamp: input.Timestamp,
		}

		writeJSON(w, http.StatusCreated, created)
	}
}

// handleGetSensorData returns the latest 100 readings ordered from newest to oldest.
func handleGetSensorData(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(
			r.Context(),
			`SELECT id, sensor_id, value, timestamp
			 FROM readings
			 ORDER BY timestamp DESC, id DESC
			 LIMIT 100`,
		)
		if err != nil {
			log.Printf("Database query error: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "failed to fetch readings")
			return
		}
		defer rows.Close()

		readings := make([]structs.Reading, 0)
		for rows.Next() {
			var item structs.Reading
			if err := rows.Scan(&item.ID, &item.SensorID, &item.Value, &item.Timestamp); err != nil {
				log.Printf("Database scan error: %v", err)
				writeJSONError(w, http.StatusInternalServerError, "failed to read records")
				return
			}
			readings = append(readings, item)
		}

		if err := rows.Err(); err != nil {
			log.Printf("Database rows error: %v", err)
			writeJSONError(w, http.StatusInternalServerError, "failed to iterate records")
			return
		}

		writeJSON(w, http.StatusOK, readings)
	}
}

// handleDashboard serves server/index.html directly to avoid CORS issues.
func handleDashboard(w http.ResponseWriter, r *http.Request) {
	// Works both when running `go run ./server` from module root and `go run .` inside server/.
	candidates := []string{
		filepath.Join("server", "index.html"),
		"index.html",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			http.ServeFile(w, r, path)
			return
		}
	}

	http.Error(w, "dashboard file server/index.html not found", http.StatusNotFound)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encode error: %v", err)
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
