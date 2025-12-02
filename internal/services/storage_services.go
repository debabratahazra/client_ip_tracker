package services

import (
	"fmt"
	"sync"
	"time"

	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/models"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/pkg/logger"
)

// StorageService handles data storage (in-memory for this example)
// In production, replace with database (PostgreSQL, MongoDB, etc.)
type StorageService struct {
	log     *logger.Logger
	records map[string]models.DataRecord
	stats   models.Stats
	mu      sync.RWMutex
}

func NewStorageService(log *logger.Logger) *StorageService {
	return &StorageService{
		log:     log,
		records: make(map[string]models.DataRecord),
		stats: models.Stats{
			RequestsByCountry: make(map[string]int64),
			LastUpdated:       time.Now(),
		},
	}
}

func (s *StorageService) Store(record models.DataRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records[record.ID] = record

	// Update stats
	s.stats.TotalRequests++
	s.stats.RequestsByCountry[record.CountryCode]++
	s.stats.LastUpdated = time.Now()

	s.log.WithFields(map[string]interface{}{
		"record_id": record.ID,
		"country":   record.Country,
	}).Debug("Record stored")

	return nil
}

func (s *StorageService) GetByID(id string) (*models.DataRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, exists := s.records[id]
	if !exists {
		return nil, fmt.Errorf("record not found")
	}

	return &record, nil
}

func (s *StorageService) GetStats() models.Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.stats
}

func (s *StorageService) GetAll() []models.DataRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	records := make([]models.DataRecord, 0, len(s.records))
	for _, record := range s.records {
		records = append(records, record)
	}

	return records
}
