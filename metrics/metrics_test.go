/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package metrics

import (
	"bytes"
	"github.com/route1337/UniFiProtectAQMetrics/apis/protect"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// TestUpdateSensors validates that UpdateSensors serves every reading from connected sensors and nothing else
func TestUpdateSensors(t *testing.T) {
	RegisterMetrics("")
	// Give Milton's sensor every reading, with a real 0 and one reading without a value
	basementValues := map[string]float64{
		"co2": 1999, "temperature": 25.5, "humidity": 61.2, "aqi": 42, "pm1p0": 1.1, "pm2p5": 2.5,
		"pm4p0": 4.4, "pm10p0": 10.1, "tvoc": 168.19, "voc": 61, "vape": 0,
	}
	basementReadings := map[string]protect.Reading{"nox": {Value: nil, Status: "unknown"}}
	for measurementName, value := range basementValues {
		basementReadings[measurementName] = protect.Reading{Value: &value}
	}
	// Give the disconnected sensor an old reading, which must not be served
	oldValue := 600.0
	UpdateSensors([]protect.Sensor{
		{ID: "initech-01", Name: "Storage Room B", State: "CONNECTED", AirQuality: basementReadings},
		{ID: "initech-02", Name: "Bill's Office", State: "DISCONNECTED", AirQuality: map[string]protect.Reading{"co2": {Value: &oldValue}}},
	}, time.Hour)

	// Scrape the metrics like Prometheus would
	metricsResponse := httptest.NewRecorder()
	createMetricsHandler().ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("Expected status to be '200', but got '%d': %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	metricsBody := metricsResponse.Body.String()

	wantLines := []string{
		`upaqmetrics_co2_ppm{sensor_id="initech-01",sensor_name="Storage Room B"} 1999`,
		`upaqmetrics_temperature_celsius{sensor_id="initech-01",sensor_name="Storage Room B"} 25.5`,
		`upaqmetrics_humidity_percent{sensor_id="initech-01",sensor_name="Storage Room B"} 61.2`,
		`upaqmetrics_air_quality_index{sensor_id="initech-01",sensor_name="Storage Room B"} 42`,
		`upaqmetrics_pm1_0_micrograms_per_cubic_meter{sensor_id="initech-01",sensor_name="Storage Room B"} 1.1`,
		`upaqmetrics_pm2_5_micrograms_per_cubic_meter{sensor_id="initech-01",sensor_name="Storage Room B"} 2.5`,
		`upaqmetrics_pm4_0_micrograms_per_cubic_meter{sensor_id="initech-01",sensor_name="Storage Room B"} 4.4`,
		`upaqmetrics_pm10_0_micrograms_per_cubic_meter{sensor_id="initech-01",sensor_name="Storage Room B"} 10.1`,
		`upaqmetrics_tvoc{sensor_id="initech-01",sensor_name="Storage Room B"} 168.19`,
		`upaqmetrics_voc_index{sensor_id="initech-01",sensor_name="Storage Room B"} 61`,
		`upaqmetrics_vape_index{sensor_id="initech-01",sensor_name="Storage Room B"} 0`,
		`upaqmetrics_sensor_connected{sensor_id="initech-01",sensor_name="Storage Room B"} 1`,
		`upaqmetrics_sensor_connected{sensor_id="initech-02",sensor_name="Bill's Office"} 0`,
		`upaqmetrics_last_successful_poll_timestamp_seconds `,
		`upaqmetrics_polls_total `,
		`upaqmetrics_poll_failures_total `,
	}
	for _, wantLine := range wantLines {
		if !strings.Contains(metricsBody, "\n"+wantLine) {
			t.Errorf("Expected metrics to contain '%s', but got:\n%s", wantLine, metricsBody)
		}
	}
	unwantedTexts := []string{`upaqmetrics_co2_ppm{sensor_id="initech-02"`, "upaqmetrics_nox_index{", "go_goroutines"}
	for _, unwantedText := range unwantedTexts {
		if strings.Contains(metricsBody, unwantedText) {
			t.Errorf("Expected metrics to leave out '%s', but got:\n%s", unwantedText, metricsBody)
		}
	}
}

// TestRegisterMetrics validates that RegisterMetrics labels every metric with the console's name exactly as it was given
func TestRegisterMetrics(t *testing.T) {
	co2Value := 1999.0
	UpdateSensors([]protect.Sensor{
		{ID: "initech-01", Name: "Storage Room B", State: "CONNECTED", AirQuality: map[string]protect.Reading{"co2": {Value: &co2Value}}},
	}, time.Hour)

	tests := []struct {
		name        string
		consoleName string
		wantLines   []string
	}{
		{name: "Named console", consoleName: "InitechSalesFloor", wantLines: []string{
			`upaqmetrics_co2_ppm{nvr="InitechSalesFloor",sensor_id="initech-01",sensor_name="Storage Room B"} 1999`,
			`upaqmetrics_last_successful_poll_timestamp_seconds{nvr="InitechSalesFloor"} `,
			`upaqmetrics_polls_total{nvr="InitechSalesFloor"} `,
			`upaqmetrics_poll_failures_total{nvr="InitechSalesFloor"} `,
		}},
		{name: "Unnamed console", consoleName: "", wantLines: []string{
			`upaqmetrics_co2_ppm{sensor_id="initech-01",sensor_name="Storage Room B"} 1999`,
			`upaqmetrics_polls_total `,
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			RegisterMetrics(test.consoleName)
			metricsResponse := httptest.NewRecorder()
			createMetricsHandler().ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", nil))
			for _, wantLine := range test.wantLines {
				if !strings.Contains(metricsResponse.Body.String(), "\n"+wantLine) {
					t.Errorf("Expected metrics to contain '%s', but got:\n%s", wantLine, metricsResponse.Body.String())
				}
			}
			// No metric should be left without the name, or have the label when there is no name
			for _, metricLine := range strings.Split(strings.TrimSpace(metricsResponse.Body.String()), "\n") {
				hasLabel := strings.Contains(metricLine, `nvr="`)
				if !strings.HasPrefix(metricLine, "#") && hasLabel != (test.consoleName != "") {
					t.Errorf("Expected the nvr label to be present only for a named console, but got '%s'", metricLine)
				}
			}
		})
	}
}

// TestUpdateSensors_Expired validates that expired readings are dropped while the time of the last good poll is kept
func TestUpdateSensors_Expired(t *testing.T) {
	RegisterMetrics("")
	// Use a lifetime in the past so the readings have already expired
	co2Value := 1999.0
	UpdateSensors([]protect.Sensor{
		{ID: "initech-01", Name: "Storage Room B", State: "CONNECTED", AirQuality: map[string]protect.Reading{"co2": {Value: &co2Value}}},
	}, -time.Second)

	metricsResponse := httptest.NewRecorder()
	createMetricsHandler().ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if strings.Contains(metricsResponse.Body.String(), "initech-01") {
		t.Errorf("Expected expired readings to be left out, but got:\n%s", metricsResponse.Body.String())
	}
	if !strings.Contains(metricsResponse.Body.String(), "\nupaqmetrics_last_successful_poll_timestamp_seconds ") {
		t.Errorf("Expected the last successful poll to be kept, but got:\n%s", metricsResponse.Body.String())
	}
}

// TestUpdateSensors_RemovedAndRenamed validates that sensors are replaced, so removed sensors and old names don't linger
func TestUpdateSensors_RemovedAndRenamed(t *testing.T) {
	RegisterMetrics("")
	UpdateSensors([]protect.Sensor{
		{ID: "initech-01", Name: "Milton's Cubicle", State: "CONNECTED"},
		{ID: "initech-02", Name: "Bill's Office", State: "CONNECTED"},
	}, time.Hour)
	UpdateSensors([]protect.Sensor{{ID: "initech-01", Name: "Storage Room B", State: "CONNECTED"}}, time.Hour)

	metricsResponse := httptest.NewRecorder()
	createMetricsHandler().ServeHTTP(metricsResponse, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(metricsResponse.Body.String(), "Storage Room B") {
		t.Errorf("Expected the new name to be served, but got:\n%s", metricsResponse.Body.String())
	}
	for _, unwantedText := range []string{"Milton's Cubicle", "initech-02"} {
		if strings.Contains(metricsResponse.Body.String(), unwantedText) {
			t.Errorf("Expected metrics to leave out '%s', but got:\n%s", unwantedText, metricsResponse.Body.String())
		}
	}
}

// TestUpdateSensors_MissingReading validates that a reading that disappears is logged once and not on every poll
func TestUpdateSensors_MissingReading(t *testing.T) {
	// Capture the log
	var logOutput bytes.Buffer
	log.SetOutput(&logOutput)
	defer log.SetOutput(os.Stderr)

	// Lose the CO2 reading after the first poll
	co2Value := 1999.0
	UpdateSensors([]protect.Sensor{
		{ID: "initech-01", Name: "Storage Room B", State: "CONNECTED", AirQuality: map[string]protect.Reading{"co2": {Value: &co2Value}}},
	}, time.Hour)
	for range 2 {
		UpdateSensors([]protect.Sensor{{ID: "initech-01", Name: "Storage Room B", State: "CONNECTED"}}, time.Hour)
	}

	if warningCount := strings.Count(logOutput.String(), "has stopped reporting co2"); warningCount != 1 {
		t.Errorf("Expected the number of warnings to be '1', but got '%d': %s", warningCount, logOutput.String())
	}
}

// TestServeMetrics_PortInUse validates that ServeMetrics returns an error when it can't listen on its port
func TestServeMetrics_PortInUse(t *testing.T) {
	// Take a port first
	takenPort, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("Failed to listen on a port: %v", err)
	}
	defer func() {
		if err := takenPort.Close(); err != nil {
			t.Errorf("Failed to close the port: %v", err)
		}
	}()

	if err := ServeMetrics(takenPort.Addr().(*net.TCPAddr).Port); err == nil {
		t.Errorf("Expected an error for a port in use, but got none")
	}
}
