package appstats

import (
	"net/http"

	"github.com/bigbluebutton/bbb-webrtc-recorder/lk-healthcheck/internal/config"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	log "github.com/sirupsen/logrus"
)

var (
	ComponentHealth prometheus.Gauge
)

func RegisterMetrics() {
	ComponentHealth = prometheus.NewGauge(prometheus.GaugeOpts{
		Subsystem: "lkh",
		Name:      "component_health",
		Help:      "Health status of LiveKit connectivity (1 = healthy, 0 = unhealthy)",
	})

	prometheus.MustRegister(ComponentHealth)
}

func ServePromMetrics(cfg config.Prometheus) {
	log.WithField("listenAddress", cfg.ListenAddress).Info("Serving Prometheus metrics")
	http.Handle("/metrics", promhttp.Handler())
	if err := http.ListenAndServe(cfg.ListenAddress, nil); err != nil {
		log.WithError(err).Fatal("Failed to serve Prometheus metrics")
	}
}

func SetComponentHealth(healthy bool) {
	var val float64
	if healthy {
		val = 1
	}
	ComponentHealth.Set(val)
}
