# Build stage
FROM dockerregistry-v2.vih.infineon.com/golang:1.23-alpine AS build

# Install build dependencies (alpine)
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# Set environment variables
ENV CGO_ENABLED=0
ENV GOPROXY=https://artifactory.intra.infineon.com/artifactory/go-itdsard-ifx-toolbox-virtual

# Make sure the update-ca-certificates tool is available
ADD http://crl.infineon.com/RootCA2/RootCA2.crt /usr/local/share/ca-certificates/RootCA2.crt
ADD http://crl.infineon.com/SSLCA3/SSLCA3.crt /usr/local/share/ca-certificates/SSLCA3.crt
ADD http://crl.infineon.com/RootCA3/RootCA3.crt /usr/local/share/ca-certificates/RootCA3.crt
ADD http://crl.infineon.com/SSLCA4/SSLCA4.crt /usr/local/share/ca-certificates/SSLCA4.crt
ADD http://crl.infineon.com/external/SSL.com_root.crt /usr/local/share/ca-certificates/IFX-SSL-root-2022.crt
RUN update-ca-certificates


# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/server ./cmd/server

# Final stage
FROM dockerregistry-v2.vih.infineon.com/alpine:3.20 AS runtime

# Make sure the update-ca-certificates tool is available
RUN apk --no-cache add ca-certificates

ADD http://crl.infineon.com/RootCA2/RootCA2.crt /usr/local/share/ca-certificates/RootCA2.crt
ADD http://crl.infineon.com/SSLCA3/SSLCA3.crt /usr/local/share/ca-certificates/SSLCA3.crt
ADD http://crl.infineon.com/RootCA3/RootCA3.crt /usr/local/share/ca-certificates/RootCA3.crt
ADD http://crl.infineon.com/SSLCA4/SSLCA4.crt /usr/local/share/ca-certificates/SSLCA4.crt
RUN update-ca-certificates


WORKDIR /app

# Copy binary from build stage
COPY --from=build /app/server .

# Copy configuration
# Use internal/config as the source of config files
COPY internal/config/ ./internal/config/

# Copy DB files (GeoIP database if present)
COPY data/ ./data/

# Create data directory for GeoIP database
RUN mkdir -p /app/data

# Expose port
EXPOSE 8080/tcp

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./server"]