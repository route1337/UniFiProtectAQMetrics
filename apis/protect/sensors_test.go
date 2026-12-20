/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package protect

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetAirQualitySensors validates that GetAirQualitySensors returns only air quality sensors with their readings intact
func TestGetAirQualitySensors(t *testing.T) {
	// Create a mock console with two air quality sensors, one of them broken, and a door sensor
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return the list of sensors
		if r.Method == http.MethodGet && r.URL.Path == "/proxy/protect/api/sensors" {
			if r.Header.Get("User-Agent") != userAgent {
				t.Errorf("Expected User-Agent to be '%s', but got '%s'", userAgent, r.Header.Get("User-Agent"))
			}
			_, _ = w.Write([]byte(`[
  {
    "id": "initech-01", "name": "Storage Room B", "type": "UP-AirQuality", "modelKey": "sensor", "state": "CONNECTED",
    "stats": {"humidity": {"value": null, "status": "unknown"}, "temperature": {"value": null, "status": "unknown"}},
    "airQuality": {
      "co2": {"value": 1999, "status": "high"},
      "temperature": {"value": 25.5, "status": "safe"},
      "humidity": {"value": null, "status": "unknown"},
      "vape": {"value": 0, "status": "safe"}
    }
  },
  {"id": "initech-02", "name": "Bill's Office", "type": "UP-AirQuality", "state": "DISCONNECTED", "airQuality": null},
  {"id": "initech-03", "name": "Server Closet Door", "type": "UFP-SENSE", "state": "CONNECTED"}
]`))
			return
		}
		// Return a 404 if the request doesn't match any of the above
		t.Errorf("Mock server received unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}))
	defer mockConsole.Close()

	sensors, err := GetAirQualitySensors(mockConsole.URL, mockConsole.Client())
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(sensors) != 2 {
		t.Fatalf("Expected the number of sensors to be '2', but got '%d'", len(sensors))
	}
	if !sensors[0].IsConnected() {
		t.Errorf("Expected %s to be connected, but its state is '%s'", sensors[0].Name, sensors[0].State)
	}
	// The broken sensor is still listed, so it can be reported as disconnected
	if sensors[1].ID != "initech-02" || sensors[1].IsConnected() {
		t.Errorf("Expected 'initech-02' to be listed as disconnected, but got '%s' with state '%s'", sensors[1].ID, sensors[1].State)
	}
	if sensors[0].ID != "initech-01" {
		t.Errorf("Expected ID to be '%s', but got '%s'", "initech-01", sensors[0].ID)
	}
	if sensors[0].Name != "Storage Room B" {
		t.Errorf("Expected name to be '%s', but got '%s'", "Storage Room B", sensors[0].Name)
	}
	if sensors[0].State != "CONNECTED" {
		t.Errorf("Expected state to be '%s', but got '%s'", "CONNECTED", sensors[0].State)
	}

	// Check that a real 0 and a missing measurement are told apart
	wantReadings := map[string]float64{"co2": 1999, "temperature": 25.5, "vape": 0}
	for measurement, wantValue := range wantReadings {
		gotValue := sensors[0].AirQuality[measurement].Value
		if gotValue == nil {
			t.Errorf("Expected %s to be '%v', but got no value", measurement, wantValue)
		} else if *gotValue != wantValue {
			t.Errorf("Expected %s to be '%v', but got '%v'", measurement, wantValue, *gotValue)
		}
	}
	if humidityValue := sensors[0].AirQuality["humidity"].Value; humidityValue != nil {
		t.Errorf("Expected humidity to have no value, but got '%v'", *humidityValue)
	}
}

// TestGetAirQualitySensors_Errors validates that GetAirQualitySensors returns an error for responses it can't use
func TestGetAirQualitySensors_Errors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantOutput string
	}{
		{name: "No session", statusCode: http.StatusUnauthorized, body: "", wantOutput: ErrSessionExpired.Error()},
		{name: "No access to Protect", statusCode: http.StatusForbidden, body: "", wantOutput: "not allowed to view protect"},
		{name: "Console is broken", statusCode: http.StatusInternalServerError, body: "PC LOAD LETTER", wantOutput: "status 500: PC LOAD LETTER"},
		{name: "Not JSON", statusCode: http.StatusOK, body: "<html>Is this good for the company?</html>", wantOutput: "failed to decode"},
		{name: "No sensors at all", statusCode: http.StatusOK, body: "[]", wantOutput: "no air quality sensors"},
		{name: "Readings were renamed", statusCode: http.StatusOK, body: `[{"id": "initech-01", "type": "UP-AirQuality", "state": "CONNECTED", "airStuff": {"co2": {"value": 600}}}]`, wantOutput: "no readings for its connected"},
		{name: "Reading is not a number", statusCode: http.StatusOK, body: `[{"id": "initech-01", "airQuality": {"co2": {"value": "a case of the Mondays"}}}]`, wantOutput: "failed to decode"},
		{name: "Sensor without an ID", statusCode: http.StatusOK, body: `[{"name": "Storage Room B", "airQuality": {"co2": {"value": 600}}}]`, wantOutput: "without an id"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Create a mock console that gives the same response to everything
			mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.statusCode)
				_, _ = w.Write([]byte(test.body))
			}))
			defer mockConsole.Close()

			_, err := GetAirQualitySensors(mockConsole.URL, mockConsole.Client())
			if err == nil {
				t.Fatalf("Expected an error, but got none")
			}
			if !strings.Contains(err.Error(), test.wantOutput) {
				t.Errorf("Expected error to contain '%s', but got '%v'", test.wantOutput, err)
			}
		})
	}
}

