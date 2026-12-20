/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package protect

import "errors"

// Reading A single air quality measurement as Protect reports it
type Reading struct {
	Value  *float64 `json:"value"` // Protect sends null when it has no measurement, which must not be mistaken for 0
	Status string   `json:"status"`
}

// Sensor An air quality sensor and its latest readings, keyed by Protect's name for each measurement (such as co2)
type Sensor struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Type       string             `json:"type"`
	State      string             `json:"state"`
	AirQuality map[string]Reading `json:"airQuality"`
}

// ErrSessionExpired The console refused a request because there is no valid login session
var ErrSessionExpired = errors.New("the protect session is missing or has expired")

// ErrLoginRejected The console refused the username and password
var ErrLoginRejected = errors.New("the console rejected the username and password")

// ErrLoginRateLimited The console is refusing logins because there have been too many of them
var ErrLoginRateLimited = errors.New("the console is rate limiting logins")

// userAgent Identify this tool to REST APIs
var userAgent = "UniFiProtectAQMetrics"

// airQualitySensorType The type Protect gives to its air quality sensors
var airQualitySensorType = "UP-AirQuality"

// connectedState The state Protect gives to a sensor that is online
var connectedState = "CONNECTED"

// maximumErrorBody The most bytes of a failed response to repeat in an error
var maximumErrorBody int64 = 1024
