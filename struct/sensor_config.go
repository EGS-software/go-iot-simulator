package structs

import "time"

// SensorConfig defines the behavior and bounds of a simulated sensor.
type SensorConfig struct {
	ID       string
	Type     string
	Min      float64
	Max      float64
	MaxStep  float64
	Interval time.Duration
	Binary   bool
}
