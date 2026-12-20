/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package cmd

import (
	"errors"
	"github.com/route1337/UniFiProtectAQMetrics/apis/protect"
	"github.com/route1337/UniFiProtectAQMetrics/apis/upaqmetrics_settings"
	"github.com/route1337/UniFiProtectAQMetrics/metrics"
	"log"
	"net/http"
	"time"
)

// pollCycle polls the console once and updates the metrics with the result
func pollCycle(settings upaqmetrics_settings.UPAQMConfig, protectClient *http.Client) error {
	metrics.PollsTotal.Inc()
	sensors, err := protect.PollAirQualitySensors(settings.Protect.URL, protectClient, settings.Protect.Username, settings.Protect.Password)
	if err != nil {
		// The last readings are left alone, since they expire by themselves if the polls keep failing
		metrics.PollFailuresTotal.Inc()
		log.Printf("Warning: failed to poll the console: %v", err)
		return err
	}

	// Serve the readings for a few polling intervals, so one failed poll doesn't leave a gap
	readingLifetime := time.Duration(settings.Polling.Interval*readingLifetimePolls) * time.Second
	metrics.UpdateSensors(sensors, readingLifetime)
	log.Printf("Updated the metrics for %d air quality sensors", len(sensors))
	return nil
}

// isFailedLogin returns whether a poll failed because the console refused the login
func isFailedLogin(pollError error) bool {
	return errors.Is(pollError, protect.ErrLoginRejected) || errors.Is(pollError, protect.ErrLoginRateLimited)
}

// getPollDelay returns how long to wait before the next poll, which doubles with each failed login in a row
func getPollDelay(pollingInterval time.Duration, failedLogins int) time.Duration {
	if failedLogins == 0 {
		return pollingInterval
	}
	// Never retry a login sooner than a normal poll, even when the polling interval is longer than the maximum
	pollDelay := max(pollingInterval, minimumLoginRetryDelay)
	longestDelay := max(pollingInterval, maximumLoginRetryDelay)
	for range failedLogins - 1 {
		pollDelay *= 2
		// Stop at the maximum so the delay can't overflow
		if pollDelay >= longestDelay {
			return longestDelay
		}
	}
	return pollDelay
}
