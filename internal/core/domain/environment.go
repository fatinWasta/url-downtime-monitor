package domain

// Environment represents a labeled URL to monitor
type Environment struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// HealthResult holds the status of a single health check
type HealthResult struct {
	Label string
	Up    bool
}
