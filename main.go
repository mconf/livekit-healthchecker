package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bigbluebutton/bbb-webrtc-recorder/lk-healthcheck/internal/appstats"
	"github.com/bigbluebutton/bbb-webrtc-recorder/lk-healthcheck/internal/config"
	"github.com/bigbluebutton/bbb-webrtc-recorder/lk-healthcheck/internal/health"
	log "github.com/sirupsen/logrus"
)

func main() {
	cfg := config.Load()
	log.SetLevel(log.InfoLevel)
	log.WithField("host", cfg.LiveKit.Host).
		WithField("healthcheckInterval", cfg.LiveKit.HealthCheck.Interval).
		WithField("abortBootOnFailure", cfg.LiveKit.HealthCheck.AbortBootOnFailure).
		WithField("prometheusEnabled", cfg.Prometheus.Enabled).
		WithField("prometheusListenAddress", cfg.Prometheus.ListenAddress).
		Infof("Starting LiveKit health checker")

	if cfg.Prometheus.Enabled {
		appstats.RegisterMetrics()
		go appstats.ServePromMetrics(cfg.Prometheus)
	}

	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)

	if err := health.CheckConnectivity(cfg.LiveKit); err != nil {
		if cfg.Prometheus.Enabled {
			appstats.SetComponentHealth(false)
		}
		if cfg.LiveKit.HealthCheck.AbortBootOnFailure {
			log.Fatalf("failed to connect to LiveKit: %v", err)
		} else {
			log.Warnf("failed to connect to LiveKit: %v", err)
		}
	} else {
		if cfg.Prometheus.Enabled {
			appstats.SetComponentHealth(true)
		}
		log.Info("LiveKit initial health check passed")
	}

	ticker := time.NewTicker(cfg.LiveKit.HealthCheck.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := health.CheckConnectivity(cfg.LiveKit); err != nil {
				log.Warnf("LiveKit health check failed: %v", err)
				if cfg.Prometheus.Enabled {
					appstats.SetComponentHealth(false)
				}
			} else {
				log.Trace("LiveKit health check succeeded")
				if cfg.Prometheus.Enabled {
					appstats.SetComponentHealth(true)
				}
			}
		case <-sigint:
			log.Info("Shutting down health checker")
			return
		}
	}
}
