package structs

// SensorReading matches the exact JSON payload sent by the simulator to the server API.
type SensorReading struct {
	SensorID  string  `json:"sensorId"`
	Type      string  `json:"type"`
	Value     float64 `json:"value"`
	Timestamp string  `json:"timestamp"`
}
