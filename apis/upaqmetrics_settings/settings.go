/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package upaqmetrics_settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
)

// CheckForSettingsFile Check if the settings file exists and has the correct mode
func CheckForSettingsFile(settingsFilePath string) {
	settingsFile, err := os.Stat(settingsFilePath)
	if err != nil {
		// If the error is not nil, check if this is because the file doesn't exist
		if os.IsNotExist(err) {
			log.Fatalf("Unable to find settings file: %v", err)
		} else {
			log.Fatalf("Unable to read settings file: %v", err)
		}
	}
	// If the mode is incorrect then exit with a warning to rotate credentials
	if settingsFile.Mode().Perm() != 0400 {
		log.Fatalf("Settings file detected but mode is not 0400!\n" +
			"You SHOULD rotate any credentials in the file after fixing mode.")
	}
}

// validateSettingsFile Validate that the contents of the settings file are sane
func validateSettingsFile(settings UPAQMConfig) error {
	// The URL has to be HTTPS since the password is sent to it
	protectURL, err := url.Parse(settings.Protect.URL)
	if err != nil {
		// The parse error repeats the URL, which could have a password in it, so it is left out
		return errors.New("protect url is not a valid url")
	}
	if protectURL.Scheme != "https" || protectURL.Hostname() == "" {
		return errors.New("protect url must be set and start with https://")
	}
	// Only the console's address belongs here since the API paths are added to it
	if protectURL.User != nil || protectURL.Path != "" || protectURL.RawQuery != "" || protectURL.Fragment != "" {
		return errors.New("protect url must only have a host and an optional port, such as https://nvr.initech.com")
	}

	// The private API only accepts a local user's credentials
	if settings.Protect.Username == "" || settings.Protect.Password == "" {
		return errors.New("protect needs a username and password")
	}

	// Keep the polling rate reasonable
	if settings.Polling.Interval < minimumPollingInterval {
		return fmt.Errorf("polling interval must be at least %d seconds, but is %d", minimumPollingInterval, settings.Polling.Interval)
	}

	// The metrics port has to be a real port
	if settings.Metrics.Port < 1 || settings.Metrics.Port > 65535 {
		return fmt.Errorf("metrics port must be between 1 and 65535, but is %d", settings.Metrics.Port)
	}
	return nil
}

// ReadSettingsFile Read the config.json file and store the data
func ReadSettingsFile(settingsFilePath string) (*UPAQMConfig, error) {
	fileData, err := os.ReadFile(settingsFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read the settings file: %w", err)
	}

	var outputConfig UPAQMConfig
	err = json.Unmarshal(fileData, &outputConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the settings file: %w", err)
	}

	// Set the default polling interval to 300 seconds if left unconfigured
	if outputConfig.Polling.Interval == 0 {
		outputConfig.Polling.Interval = defaultPollingInterval
	}
	// Set the default metrics port to 9090 if left unconfigured, since the tool does nothing useful without it
	if outputConfig.Metrics.Port == 0 {
		outputConfig.Metrics.Port = defaultMetricsPort
	}
	// A trailing slash on the URL is harmless, so remove it instead of refusing it
	outputConfig.Protect.URL = strings.TrimSuffix(outputConfig.Protect.URL, "/")
	// Stray spaces around the name would make a label that looks right but never matches
	outputConfig.Protect.Name = strings.TrimSpace(outputConfig.Protect.Name)

	// Validate settings config
	err = validateSettingsFile(outputConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to validate the settings file: %w", err)
	}
	return &outputConfig, nil
}
