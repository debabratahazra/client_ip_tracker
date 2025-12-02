package models

import "time"

// DataRequest represents incoming data from customers
type DataRequest struct {
	Message   string                 `json:"message"`
	Timestamp string                 `json:"timestamp,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// DataRecord represents stored data with metadata
type DataRecord struct {
	ID          string                 `json:"id"`
	ClientIP    string                 `json:"client_ip"`
	Country     string                 `json:"country"`
	City        string                 `json:"city"`
	CountryCode string                 `json:"country_code"`
	Latitude    float64                `json:"latitude"`
	Longitude   float64                `json:"longitude"`
	UserAgent   string                 `json:"user_agent"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data,omitempty"`
	ReceivedAt  time.Time              `json:"received_at"`
}

// APIResponse represents standard API response
type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// GeoLocation represents geographical information
type GeoLocation struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Timezone    string  `json:"timezone"`
}

// Stats represents service statistics
type Stats struct {
	TotalRequests     int64            `json:"total_requests"`
	RequestsByCountry map[string]int64 `json:"requests_by_country"`
	LastUpdated       time.Time        `json:"last_updated"`
}
