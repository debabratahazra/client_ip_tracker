package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"strings"

	"github.com/google/uuid"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/middleware"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/models"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/services"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/utils"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/pkg/logger"
)

type DataHandler struct {
	log            *logger.Logger
	geoIPService   services.GeoIPServiceInterface
	storageService *services.StorageService
}

func NewDataHandler(log *logger.Logger, geoIP services.GeoIPServiceInterface, storage *services.StorageService) *DataHandler {
	return &DataHandler{
		log:            log,
		geoIPService:   geoIP,
		storageService: storage,
	}
}

// HandleData processes incoming data from customers
func (h *DataHandler) HandleData(w http.ResponseWriter, r *http.Request) {
	// Get client IP from context
	clientIP := middleware.GetClientIPFromContext(r.Context())

	// Parse request body
	var dataReq models.DataRequest
	if err := json.NewDecoder(r.Body).Decode(&dataReq); err != nil {
		h.log.WithFields(map[string]interface{}{
			"client_ip": clientIP,
			"error":     err.Error(),
		}).Error("Failed to decode request body")

		utils.SendError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	defer r.Body.Close()

	// Get geo location
	geoLocation, err := h.geoIPService.GetLocation(clientIP)
	if err != nil || geoLocation == nil {
		h.log.WithFields(map[string]interface{}{
			"client_ip": clientIP,
			"error":     err.Error(),
		}).Warn("Failed to get geo location; using fallback")
		geoLocation = &models.GeoLocation{
			Country:     "Unknown",
			CountryCode: "XX",
			City:        "Unknown",
			Region:      "",
			Latitude:    0,
			Longitude:   0,
			Timezone:    "UTC",
		}
	}

	// Create data record
	record := models.DataRecord{
		ID:          uuid.New().String(),
		ClientIP:    clientIP,
		Country:     geoLocation.Country,
		City:        geoLocation.City,
		CountryCode: geoLocation.CountryCode,
		Latitude:    geoLocation.Latitude,
		Longitude:   geoLocation.Longitude,
		UserAgent:   r.UserAgent(),
		Message:     dataReq.Message,
		Data:        dataReq.Data,
		ReceivedAt:  time.Now(),
	}

	// Store the record
	if err := h.storageService.Store(record); err != nil {
		h.log.WithFields(map[string]interface{}{
			"client_ip": clientIP,
			"error":     err.Error(),
		}).Error("Failed to store record")

		utils.SendError(w, http.StatusInternalServerError, "Failed to store data")
		return
	}

	h.log.WithFields(map[string]interface{}{
		"record_id":    record.ID,
		"client_ip":    clientIP,
		"country":      geoLocation.Country,
		"city":         geoLocation.City,
		"country_code": geoLocation.CountryCode,
	}).Info("Data received and stored successfully")

	// Send response
	responseData := map[string]interface{}{
		"record_id":   record.ID,
		"client_ip":   clientIP,
		"location":    geoLocation,
		"received_at": record.ReceivedAt,
	}

	utils.SendCreated(w, "Data received successfully", responseData)
}

// GetData retrieves a specific data record
func (h *DataHandler) GetData(w http.ResponseWriter, r *http.Request) {
	// Echo passes path params as part of URL; when wrapped, use standard parsing.
	// Expected route: /api/v1/data/:id -> extract last segment safely.
	path := r.URL.Path
	// Trim possible prefix and get id from the end
	var id string
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) > 0 {
		id = segments[len(segments)-1]
	}

	record, err := h.storageService.GetByID(id)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Record not found")
		return
	}

	utils.SendSuccess(w, "Record retrieved successfully", record)
}

// GetStats returns service statistics
func (h *DataHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats := h.storageService.GetStats()
	utils.SendSuccess(w, "Statistics retrieved successfully", stats)
}