// TestGetAirQualitySensors_AllDisconnected validates that GetAirQualitySensors doesn't mistake offline sensors for a changed API
func TestGetAirQualitySensors_AllDisconnected(t *testing.T) {
	// Create a mock console whose only sensor is offline
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"id": "initech-02", "name": "Bill's Office", "type": "UP-AirQuality", "state": "DISCONNECTED", "airQuality": null}]`))
	}))
	defer mockConsole.Close()

	sensors, err := GetAirQualitySensors(mockConsole.URL, mockConsole.Client())
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(sensors) != 1 || sensors[0].IsConnected() {
		t.Errorf("Expected one disconnected sensor, but got '%v'", sensors)
	}
}

// TestPollAirQualitySensors validates that PollAirQualitySensors reuses its session and logs in again only once it expires
func TestPollAirQualitySensors(t *testing.T) {
	loginCallCount := 0 // Count of times the login API is called
	validSession := ""  // The session cookie the mock console currently accepts
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Accept the login and hand out a new session cookie each time
		if r.Method == http.MethodPost && r.URL.Path == "/api/auth/login" {
			loginCallCount++
			validSession = strings.Repeat("flair-", loginCallCount)
			http.SetCookie(w, &http.Cookie{Name: "TOKEN", Value: validSession, Path: "/", Secure: true})
			return
		}
		// Return the sensors only when the request has the current session cookie
		if r.Method == http.MethodGet && r.URL.Path == "/proxy/protect/api/sensors" {
			sessionCookie, err := r.Cookie("TOKEN")
			if err != nil || sessionCookie.Value != validSession {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`[{"id": "initech-01", "name": "Storage Room B", "airQuality": {"co2": {"value": 600}}}]`))
			return
		}
		// Return a 404 if the request doesn't match any of the above
		t.Errorf("Mock server received unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}))
	defer mockConsole.Close()
	testClient, err := CreateClient()
	if err != nil {
		t.Fatalf("Failed to create the client: %v", err)
	}
	testClient.Transport = mockConsole.Client().Transport

	// Poll several times, and expire the session before the last one
	wantLoginCounts := []int{1, 1, 1, 2}
	for pollIndex, wantLoginCount := range wantLoginCounts {
		if pollIndex == len(wantLoginCounts)-1 {
			validSession = "expired-by-the-bobs"
		}
		sensors, err := PollAirQualitySensors(mockConsole.URL, testClient, "mwaddams", "RedSwinglineStapler")
		if err != nil {
			t.Fatalf("Expected no error from poll %d, but got: %v", pollIndex+1, err)
		}
		if len(sensors) != 1 {
			t.Errorf("Expected the number of sensors to be '1', but got '%d'", len(sensors))
		}
		if loginCallCount != wantLoginCount {
			t.Errorf("Expected the login count after poll %d to be '%d', but got '%d'", pollIndex+1, wantLoginCount, loginCallCount)
		}
	}
}

// TestPollAirQualitySensors_NoLoop validates that PollAirQualitySensors logs in at most once per poll
func TestPollAirQualitySensors_NoLoop(t *testing.T) {
	tests := []struct {
		name            string
		loginStatusCode int
		wantError       error
	}{
		{name: "Login rejected", loginStatusCode: http.StatusUnauthorized, wantError: ErrLoginRejected},
		{name: "Login accepted but the session never works", loginStatusCode: http.StatusOK, wantError: ErrSessionExpired},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loginCallCount := 0 // Count of times the login API is called
			mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Answer the login with the status being tested
				if r.URL.Path == "/api/auth/login" {
					loginCallCount++
					w.WriteHeader(test.loginStatusCode)
					return
				}
				// Refuse everything else
				w.WriteHeader(http.StatusUnauthorized)
			}))
			defer mockConsole.Close()

			_, err := PollAirQualitySensors(mockConsole.URL, mockConsole.Client(), "mwaddams", "RedSwinglineStapler")
			if !errors.Is(err, test.wantError) {
				t.Errorf("Expected error to be '%v', but got '%v'", test.wantError, err)
			}
			if loginCallCount != 1 {
				t.Errorf("Expected the login count to be '1', but got '%d'", loginCallCount)
			}
		})
	}
}
