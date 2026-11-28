package structs

// SensorInput represents the JSON payload received on POST /api/sensor/data.
type SensorInput struct {
	SensorID  string   `json:"sensorId"`
	Type      string   `json:"type"`
	Value     *float64 `json:"value"`
	Timestamp string   `json:"timestamp"`
}
