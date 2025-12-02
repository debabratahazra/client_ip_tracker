package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/config"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/handlers"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/middleware"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/internal/services"
	"gitlab.intra.infineon.com/ifx/idc/Auditlog-Service/idcsa-ip-address-test/pkg/logger"
	"gopkg.in/yaml.v3"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting IP Tracker Service...")

	// Load configuration from YAML via auto-discovery (overrides any existing env)
	if err := loadEnvFromAnyConfig(log); err != nil {
		log.Warnf("Failed to load any config.yaml: %v", err)
	}

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Diagnostic: show relevant env values influencing port
	log.Infof("ENV SERVER_PORT=%s PORT=%s", os.Getenv("SERVER_PORT"), os.Getenv("PORT"))

	// Fallback override: if LoadConfig did not pick up SERVER_PORT env, force it
	if sp := os.Getenv("SERVER_PORT"); sp != "" {
		if p, err := strconv.Atoi(sp); err == nil {
			if cfg.Server.Port != p {
				log.Warnf("Config loader ignored SERVER_PORT; overriding %d -> %d", cfg.Server.Port, p)
				cfg.Server.Port = p
			}
		} else {
			log.Warnf("Invalid SERVER_PORT value '%s': %v", sp, err)
		}
	}

	// Initialize GeoIP service
	var geoIPService services.GeoIPServiceInterface
	// Normalize GeoIP DB path to avoid missing separators like ".dataGeoLite2-City.mmdb"
	dbPath := normalizeGeoIPPath(cfg.GeoIPDBPath)
	realGeo, err := services.NewGeoIPService(dbPath)
	if err != nil {
		log.Warnf("GeoIP service initialization failed: %v", err)
		geoIPService = services.NewMockGeoIPService()
	} else {
		log.Printf("GeoIP service initialized with DB: %s", dbPath)
		geoIPService = realGeo
	}
	defer geoIPService.Close()

	// Initialize storage service (could be DB, Redis, etc.)
	storageService := services.NewStorageService(log)

	// Initialize handlers
	dataHandler := handlers.NewDataHandler(log, geoIPService, storageService)
	healthHandler := handlers.NewHealthHandler(log)

	// Setup router
	router := setupRouter(dataHandler, healthHandler, log)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		// Resolve hostname for display
		host := "localhost"
		if hn, err := os.Hostname(); err == nil && hn != "" {
			host = hn
		}
		log.Infof("Server starting on port %d", cfg.Server.Port)
		log.Infof("Server listening at http://%s:%d", host, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	gracefulShutdown(srv, log)
}

func setupRouter(dataHandler *handlers.DataHandler, healthHandler *handlers.HealthHandler, log *logger.Logger) http.Handler {
	e := echo.New()

	// Echo built-in middleware
	e.Use(echomw.Recover())
	e.Use(echomw.Logger())
	e.Use(echomw.CORS())

	// Custom middleware: extract client IP and put into request context
	// This enables handlers to call middleware.GetClientIPFromContext(r.Context()).
	e.Use(echo.WrapMiddleware(middleware.IPMiddleware(log)))

	// API routes (wrap existing net/http handlers)
	api := e.Group("/api/v1")
	api.POST("/data", echo.WrapHandler(http.HandlerFunc(dataHandler.HandleData)))
	api.OPTIONS("/data", echo.WrapHandler(http.HandlerFunc(dataHandler.HandleData)))
	api.GET("/data/:id", echo.WrapHandler(http.HandlerFunc(dataHandler.GetData)))
	api.GET("/stats", echo.WrapHandler(http.HandlerFunc(dataHandler.GetStats)))

	// Health routes
	e.GET("/health", echo.WrapHandler(http.HandlerFunc(healthHandler.Health)))
	e.GET("/ready", echo.WrapHandler(http.HandlerFunc(healthHandler.Ready)))
	e.GET("/live", echo.WrapHandler(http.HandlerFunc(healthHandler.Live)))

	// Metrics
	e.GET("/metrics", echo.WrapHandler(handlers.MetricsHandler()))

	return e
}

func gracefulShutdown(srv *http.Server, log *logger.Logger) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Server is shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exited properly")
}

