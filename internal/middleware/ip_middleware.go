package middleware

import (
	"context"
	"net/http"

	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/utils"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/pkg/logger"
)

type contextKey string

const ClientIPKey contextKey = "clientIP"

// IPMiddleware extracts and stores client IP in context
func IPMiddleware(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract client IP
			headers := make(map[string][]string)
			for key, values := range r.Header {
				headers[key] = values
			}

			clientIP := utils.GetClientIP(headers, r.RemoteAddr)

			// Store in context
			ctx := context.WithValue(r.Context(), ClientIPKey, clientIP)

			// Add to response header for debugging
			w.Header().Set("X-Client-IP-Detected", clientIP)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetClientIPFromContext retrieves client IP from context
func GetClientIPFromContext(ctx context.Context) string {
	if ip, ok := ctx.Value(ClientIPKey).(string); ok {
		return ip
	}
	return "unknown"
}
