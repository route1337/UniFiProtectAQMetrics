/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package upaqmetrics_settings

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckForSettingsFile validates that CheckForSettingsFile accepts a settings file with the correct mode
func TestCheckForSettingsFile(t *testing.T) {
	// Create a settings file only its owner can read
	settingsFilePath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(settingsFilePath, []byte("{}"), 0400); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	// A failed check exits the process, so getting past this line is a pass
	CheckForSettingsFile(settingsFilePath)
}

// TestCheckForSettingsFile_Fatal validates that CheckForSettingsFile stops the process for a missing or exposed file
func TestCheckForSettingsFile_Fatal(t *testing.T) {
	// log.Fatalf exits the process, so the check runs in a child copy of this test binary
	if childSettingsPath := os.Getenv("UPAQM_TEST_SETTINGS_PATH"); childSettingsPath != "" {
		CheckForSettingsFile(childSettingsPath)
		return
	}

	// Create a settings file that everyone at Initech can read
	exposedFilePath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(exposedFilePath, []byte("{}"), 0400); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	if err := os.Chmod(exposedFilePath, 0644); err != nil {
		t.Fatalf("Failed to set the temp file mode: %v", err)
	}

	tests := []struct {
		name             string
		settingsFilePath string
		wantOutput       string
	}{
		{name: "Wrong mode", settingsFilePath: exposedFilePath, wantOutput: "mode is not 0400"},
		{name: "Missing file", settingsFilePath: filepath.Join(t.TempDir(), "missing.json"), wantOutput: "Unable to find settings file"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Run the check in the child process and expect it to exit with an error
			childTest := exec.Command(os.Args[0], "-test.run=^TestCheckForSettingsFile_Fatal$")
			childTest.Env = append(os.Environ(), "UPAQM_TEST_SETTINGS_PATH="+test.settingsFilePath)
			childOutput, err := childTest.CombinedOutput()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) {
				t.Fatalf("Expected the process to exit with an error, but got %v", err)
			}
			if !strings.Contains(string(childOutput), test.wantOutput) {
				t.Errorf("Expected output to contain '%s', but got '%s'", test.wantOutput, childOutput)
			}
		})
	}
}

// TestValidateSettingsFile validates that validateSettingsFile accepts good settings and refuses bad ones
func TestValidateSettingsFile(t *testing.T) {
	// Each test makes one change to an otherwise valid config
	tests := []struct {
		name    string
		change  func(testConfig *UPAQMConfig)
		wantErr bool
	}{
		{name: "Valid settings", change: func(testConfig *UPAQMConfig) {}, wantErr: false},
		{name: "Valid with a port in the URL", change: func(testConfig *UPAQMConfig) { testConfig.Protect.URL = "https://192.0.2.10:8443" }, wantErr: false},
		{name: "Missing URL", change: func(testConfig *UPAQMConfig) { testConfig.Protect.URL = "" }, wantErr: true},
		{name: "Unparseable URL", change: func(testConfig *UPAQMConfig) { testConfig.Protect.URL = "https://initech one" }, wantErr: true},
		{name: "Plain HTTP URL", change: func(testConfig *UPAQMConfig) { testConfig.Protect.URL = "http://initech.example" }, wantErr: true},
		{name: "URL with only a port", change: func(testConfig *UPAQMConfig) { testConfig.Protect.URL = "https://:443" }, wantErr: true},
		{name: "URL with a path", change: func(testConfig *UPAQMConfig) { testConfig.Protect.URL = "https://initech.example/protect" }, wantErr: true},
		{name: "URL with credentials", change: func(testConfig *UPAQMConfig) {
			testConfig.Protect.URL = "https://mwaddams:RedSwinglineStapler@initech.example"
		}, wantErr: true},
		{name: "Missing username", change: func(testConfig *UPAQMConfig) { testConfig.Protect.Username = "" }, wantErr: true},
		{name: "Missing password", change: func(testConfig *UPAQMConfig) { testConfig.Protect.Password = "" }, wantErr: true},
		{name: "Polling at the minimum", change: func(testConfig *UPAQMConfig) { testConfig.Polling.Interval = 10 }, wantErr: false},
		{name: "Polling like eight different bosses", change: func(testConfig *UPAQMConfig) { testConfig.Polling.Interval = 9 }, wantErr: true},
		{name: "Negative polling interval", change: func(testConfig *UPAQMConfig) { testConfig.Polling.Interval = -60 }, wantErr: true},
		{name: "Negative port", change: func(testConfig *UPAQMConfig) { testConfig.Metrics.Port = -1 }, wantErr: true},
		{name: "Port too high", change: func(testConfig *UPAQMConfig) { testConfig.Metrics.Port = 65536 }, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Start from a valid config
			var testConfig UPAQMConfig
			testConfig.Protect.URL = "https://initech.example"
			testConfig.Protect.Username = "mwaddams"
			testConfig.Protect.Password = "RedSwinglineStapler"
			testConfig.Polling.Interval = 300
			testConfig.Metrics.Port = 9090
			test.change(&testConfig)

			err := validateSettingsFile(testConfig)
			if (err != nil) != test.wantErr {
				t.Errorf("validateSettingsFile() error = %v, wantErr %v", err, test.wantErr)
			}
			// An error must never repeat the password
			if err != nil && strings.Contains(err.Error(), "RedSwinglineStapler") {
				t.Errorf("Expected the error to leave out the password, but got '%v'", err)
			}
		})
	}
}