// normalizeGeoIPPath ensures the GeoIP DB path uses proper separators and is relative to the repo root when needed.
func normalizeGeoIPPath(p string) string {
	fmt.Printf("Normalizing GeoIP DB path arg: '%s'\n", p)
	if p == "" {
		path := filepath.FromSlash("data/GeoLite2-City.mmdb")
		fmt.Printf("Normalized GeoIP DB path: '%s'\n", path)
		return path
	}
	// Fix common mistakes like missing slash after dot or between folder and file
	// e.g., ".dataGeoLite2-City.mmdb" -> "./data/GeoLite2-City.mmdb"
	if p == ".dataGeoLite2-City.mmdb" || p == "dataGeoLite2-City.mmdb" {
		path := filepath.FromSlash("./data/GeoLite2-City.mmdb")
		fmt.Printf("Normalized GeoIP DB path: '%s'\n", path)
		return path
	}
	// If it contains "data" and filename without separator, add one
	if p == ".data/GeoLite2-City.mmdb" { // rare variant
		path := filepath.FromSlash("./data/GeoLite2-City.mmdb")
		fmt.Printf("Normalized GeoIP DB path: '%s'\n", path)
		return path
	}
	// Normalize slashes for current OS
	fmt.Printf("Normalized GeoIP DB path: '%s'\n", filepath.FromSlash(p))
	return filepath.FromSlash(p)
}

// loadEnvFromYAML reads a YAML config and sets environment variables only when they are not already set.
// Expected YAML structure:
// server:
//
//	port: 8080
//	readTimeout: 15
//	writeTimeout: 15
//	idleTimeout: 60
//
// geoIPDBPath: ./data/GeoLite2-City.mmdb
func loadEnvFromYAML(path string, log *logger.Logger) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var cfg struct {
		Server struct {
			Port         int `yaml:"port"`
			ReadTimeout  int `yaml:"readTimeout"`
			WriteTimeout int `yaml:"writeTimeout"`
			IdleTimeout  int `yaml:"idleTimeout"`
		} `yaml:"server"`
		GeoIPDBPath string `yaml:"geoIPDBPath"`
	}
	dec := yaml.NewDecoder(f)
	if err := dec.Decode(&cfg); err != nil {
		return err
	}

	// Helper to set env (override any existing env with YAML values)
	setEnv := func(key, val string) {
		if val != "" {
			os.Setenv(key, val)
		}
	}

	// Map YAML fields to environment variables expected by LoadConfig()
	setEnv("SERVER_PORT", fmt.Sprintf("%d", cfg.Server.Port))
	setEnv("SERVER_READ_TIMEOUT", fmt.Sprintf("%d", cfg.Server.ReadTimeout))
	setEnv("SERVER_WRITE_TIMEOUT", fmt.Sprintf("%d", cfg.Server.WriteTimeout))
	setEnv("SERVER_IDLE_TIMEOUT", fmt.Sprintf("%d", cfg.Server.IdleTimeout))
	// Normalize the path before setting
	if cfg.GeoIPDBPath != "" {
		setEnv("GEOIP_DB_PATH", normalizeGeoIPPath(cfg.GeoIPDBPath))
	}

	log.Infof("Loaded configuration from %s (env applied)", path)
	return nil
}

// loadEnvFromAnyConfig attempts to locate a configuration YAML file in several common locations:
// 1. Explicit CONFIG_FILE env var
// 2. Working directory: config.yaml
// 3. internal/config/config.yaml relative to CWD
// 4. Relative to the executable directory
func loadEnvFromAnyConfig(log *logger.Logger) error {
	candidates := []string{}
	if explicit := os.Getenv("CONFIG_FILE"); explicit != "" {
		candidates = append(candidates, explicit)
	}
	candidates = append(candidates,
		"config.yaml",
		"internal/config/config.yaml",
	)

	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	for _, c := range []string{"config.yaml", "internal/config/config.yaml"} {
		candidates = append(candidates, filepath.Join(exeDir, c))
	}

	var firstErr error
	for _, cand := range candidates {
		if cand == "" {
			continue
		}
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			log.Infof("Using configuration file: %s", cand)
			return loadEnvFromYAML(cand, log)
		} else if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			log.Debugf("Config candidate not usable: %s (%v)", cand, err)
		}
	}

	if firstErr == nil {
		firstErr = errors.New("no configuration file found in candidates")
	}
	return firstErr
}
