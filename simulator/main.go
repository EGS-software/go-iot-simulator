package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	structs "go-iot-simulator/struct"
)

const apiEndpoint = "http://localhost:8080/api/sensor/data"

func main() {
	log.SetFlags(log.LstdFlags)

	// Listen for Ctrl+C (SIGINT) or SIGTERM for graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	sensors := []structs.SensorConfig{
		{
			ID:       "T010",
			Type:     "temperature",
			Min:      18.0,
			Max:      32.0,
			MaxStep:  0.8,
			Interval: 2 * time.Second,
		},
		{
			ID:       "U010",
			Type:     "humidity",
			Min:      30.0,
			Max:      85.0,
			MaxStep:  2.5,
			Interval: 2500 * time.Millisecond,
		},
		{
			ID:       "L010",
			Type:     "luminosity",
			Min:      0.0,
			Max:      1000.0,
			MaxStep:  60.0,
			Interval: 3 * time.Second,
		},
		{
			ID:       "M010",
			Type:     "motion",
			Min:      0,
			Max:      1,
			Interval: 2 * time.Second,
			Binary:   true,
		},
	}

	log.Printf("Starting IoT sensor simulator (%d sensors) -> %s", len(sensors), apiEndpoint)
	log.Println("Press Ctrl+C to stop.")

	var wg sync.WaitGroup
	for _, cfg := range sensors {
		wg.Add(1)
		go func(sensor structs.SensorConfig) {
			defer wg.Done()
			runSensor(ctx, client, sensor)
		}(cfg)
	}

	<-ctx.Done()
	log.Println("Shutdown signal received, stopping sensors...")
	wg.Wait()
	log.Println("Simulator stopped cleanly.")
}

// runSensor runs a single sensor loop in its own goroutine using an independent ticker.
func runSensor(ctx context.Context, client *http.Client, cfg structs.SensorConfig) {
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	// Initialize continuous sensors near the midpoint for realistic drift.
	currentValue := (cfg.Min + cfg.Max) / 2

	emit := func() {
		currentValue = nextValue(cfg, currentValue)
		reading := structs.SensorReading{
			SensorID:  cfg.ID,
			Type:      cfg.Type,
			Value:     currentValue,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}
		sendReading(ctx, client, reading)
	}

	// Emit an initial reading immediately, then continue on each tick.
	emit()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			emit()
		}
	}
}

// nextValue generates a realistic sensor reading within the configured range.
func nextValue(cfg structs.SensorConfig, prev float64) float64 {
	if cfg.Binary {
		// 30% chance of motion detected (1), 70% no motion (0).
		if rand.Float64() < 0.30 {
			return 1
		}
		return 0
	}

	// Smooth random walk bounded to [Min, Max], rounded to 1 decimal place.
	delta := (rand.Float64()*2 - 1) * cfg.MaxStep
	next := prev + delta
	if next < cfg.Min {
		next = cfg.Min
	}
	if next > cfg.Max {
		next = cfg.Max
	}
	return math.Round(next*10) / 10
}

// sendReading posts a sensor reading as JSON to the server API.
func sendReading(ctx context.Context, client *http.Client, reading structs.SensorReading) {
	payload, err := json.Marshal(reading)
	if err != nil {
		log.Printf("[%s] Failed to marshal reading: %v", reading.SensorID, err)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiEndpoint, bytes.NewReader(payload))
	if err != nil {
		log.Printf("[%s] Failed to build request: %v", reading.SensorID, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		// Skip logging cancellation errors during graceful shutdown.
		if ctx.Err() != nil {
			return
		}
		log.Printf("[%s] Communication error: %v", reading.SensorID, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		log.Printf("[%s] Unexpected server response: %s", reading.SensorID, resp.Status)
		return
	}

	log.Printf("[%s] Sent %-11s | value=%-6s | timestamp=%s",
		reading.SensorID,
		reading.Type,
		formatValue(reading),
		reading.Timestamp,
	)
}

func formatValue(r structs.SensorReading) string {
	if r.Type == "motion" {
		return fmt.Sprintf("%.0f", r.Value)
	}
	return fmt.Sprintf("%.1f", r.Value)
}
