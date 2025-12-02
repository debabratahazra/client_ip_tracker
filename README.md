# IP Tracker Service

A production-ready Go service for tracking and analyzing client IP addresses and geolocation data from various customer tools worldwide.

## Features

- Client IP detection behind proxies (X-Forwarded-For, X-Real-IP, CF-Connecting-IP, True-Client-IP)
- GeoIP location lookup (country, city, coordinates) with safe fallbacks
- RESTful API endpoints for ingest, retrieval, and service stats
- Health endpoints (liveness, readiness) for platforms like Kubernetes/OpenShift
- Prometheus `/metrics`
- Structured logging and graceful shutdown
- Docker image and deployment manifests (OpenShift/Kubernetes)

## Configuration

Configuration is loaded from YAML and mapped into environment variables internally.

File: `internal/config/config.yaml`

Keys (mapped to env used by the app):

- `server.port` → `SERVER_PORT`
- `server.readTimeout` → `SERVER_READ_TIMEOUT` (seconds)
- `server.writeTimeout` → `SERVER_WRITE_TIMEOUT` (seconds)
- `server.idleTimeout` → `SERVER_IDLE_TIMEOUT` (seconds)
- `geoIPDBPath` → `GEOIP_DB_PATH`

Notes:

- On startup, the application auto-discovers `config.yaml` from common locations (working directory or `internal/config/config.yaml`).
- If `SERVER_PORT` is set and the loader misses it, the app overrides the port from the env at runtime.
- If the GeoIP DB path is missing or invalid, the service falls back to “Unknown” location and continues.

## API Endpoints

Base path: `/api/v1`

### 1) Submit Data

- Method: `POST`
- Path: `/api/v1/data`
- Description: Ingest a data payload; detects client IP and enriches with geolocation.

- Request (JSON):

```json
{
  "message": "Hello from client",
  "timestamp": "2025-12-01T12:34:56Z",
  "data": {"key":"value"}
}
```

- Headers (optional to improve real IP detection):
  - `X-Forwarded-For: 203.0.113.42` (first public IP is used)
  - `X-Real-IP: 203.0.113.42`

- Response: `201 Created`

```json
{
  "status": "success",
  "message": "Data received successfully",
  "data": {
    "record_id": "a6c9b0d9-...",
    "client_ip": "203.0.113.42",
    "location": {
      "country": "Unknown",
      "country_code": "XX",
      "city": "Unknown",
      "region": "",
      "latitude": 0,
      "longitude": 0,
      "timezone": "UTC"
    },
    "received_at": "2025-12-01T12:35:00Z"
  }
}
```

Example curl:

```bash
curl -s -X POST "http://localhost:8081/api/v1/data" \
  -H "Content-Type: application/json" \
  -H "X-Forwarded-For: 203.0.113.42" \
  -d '{"message":"Hello","data":{"env":"test"}}'
```

### 2) Get Data by ID

- Method: `GET`
- Path: `/api/v1/data/{id}`
- Description: Retrieve a previously stored record by its `record_id`.

- Response: `200 OK`

```json
{
  "status": "success",
  "message": "Record retrieved successfully",
  "data": {
    "id": "a6c9b0d9-...",
    "client_ip": "203.0.113.42",
    "country": "Unknown",
    "city": "Unknown",
    "country_code": "XX",
    "latitude": 0,
    "longitude": 0,
    "user_agent": "curl/8.0.0",
    "message": "Hello",
    "data": {"env":"test"},
    "received_at": "2025-12-01T12:35:00Z"
  }
}
```

Example curl:

```bash
curl -s "http://localhost:8081/api/v1/data/a6c9b0d9-..."
```

### 3) Get Statistics

- Method: `GET`
- Path: `/api/v1/stats`
- Description: Aggregate service stats such as total requests and count by country.

- Response: `200 OK`

```json
{
  "status": "success",
  "message": "Statistics retrieved successfully",
  "data": {
    "total_requests": 12,
    "requests_by_country": {"DE": 4, "US": 3},
    "last_updated": "2025-12-01T12:40:00Z"
  }
}
```

Example curl:

```bash
curl -s "http://localhost:8081/api/v1/stats"
```

### 4) Health Endpoints

- `GET /health` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}`
- `GET /live` → `{"status":"alive"}`

Examples:

```bash
curl -s http://localhost:8081/health
curl -s http://localhost:8081/ready
curl -s http://localhost:8081/live
```

### 5) Metrics

- `GET /metrics` → Prometheus exposition format

Example:

```bash
curl -s http://localhost:8081/metrics | head -n 20
```

## Running Locally

### Go (no container)

```powershell
# Windows PowerShell
./scripts/run_local.ps1
```

### Docker

Build (PowerShell):

```powershell
docker build -t local/ip-address-tracker:dev -f deployments\docker\Dockerfile .
```

Run:

```powershell
# Note: container port depends on Dockerfile EXPOSE; adjust host port mapping accordingly.
docker run -p 8081:8081 local/ip-address-tracker:dev
```

### WSL/Linux

```bash
./scripts/build_docker.sh -v dev -r local -a ip-address-tracker
docker run -p 8081:8081 local/ip-address-tracker:dev
```

If you built inside WSL but run from PowerShell, ensure both use the same Docker context or rebuild with `--load` when using buildx.

## Client IP Detection

The service extracts client IP using common proxy headers:

1. `X-Forwarded-For` (first public IP wins)
2. `X-Real-IP`
3. `CF-Connecting-IP`
4. `True-Client-IP`
5. `X-Client-IP`

Fallback is `RemoteAddr`. Private IPs are ignored in `X-Forwarded-For` (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, loopback, link-local, RFC4193 IPv6, etc.).

## GeoIP

- Uses MaxMind GeoLite2 database when available (`data/GeoLite2-City.mmdb`).
- If not present or lookup fails, returns a safe “Unknown” location with timezone `UTC`.

## Notes

- The application uses Echo for routing but wraps existing `net/http` handlers to preserve signatures.
- `OPTIONS /api/v1/data` is handled by the same `HandleData` for simple CORS support.
- Startup logs include dynamic hostname and port.
- For OpenShift builds with restricted egress, consider vendoring (`go mod vendor`) or setting `GOPROXY` to an internal proxy.

## License

Proprietary. Internal use only.
