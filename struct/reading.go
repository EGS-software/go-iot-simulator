package structs

// Reading represents a persisted sensor reading returned by the API.
type Reading struct {
	ID        int64   `json:"id"`
	SensorID  string  `json:"sensorId"`
	Value     float64 `json:"value"`
	Timestamp string  `json:"timestamp"`
}
