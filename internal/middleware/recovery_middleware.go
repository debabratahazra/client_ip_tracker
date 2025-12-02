package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"

	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/utils"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/pkg/logger"
)

// RecoveryMiddleware recovers from panics
func RecoveryMiddleware(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					stack := string(debug.Stack())
					// Take first stack line with application path for response brevity
					stackLines := strings.Split(stack, "\n")
					shortStack := ""
					if len(stackLines) > 1 {
						shortStack = stackLines[1]
					}
					log.WithFields(map[string]interface{}{
						"error": err,
						"stack": stack,
						"path":  r.URL.Path,
					}).Error("Panic recovered")

					utils.SendError(w, http.StatusInternalServerError,
						fmt.Sprintf("Internal server error: %v | %s", err, shortStack))
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
