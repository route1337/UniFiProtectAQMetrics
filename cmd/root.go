/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package cmd

import (
	"fmt"
	"github.com/route1337/UniFiProtectAQMetrics/apis/upaqmetrics_settings"
	"log"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "upaqmetrics",
	Short: functionHelpShort,
	Long: fmt.Sprintf(`%s

Version: %s`, functionHelpLong, shortVersion),
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// Cobra prints the error itself, so only the exit code is left to set
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

// init Set the flags that every command inherits
func init() {
	rootCmd.PersistentFlags().StringVar(&configFilePath, "config-path", "/config/config.json", "OPTIONAL: Specify an alternate settings file path.")
}

// pullSettings Loads the settings from file and outputs them
func pullSettings() upaqmetrics_settings.UPAQMConfig {
	// Check if the settings file exists and has the correct mode
	upaqmetrics_settings.CheckForSettingsFile(configFilePath)
	settings, err := upaqmetrics_settings.ReadSettingsFile(configFilePath)
	if err != nil {
		log.Fatal(err)
	}
	return *settings
}
