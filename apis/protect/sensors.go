/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package protect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// IsConnected returns whether the console can currently reach the sensor
func (sensor Sensor) IsConnected() bool {
	return sensor.State == connectedState
}

// GetAirQualitySensors gets every air quality sensor and its latest readings from the console, using an existing session
func GetAirQualitySensors(apiBase string, protectClient *http.Client) ([]Sensor, error) {
	// Craft the API URL and set up a Context
	apiContext, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	sensorsRequest, err := http.NewRequestWithContext(apiContext, http.MethodGet, apiBase+"/proxy/protect/api/sensors", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create the sensors request: %w", err)
	}
	sensorsRequest.Header.Set("User-Agent", userAgent)

	// Send the sensors request
	sensorsResponse, err := protectClient.Do(sensorsRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to send the sensors request: %w", err)
	}
	defer func() {
		if err := sensorsResponse.Body.Close(); err != nil {
			log.Printf("Warning: failed to close sensorsResponse body: %v", err)
		}
	}()

	// The console returns a 401 when there is no session or it has expired
	if sensorsResponse.StatusCode == http.StatusUnauthorized {
		return nil, ErrSessionExpired
	}
	// The console returns a 403 when the user is logged in but has no access to Protect
	if sensorsResponse.StatusCode == http.StatusForbidden {
		return nil, errors.New("the user is not allowed to view protect")
	}
	if sensorsResponse.StatusCode != http.StatusOK {
		errorBody, err := io.ReadAll(io.LimitReader(sensorsResponse.Body, maximumErrorBody))
		if err != nil {
			return nil, fmt.Errorf("api request failed with status %d and an unreadable body: %w", sensorsResponse.StatusCode, err)
		}
		return nil, fmt.Errorf("api request failed with status %d: %s", sensorsResponse.StatusCode, string(errorBody))
	}

	// Decode the JSON response, which lists every kind of sensor
	var allSensors []Sensor
	if err := json.NewDecoder(sensorsResponse.Body).Decode(&allSensors); err != nil {
		return nil, fmt.Errorf("failed to decode the sensors response: %w", err)
	}

	// Keep only the air quality sensors, even one without readings so it can be reported as disconnected
	var airQualitySensors []Sensor
	sensorsWithReadings := 0      // Count of sensors with at least one reading
	connectedWithoutReadings := 0 // Count of sensors that are online but have nothing to report
	for _, sensor := range allSensors {
		hasReadings := len(sensor.AirQuality) > 0
		if !hasReadings && sensor.Type != airQualitySensorType {
			continue
		}
		// The ID is what ties a sensor's history together, so a sensor is useless without one
		if sensor.ID == "" {
			return nil, errors.New("the console returned an air quality sensor without an id")
		}
		if hasReadings {
			sensorsWithReadings++
		} else {
			log.Printf("Warning: sensor %s (%s) has no air quality readings. Its state is %s", sensor.Name, sensor.ID, sensor.State)
			if sensor.IsConnected() {
				connectedWithoutReadings++
			}
		}
		airQualitySensors = append(airQualitySensors, sensor)
	}

	// Finding no sensors should never pass for a good poll
	if len(airQualitySensors) == 0 {
		return nil, errors.New("the console returned no air quality sensors")
	}
	// Sensors that are online but have no readings between them mean the API has probably changed
	if sensorsWithReadings == 0 && connectedWithoutReadings > 0 {
		return nil, errors.New("the console returned no readings for its connected air quality sensors")
	}
	return airQualitySensors, nil
}

// PollAirQualitySensors gets every air quality sensor, logging in first only when the session is missing or has expired
func PollAirQualitySensors(apiBase string, protectClient *http.Client, username string, password string) ([]Sensor, error) {
	// Try the existing session first, since the console limits how often a user can log in
	sensors, err := GetAirQualitySensors(apiBase, protectClient)
	if !errors.Is(err, ErrSessionExpired) {
		return sensors, err
	}

	// Log in and try once more. A second refusal is returned instead of looping
	log.Printf("No valid session with the console. Logging in as %s", username)
	if err := LoginToConsole(apiBase, protectClient, username, password); err != nil {
		return nil, fmt.Errorf("failed to log in to the console: %w", err)
	}
	return GetAirQualitySensors(apiBase, protectClient)
}
