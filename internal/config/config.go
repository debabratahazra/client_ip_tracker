package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port         int `yaml:"port"`
		ReadTimeout  int `yaml:"read_timeout"`
		WriteTimeout int `yaml:"write_timeout"`
		IdleTimeout  int `yaml:"idle_timeout"`
	} `yaml:"server"`
	GeoIPDBPath string `yaml:"geoip_db_path"`
	LogLevel    string `yaml:"log_level"`
	Environment string `yaml:"environment"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{}

	// Try to load from file
	configPath := getEnv("CONFIG_PATH", "internal/config/config.yaml")
	if _, err := os.Stat(configPath); err == nil {
		file, err := os.ReadFile(configPath)
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(file, cfg); err != nil {
			return nil, err
		}
	} else {
		fmt.Printf("%s config file not found", configPath)
	}

	// Override with environment variables
	cfg.Server.Port = getEnvAsInt("PORT", cfg.Server.Port)
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}

	cfg.Server.ReadTimeout = getEnvAsInt("READ_TIMEOUT", cfg.Server.ReadTimeout)
	if cfg.Server.ReadTimeout == 0 {
		cfg.Server.ReadTimeout = 15
	}

	cfg.Server.WriteTimeout = getEnvAsInt("WRITE_TIMEOUT", cfg.Server.WriteTimeout)
	if cfg.Server.WriteTimeout == 0 {
		cfg.Server.WriteTimeout = 15
	}

	cfg.Server.IdleTimeout = getEnvAsInt("IDLE_TIMEOUT", cfg.Server.IdleTimeout)
	if cfg.Server.IdleTimeout == 0 {
		cfg.Server.IdleTimeout = 60
	}

	cfg.GeoIPDBPath = getEnv("GEOIP_DB_PATH", cfg.GeoIPDBPath)
	cfg.LogLevel = getEnv("LOG_LEVEL", cfg.LogLevel)
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}

	cfg.Environment = getEnv("ENVIRONMENT", cfg.Environment)
	if cfg.Environment == "" {
		cfg.Environment = "production"
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
