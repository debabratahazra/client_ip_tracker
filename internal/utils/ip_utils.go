package utils

import (
	"net"
	"strings"
)

// GetClientIP extracts the real client IP from the request headers
func GetClientIP(headers map[string][]string, remoteAddr string) string {
	// Priority order for checking headers
	headerPriority := []string{
		"X-Forwarded-For",
		"X-Real-IP",
		"CF-Connecting-IP",
		"True-Client-IP",
		"X-Client-IP",
	}

	for _, header := range headerPriority {
		if values, ok := headers[header]; ok && len(values) > 0 {
			// X-Forwarded-For can contain multiple IPs
			if header == "X-Forwarded-For" {
				ips := strings.Split(values[0], ",")
				if len(ips) > 0 {
					clientIP := strings.TrimSpace(ips[0])
					if IsValidIP(clientIP) && !IsPrivateIP(clientIP) {
						return clientIP
					}
				}
			} else {
				clientIP := strings.TrimSpace(values[0])
				if IsValidIP(clientIP) {
					return clientIP
				}
			}
		}
	}

	// Fallback to RemoteAddr
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return ip
}

// IsValidIP checks if the string is a valid IP address
func IsValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}

// IsPrivateIP checks if an IP is private/internal
func IsPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}

	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
	}

	for _, cidr := range privateRanges {
		_, subnet, _ := net.ParseCIDR(cidr)
		if subnet != nil && subnet.Contains(ip) {
			return true
		}
	}

	return false
}

// ConvertHeadersToMap converts http.Header to map[string][]string
func ConvertHeadersToMap(headers interface{}) map[string][]string {
	result := make(map[string][]string)

	switch h := headers.(type) {
	case map[string][]string:
		return h
	default:
		return result
	}
}
