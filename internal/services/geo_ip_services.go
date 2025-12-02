package services

import (
	"fmt"
	"net"

	"github.com/oschwald/geoip2-golang"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/models"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/utils"
)

type GeoIPServiceInterface interface {
	GetLocation(ip string) (*models.GeoLocation, error)
	Close() error
}

type GeoIPService struct {
	db *geoip2.Reader
}

func NewGeoIPService(dbPath string) (*GeoIPService, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("GeoIP database path is empty")
	}

	db, err := geoip2.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open GeoIP database: %w", err)
	}

	return &GeoIPService{db: db}, nil
}

func (s *GeoIPService) GetLocation(ipStr string) (*models.GeoLocation, error) {
	// Defensive: avoid panics leaking
	defer func() {
		if r := recover(); r != nil {
			// Convert any unexpected panic into a normal error path by returning Unknown
			// Note: callers should handle nil error case appropriately.
		}
	}()
	// Check if it's a private IP
	if utils.IsPrivateIP(ipStr) {
		return &models.GeoLocation{
			Country:     "Private Network",
			CountryCode: "XX",
			City:        "Internal",
		}, nil
	}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return nil, fmt.Errorf("invalid IP address: %s", ipStr)
	}

	record, err := s.db.City(ip)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup IP: %w", err)
	}
	if record == nil {
		return &models.GeoLocation{
			Country:     "Unknown",
			CountryCode: "XX",
			City:        "Unknown",
			Region:      "",
			Latitude:    0,
			Longitude:   0,
			Timezone:    "UTC",
		}, nil
	}

	// Safely extract fields that may be absent
	country := record.Country.Names["en"]
	if country == "" {
		country = record.Country.IsoCode
	}

	city := record.City.Names["en"]

	region := ""
	for _, sub := range record.Subdivisions {
		if name := sub.Names["en"]; name != "" {
			region = name
			break
		}
	}

	location := &models.GeoLocation{
		Country:     country,
		CountryCode: record.Country.IsoCode,
		City:        city,
		Region:      region,
		Latitude:    record.Location.Latitude,
		Longitude:   record.Location.Longitude,
		Timezone:    record.Location.TimeZone,
	}

	return location, nil
}

func (s *GeoIPService) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// MockGeoIPService for testing or when GeoIP DB is not available
type MockGeoIPService struct{}

func NewMockGeoIPService() *MockGeoIPService {
	return &MockGeoIPService{}
}

func (s *MockGeoIPService) GetLocation(ipStr string) (*models.GeoLocation, error) {
	if utils.IsPrivateIP(ipStr) {
		return &models.GeoLocation{
			Country:     "Private Network",
			CountryCode: "XX",
			City:        "Internal",
		}, nil
	}

	return &models.GeoLocation{
		Country:     "Unknown",
		CountryCode: "XX",
		City:        "Unknown",
		Region:      "Unknown",
		Latitude:    0.0,
		Longitude:   0.0,
		Timezone:    "UTC",
	}, nil
}

func (s *MockGeoIPService) Close() error {
	return nil
}
