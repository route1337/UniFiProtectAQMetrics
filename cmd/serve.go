/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package cmd

import (
	"context"
	"github.com/route1337/UniFiProtectAQMetrics/apis/protect"
	"github.com/route1337/UniFiProtectAQMetrics/metrics"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Poll the console and serve the metrics.",
	Long:  `Poll the UniFi Protect console on an interval, and serve the air quality readings as Prometheus metrics.`,
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		serve()
	},
}

// init Register the serve command
func init() {
	rootCmd.AddCommand(serveCmd)
}

// serve polls the console and serves the metrics until the process is told to stop
func serve() {
	settings := pullSettings()
	pollingInterval := time.Duration(settings.Polling.Interval) * time.Second
	protectClient, err := protect.CreateClient()
	if err != nil {
		log.Fatal(err)
	}

	// Label the metrics before anything can be served or counted
	metrics.RegisterMetrics(settings.Protect.Name)

	// Stop cleanly on Ctrl+C or when the container is stopped
	stopContext, stopNotifying := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopNotifying()

	// Serve the metrics in the background. The tool is useless without them, so a failure stops it
	go func() {
		log.Fatal(metrics.ServeMetrics(settings.Metrics.Port))
	}()
	log.Printf("Serving metrics on port %d and polling %s every %s", settings.Metrics.Port, settings.Protect.URL, pollingInterval)

	failedLogins := 0 // Count of failed logins in a row
	for {
		// Poll in the background so a slow console can't hold up a shutdown
		pollResult := make(chan error, 1)
		go func() {
			pollResult <- pollCycle(settings, protectClient)
		}()
		select {
		case <-stopContext.Done():
			log.Printf("Shutting down")
			return
		case err := <-pollResult:
			if isFailedLogin(err) {
				failedLogins++
			} else {
				failedLogins = 0
			}
		}

		// Wait for the next poll
		pollDelay := getPollDelay(pollingInterval, failedLogins)
		if failedLogins > 0 {
			log.Printf("Warning: login has failed %d times in a row. Waiting %s before trying again", failedLogins, pollDelay)
		}
		select {
		case <-stopContext.Done():
			log.Printf("Shutting down")
			return
		case <-time.After(pollDelay):
		}
	}
}
