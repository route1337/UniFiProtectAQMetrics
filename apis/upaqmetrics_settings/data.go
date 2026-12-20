/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package upaqmetrics_settings

// UPAQMConfig A struct to keep track of known values in config.json
type UPAQMConfig struct {
	Protect struct {
		URL      string `json:"url"`
		Name     string `json:"name,omitempty"`
		Username string `json:"username"`
		Password string `json:"password"`
	} `json:"protect"`
	Polling struct {
		Interval int `json:"interval,omitempty"`
	} `json:"polling,omitempty"`
	Metrics struct {
		Port int `json:"port,omitempty"`
	} `json:"metrics,omitempty"`
}

// defaultPollingInterval The number of seconds between polls when the settings file doesn't set one
var defaultPollingInterval = 300

// minimumPollingInterval Polling more often than this many seconds is refused so the console isn't flooded with requests
var minimumPollingInterval = 10

// defaultMetricsPort The port to serve metrics on when the settings file doesn't set one
var defaultMetricsPort = 9090
