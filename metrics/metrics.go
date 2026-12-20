/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package metrics

import (
	"fmt"
	"github.com/route1337/UniFiProtectAQMetrics/apis/protect"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// RegisterMetrics registers every metric, and labels them all with the console's name if it has one.
// This can't be done in init() because the name comes from the settings file. Call it before serving or gathering metrics.
func RegisterMetrics(consoleName string) {
	// Start from an empty registry so calling this again replaces the name instead of failing
	MetricsRegistry = prometheus.NewRegistry()
	var metricsRegisterer prometheus.Registerer = MetricsRegistry
	if consoleName != "" {
		metricsRegisterer = prometheus.WrapRegistererWith(prometheus.Labels{consoleLabel: consoleName}, MetricsRegistry)
	}
	metricsRegisterer.MustRegister(PollsTotal, PollFailuresTotal, airQualityCollector)
}

// UpdateSensors replaces the sensors being served with those from a good poll, and stops serving them after the given lifetime
func UpdateSensors(sensors []protect.Sensor, lifetime time.Duration) {
	airQualityCollector.mutex.Lock()
	defer airQualityCollector.mutex.Unlock()

	// Key the sensors by ID, since serving the same ID twice would break every metric
	updatedSensors := make(map[string]protect.Sensor, len(sensors))
	for _, sensor := range sensors {
		updatedSensors[sensor.ID] = sensor
		// Warn once when a connected sensor drops a reading, since that could mean the API has changed
		previousSensor := airQualityCollector.sensors[sensor.ID]
		for _, knownMeasurement := range measurements {
			hadValue := previousSensor.AirQuality[knownMeasurement.protectName].Value != nil
			hasValue := sensor.AirQuality[knownMeasurement.protectName].Value != nil
			if sensor.IsConnected() && hadValue && !hasValue {
				log.Printf("Warning: sensor %s (%s) has stopped reporting %s", sensor.Name, sensor.ID, knownMeasurement.protectName)
			}
		}
	}

	airQualityCollector.sensors = updatedSensors
	airQualityCollector.lastUpdate = time.Now()
	airQualityCollector.expiresAt = airQualityCollector.lastUpdate.Add(lifetime)
}

// Describe sends the description of every sensor metric to Prometheus
func (collector *sensorCollector) Describe(descriptions chan<- *prometheus.Desc) {
	descriptions <- lastSuccessDescription
	descriptions <- sensorInfoDescription
	descriptions <- sensorConnectedDescription
	for _, knownMeasurement := range measurements {
		descriptions <- knownMeasurement.description
	}
}

// Collect sends the current value of every sensor metric to Prometheus
func (collector *sensorCollector) Collect(collectedMetrics chan<- prometheus.Metric) {
	collector.mutex.Lock()
	defer collector.mutex.Unlock()

	// There is nothing to serve until the first good poll
	if collector.lastUpdate.IsZero() {
		return
	}
	// This is served even after the readings expire, so alerts can be based on it
	collectedMetrics <- prometheus.MustNewConstMetric(lastSuccessDescription, prometheus.GaugeValue, float64(collector.lastUpdate.Unix()))

	// Old readings look just like current ones in a graph, so a gap is better
	if time.Now().After(collector.expiresAt) {
		return
	}
	for sensorID, sensor := range collector.sensors {
		collectedMetrics <- prometheus.MustNewConstMetric(sensorInfoDescription, prometheus.GaugeValue, 1, sensorID, sensor.Name)
		// Protect can keep the last readings of a disconnected sensor, so don't serve them as current
		if !sensor.IsConnected() {
			collectedMetrics <- prometheus.MustNewConstMetric(sensorConnectedDescription, prometheus.GaugeValue, 0, sensorID)
			continue
		}
		collectedMetrics <- prometheus.MustNewConstMetric(sensorConnectedDescription, prometheus.GaugeValue, 1, sensorID)
		for _, knownMeasurement := range measurements {
			// Leave out a reading without a value instead of serving it as 0
			readingValue := sensor.AirQuality[knownMeasurement.protectName].Value
			if readingValue == nil {
				continue
			}
			collectedMetrics <- prometheus.MustNewConstMetric(knownMeasurement.description, prometheus.GaugeValue, *readingValue, sensorID)
		}
	}
}

// createMetricsHandler creates the HTTP handler that serves the registry at /metrics
func createMetricsHandler() http.Handler {
	metricsHandler := http.NewServeMux()
	metricsHandler.Handle("GET /metrics", promhttp.HandlerFor(MetricsRegistry, promhttp.HandlerOpts{ErrorLog: log.Default()}))
	return metricsHandler
}

// ServeMetrics serves the metrics on every interface, and only returns if the server fails
func ServeMetrics(port int) error {
	metricsServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           createMetricsHandler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := metricsServer.ListenAndServe(); err != nil {
		return fmt.Errorf("failed to serve metrics: %w", err)
	}
	return nil
}
