/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package cmd

import (
	"errors"
	"fmt"
	"github.com/route1337/UniFiProtectAQMetrics/apis/protect"
	"github.com/route1337/UniFiProtectAQMetrics/apis/upaqmetrics_settings"
	"github.com/route1337/UniFiProtectAQMetrics/metrics"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestPollCycle validates that pollCycle counts every poll and keeps the last readings when one fails
func TestPollCycle(t *testing.T) {
	consoleIsBroken := false
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Fail everything while the console is broken
		if consoleIsBroken {
			http.Error(w, "PC LOAD LETTER", http.StatusInternalServerError)
			return
		}
		// Return the list of sensors
		if r.Method == http.MethodGet && r.URL.Path == "/proxy/protect/api/sensors" {
			_, _ = w.Write([]byte(`[{"id": "initech-01", "name": "Storage Room B", "type": "UP-AirQuality", "state": "CONNECTED", "airQuality": {"co2": {"value": 1999}}}]`))
			return
		}
		// Return a 404 if the request doesn't match any of the above
		t.Errorf("Mock server received unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}))
	defer mockConsole.Close()

	metrics.RegisterMetrics("")
	var testConfig upaqmetrics_settings.UPAQMConfig
	testConfig.Protect.URL = mockConsole.URL
	testConfig.Protect.Username = "mwaddams"
	testConfig.Protect.Password = "RedSwinglineStapler"
	testConfig.Polling.Interval = 300

	// Poll once while the console works and once while it's broken
	if err := pollCycle(testConfig, mockConsole.Client()); err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	consoleIsBroken = true
	if err := pollCycle(testConfig, mockConsole.Client()); err == nil {
		t.Errorf("Expected an error from a broken console, but got none")
	}

	// Read back every metric, using the counter's value for counters and the gauge's value for the rest
	metricFamilies, err := metrics.MetricsRegistry.Gather()
	if err != nil {
		t.Fatalf("Failed to gather the metrics: %v", err)
	}
	gotValues := map[string]float64{}
	for _, metricFamily := range metricFamilies {
		gotMetric := metricFamily.GetMetric()[0]
		gotValues[metricFamily.GetName()] = gotMetric.GetCounter().GetValue() + gotMetric.GetGauge().GetValue()
	}
	wantValues := map[string]float64{
		"upaqmetrics_polls_total":         2,
		"upaqmetrics_poll_failures_total": 1,
		"upaqmetrics_co2_ppm":             1999,
	}
	for metricName, wantValue := range wantValues {
		if gotValues[metricName] != wantValue {
			t.Errorf("Expected %s to be '%v', but got '%v'", metricName, wantValue, gotValues[metricName])
		}
	}
}

// TestIsFailedLogin validates that isFailedLogin recognizes only refused logins
func TestIsFailedLogin(t *testing.T) {
	tests := []struct {
		name      string
		pollError error
		want      bool
	}{
		{name: "No error", pollError: nil, want: false},
		{name: "Wrong password", pollError: fmt.Errorf("failed to log in to the console: %w", protect.ErrLoginRejected), want: true},
		{name: "Too many logins", pollError: fmt.Errorf("failed to log in to the console: %w", protect.ErrLoginRateLimited), want: true},
		{name: "Something else", pollError: errors.New("PC LOAD LETTER"), want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isFailedLogin(test.pollError); got != test.want {
				t.Errorf("Expected isFailedLogin() to be '%v', but got '%v'", test.want, got)
			}
		})
	}
}

// TestGetPollDelay validates that getPollDelay backs off after failed logins and stays within its limits
func TestGetPollDelay(t *testing.T) {
	tests := []struct {
		name            string
		pollingInterval time.Duration
		failedLogins    int
		want            time.Duration
	}{
		{name: "Normal poll", pollingInterval: 5 * time.Minute, failedLogins: 0, want: 5 * time.Minute},
		{name: "Fast normal poll", pollingInterval: 10 * time.Second, failedLogins: 0, want: 10 * time.Second},
		{name: "First failure", pollingInterval: 5 * time.Minute, failedLogins: 1, want: 5 * time.Minute},
		{name: "First failure with fast polling", pollingInterval: 10 * time.Second, failedLogins: 1, want: time.Minute},
		{name: "Third failure", pollingInterval: 5 * time.Minute, failedLogins: 3, want: 20 * time.Minute},
		{name: "Reaches the maximum", pollingInterval: 5 * time.Minute, failedLogins: 5, want: time.Hour},
		{name: "A very long weekend of failures", pollingInterval: 5 * time.Minute, failedLogins: 100000, want: time.Hour},
		{name: "Interval longer than the maximum", pollingInterval: 2 * time.Hour, failedLogins: 4, want: 2 * time.Hour},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := getPollDelay(test.pollingInterval, test.failedLogins); got != test.want {
				t.Errorf("Expected delay to be '%s', but got '%s'", test.want, got)
			}
		})
	}
}
