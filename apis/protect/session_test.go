/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package protect

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestLoginToConsole validates that LoginToConsole sends the credentials and keeps the session cookie
func TestLoginToConsole(t *testing.T) {
	// Create a mock console that uses HTTPS, since the session cookie is only sent over HTTPS
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Accept the login and hand out a session cookie
		if r.Method == http.MethodPost && r.URL.Path == "/api/auth/login" {
			var loginPayload map[string]string
			if err := json.NewDecoder(r.Body).Decode(&loginPayload); err != nil {
				t.Errorf("Failed to decode the login request: %v", err)
			}
			if loginPayload["username"] != "mwaddams" || loginPayload["password"] != "RedSwinglineStapler" {
				t.Errorf("Expected the login to be for 'mwaddams', but got '%v'", loginPayload)
			}
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("Expected Content-Type to be 'application/json', but got '%s'", r.Header.Get("Content-Type"))
			}
			if r.Header.Get("User-Agent") != userAgent {
				t.Errorf("Expected User-Agent to be '%s', but got '%s'", userAgent, r.Header.Get("User-Agent"))
			}
			http.SetCookie(w, &http.Cookie{Name: "TOKEN", Value: "tps-report", Path: "/", Secure: true, HttpOnly: true})
			return
		}
		// Return a 404 if the request doesn't match any of the above
		t.Errorf("Mock server received unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}))
	defer mockConsole.Close()

	// Create a client that trusts the mock console's certificate
	testClient, err := CreateClient()
	if err != nil {
		t.Fatalf("Failed to create the client: %v", err)
	}
	testClient.Transport = mockConsole.Client().Transport

	if err := LoginToConsole(mockConsole.URL, testClient, "mwaddams", "RedSwinglineStapler"); err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	// Check that the cookie would be sent with the next request
	nextRequest, err := http.NewRequest(http.MethodGet, mockConsole.URL+"/proxy/protect/api/sensors", nil)
	if err != nil {
		t.Fatalf("Failed to create a request: %v", err)
	}
	sessionCookies := testClient.Jar.Cookies(nextRequest.URL)
	if len(sessionCookies) != 1 || sessionCookies[0].Value != "tps-report" {
		t.Errorf("Expected the session cookie to be 'tps-report', but got '%v'", sessionCookies)
	}
}

// TestLoginToConsole_Refused validates that LoginToConsole tells refused logins apart and never repeats the password
func TestLoginToConsole_Refused(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantError  error
	}{
		{name: "Wrong password", statusCode: http.StatusUnauthorized, wantError: ErrLoginRejected},
		{name: "User not allowed", statusCode: http.StatusForbidden, wantError: ErrLoginRejected},
		{name: "Too many logins", statusCode: http.StatusTooManyRequests, wantError: ErrLoginRateLimited},
		{name: "Console is broken", statusCode: http.StatusBadGateway, wantError: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Create a mock console that refuses every login
			mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "PC LOAD LETTER", test.statusCode)
			}))
			defer mockConsole.Close()
			testClient, err := CreateClient()
			if err != nil {
				t.Fatalf("Failed to create the client: %v", err)
			}
			testClient.Transport = mockConsole.Client().Transport

			err = LoginToConsole(mockConsole.URL, testClient, "mwaddams", "RedSwinglineStapler")
			if err == nil {
				t.Fatalf("Expected an error, but got none")
			}
			if test.wantError != nil && !errors.Is(err, test.wantError) {
				t.Errorf("Expected error to be '%v', but got '%v'", test.wantError, err)
			}
			// Anything without its own error has to include what the console said
			if test.wantError == nil && !strings.Contains(err.Error(), "PC LOAD LETTER") {
				t.Errorf("Expected error to contain '%s', but got '%v'", "PC LOAD LETTER", err)
			}
			if strings.Contains(err.Error(), "RedSwinglineStapler") {
				t.Errorf("Expected the error to leave out the password, but got '%v'", err)
			}
		})
	}
}

// TestLoginToConsole_Redirect validates that LoginToConsole never follows a redirect with the password
func TestLoginToConsole_Redirect(t *testing.T) {
	redirectCallCount := 0 // Count of times the redirect's destination is called
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Redirect the login somewhere else, keeping its method and body
		if r.URL.Path == "/api/auth/login" {
			http.Redirect(w, r, "/penetrode", http.StatusTemporaryRedirect)
			return
		}
		// Anything else means the redirect was followed
		redirectCallCount++
	}))
	defer mockConsole.Close()
	testClient, err := CreateClient()
	if err != nil {
		t.Fatalf("Failed to create the client: %v", err)
	}
	testClient.Transport = mockConsole.Client().Transport

	if err := LoginToConsole(mockConsole.URL, testClient, "mwaddams", "RedSwinglineStapler"); err == nil {
		t.Errorf("Expected an error for a redirected login, but got none")
	}
	if redirectCallCount != 0 {
		t.Errorf("Expected the redirect to be followed '0' times, but got '%d'", redirectCallCount)
	}
}

// TestLoginToConsole_UntrustedCertificate validates that LoginToConsole refuses a self-signed certificate
func TestLoginToConsole_UntrustedCertificate(t *testing.T) {
	loginCallCount := 0 // Count of times the API is called
	mockConsole := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loginCallCount++
	}))
	defer mockConsole.Close()

	// Use the client exactly as the tool does, without trusting the mock console
	testClient, err := CreateClient()
	if err != nil {
		t.Fatalf("Failed to create the client: %v", err)
	}
	if err := LoginToConsole(mockConsole.URL, testClient, "mwaddams", "RedSwinglineStapler"); err == nil {
		t.Errorf("Expected an error for an untrusted certificate, but got none")
	}
	if loginCallCount != 0 {
		t.Errorf("Expected the login to be received '0' times, but got '%d'", loginCallCount)
	}
}
