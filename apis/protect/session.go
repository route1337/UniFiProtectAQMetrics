/*
Copyright © 2026 Route 1337 LLC.
This file is part of UniFi Protect AQ Metrics.
*/

package protect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// CreateClient creates an HTTP client that keeps the console's session cookie between requests
func CreateClient() (*http.Client, error) {
	// The session cookie lives in memory only, so it is gone when the tool stops
	sessionCookies, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create the cookie jar: %w", err)
	}
	return &http.Client{
		Jar: sessionCookies,
		// The API never needs a redirect, and following one could send the password to another host
		CheckRedirect: func(redirectRequest *http.Request, previousRequests []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

// LoginToConsole logs in to the console as a local user and stores the session cookie in the client
func LoginToConsole(apiBase string, protectClient *http.Client, username string, password string) error {
	// Craft the login payload
	loginPayload, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		return fmt.Errorf("failed to encode the login request: %w", err)
	}

	// Craft the API URL and set up a Context
	apiContext, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	loginRequest, err := http.NewRequestWithContext(apiContext, http.MethodPost, apiBase+"/api/auth/login", bytes.NewReader(loginPayload))
	if err != nil {
		return fmt.Errorf("failed to create the login request: %w", err)
	}
	loginRequest.Header.Set("Content-Type", "application/json")
	loginRequest.Header.Set("User-Agent", userAgent)

	// Send the login request
	loginResponse, err := protectClient.Do(loginRequest)
	if err != nil {
		return fmt.Errorf("failed to send the login request: %w", err)
	}
	defer func() {
		if err := loginResponse.Body.Close(); err != nil {
			log.Printf("Warning: failed to close loginResponse body: %v", err)
		}
	}()

	switch loginResponse.StatusCode {
	// The session cookie is already in the client's cookie jar
	case http.StatusOK:
		return nil
	// The console returns a 401 or 403 when the credentials are wrong or the user isn't allowed to log in
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrLoginRejected
	// The console returns a 429 after too many logins in a short time
	case http.StatusTooManyRequests:
		return ErrLoginRateLimited
	}
	errorBody, err := io.ReadAll(io.LimitReader(loginResponse.Body, maximumErrorBody))
	if err != nil {
		return fmt.Errorf("login failed with status %d and an unreadable body: %w", loginResponse.StatusCode, err)
	}
	return fmt.Errorf("login failed with status %d: %s", loginResponse.StatusCode, string(errorBody))
}
