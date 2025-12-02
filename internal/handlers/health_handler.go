package handlers

import (
	"net/http"

	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/utils"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/pkg/logger"
)

type HealthHandler struct {
	log *logger.Logger
}

func NewHealthHandler(log *logger.Logger) *HealthHandler {
	return &HealthHandler{log: log}
}

// Health returns overall health status
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	utils.SendSuccess(w, "Service is healthy", map[string]string{
		"status": "ok",
	})
}

// Ready returns readiness status (for Kubernetes readiness probe)
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	utils.SendSuccess(w, "Service is ready", map[string]string{
		"status": "ready",
	})
}

// Live returns liveness status (for Kubernetes liveness probe)
func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	utils.SendSuccess(w, "Service is alive", map[string]string{
		"status": "alive",
	})
}
