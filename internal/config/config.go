package config

import (
	"os"
	"strconv"
	"time"

	log "github.com/sirupsen/logrus"
)

type Config struct {
	LiveKit    LiveKit
	Prometheus Prometheus
}

type LiveKit struct {
	Host        string
	APIKey      string
	APISecret   string
	HealthCheck HealthCheck
}

type Prometheus struct {
	Enabled       bool
	ListenAddress string
}

type HealthCheck struct {
	Interval           time.Duration
	AbortBootOnFailure bool
}

func Load() *Config {
	return &Config{
		LiveKit: LiveKit{
			Host:      getEnv("LIVEKIT_HOST", "ws://localhost:7880"),
			APIKey:    getEnv("LIVEKIT_API_KEY", ""),
			APISecret: getEnv("LIVEKIT_API_SECRET", ""),
			HealthCheck: HealthCheck{
				Interval:           getEnvDuration("HEALTHCHECK_INTERVAL", 1*time.Minute),
				AbortBootOnFailure: getEnvBool("HEALTHCHECK_ABORT_BOOT_ON_FAILURE", false),
			},
		},
		Prometheus: Prometheus{
			Enabled:       getEnvBool("PROMETHEUS_ENABLED", true),
			ListenAddress: getEnv("PROMETHEUS_LISTEN_ADDRESS", "127.0.0.1:3201"),
		},
	}
}

func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	valStr := getEnv(key, "")
	if valStr == "" {
		return defaultVal
	}
	val, err := time.ParseDuration(valStr)
	if err != nil {
		log.WithError(err).Fatalf("invalid format for %s", key)
	}
	return val
}

func getEnvBool(key string, defaultVal bool) bool {
	valStr := getEnv(key, "")
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.ParseBool(valStr)
	if err != nil {
		log.WithError(err).Fatalf("invalid format for %s", key)
	}
	return val
}