// TestReadSettingsFile_Defaults validates that ReadSettingsFile fills in the optional settings
func TestReadSettingsFile_Defaults(t *testing.T) {
	// Write only the required settings
	settingsFilePath := filepath.Join(t.TempDir(), "config.json")
	settingsData := `{"protect": {"url": "https://initech.example", "username": "mwaddams", "password": "RedSwinglineStapler"}}`
	if err := os.WriteFile(settingsFilePath, []byte(settingsData), 0400); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	readConfig, err := ReadSettingsFile(settingsFilePath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if readConfig.Protect.Name != "" {
		t.Errorf("Expected name to be empty, but got '%s'", readConfig.Protect.Name)
	}
	if readConfig.Polling.Interval != 300 {
		t.Errorf("Expected polling interval to be '300', but got '%d'", readConfig.Polling.Interval)
	}
	if readConfig.Metrics.Port != 9090 {
		t.Errorf("Expected metrics port to be '9090', but got '%d'", readConfig.Metrics.Port)
	}
}

// TestReadSettingsFile_AllSettings validates that ReadSettingsFile keeps every configured value and tidies the URL and name
func TestReadSettingsFile_AllSettings(t *testing.T) {
	// Write every setting, with a trailing slash on the URL and spaces around the name
	settingsFilePath := filepath.Join(t.TempDir(), "config.json")
	settingsData := `{
  "protect": {
    "url": "https://initech.example/",
    "name": " InitechSalesFloor ",
    "username": "mwaddams",
    "password": "RedSwinglineStapler"
  },
  "polling": {"interval": 120},
  "metrics": {"port": 9137}
}`
	if err := os.WriteFile(settingsFilePath, []byte(settingsData), 0400); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	readConfig, err := ReadSettingsFile(settingsFilePath)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if readConfig.Protect.URL != "https://initech.example" {
		t.Errorf("Expected url to be '%s', but got '%s'", "https://initech.example", readConfig.Protect.URL)
	}
	if readConfig.Protect.Name != "InitechSalesFloor" {
		t.Errorf("Expected name to be '%s', but got '%s'", "InitechSalesFloor", readConfig.Protect.Name)
	}
	if readConfig.Protect.Username != "mwaddams" {
		t.Errorf("Expected username to be '%s', but got '%s'", "mwaddams", readConfig.Protect.Username)
	}
	if readConfig.Protect.Password != "RedSwinglineStapler" {
		t.Errorf("Expected password to be '%s', but got '%s'", "RedSwinglineStapler", readConfig.Protect.Password)
	}
	if readConfig.Polling.Interval != 120 {
		t.Errorf("Expected polling interval to be '120', but got '%d'", readConfig.Polling.Interval)
	}
	if readConfig.Metrics.Port != 9137 {
		t.Errorf("Expected metrics port to be '9137', but got '%d'", readConfig.Metrics.Port)
	}
}

// TestReadSettingsFile_Errors validates that ReadSettingsFile refuses files it can't use
func TestReadSettingsFile_Errors(t *testing.T) {
	tests := []struct {
		name         string
		settingsData string
	}{
		{name: "Not JSON", settingsData: "PC LOAD LETTER"},
		{name: "Fails validation", settingsData: `{"protect": {"url": "https://initech.example"}}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			settingsFilePath := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(settingsFilePath, []byte(test.settingsData), 0400); err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			if _, err := ReadSettingsFile(settingsFilePath); err == nil {
				t.Errorf("Expected an error, but got none")
			}
		})
	}

	// A file that doesn't exist can't be read either
	if _, err := ReadSettingsFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Errorf("Expected an error for a missing file, but got none")
	}
}
