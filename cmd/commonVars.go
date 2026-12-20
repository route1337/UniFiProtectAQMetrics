/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package cmd

import (
	"runtime"
	"time"
)

// The version string should be updated before any merge to main
var shortVersion = "0.1.0"
var projectMaintainer = "Route 1337 LLC"
var projectLicense = "MIT"
var functionHelpShort = "Prometheus metrics for UniFi Protect Air Quality sensors"
var functionHelpLong = `This tool polls a local UniFi Protect console for air quality sensor readings
(CO2, temperature, humidity, and more) and serves them as Prometheus metrics.`
var buildArch = runtime.GOARCH

// configFilePath The path of the settings file, which is set by a flag
var configFilePath string

// readingLifetimePolls The number of polling intervals that readings are served for before they count as stale
var readingLifetimePolls = 3

// minimumLoginRetryDelay The shortest wait after a failed login, so a wrong password can't lock the user out
var minimumLoginRetryDelay = time.Minute

// maximumLoginRetryDelay The longest wait after repeated failed logins, unless the polling interval is longer
var maximumLoginRetryDelay = time.Hour
