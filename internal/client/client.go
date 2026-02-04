// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// DefaultAPIBaseURL is the default base URL for Vonage API
	DefaultAPIBaseURL = "https://api.nexmo.com"
	// DefaultRESTBaseURL is the default base URL for Vonage REST API
	DefaultRESTBaseURL = "https://rest.nexmo.com"
	// DefaultTimeout is the default HTTP timeout
	DefaultTimeout = 30 * time.Second
)

// Client is the Vonage API client
type Client struct {
	APIKey        string
	APISecret     string
	ApplicationID string
	PrivateKey    *rsa.PrivateKey

	APIBaseURL  string
	RESTBaseURL string
	HTTPClient  *http.Client
}

// Config holds the configuration for creating a new client
type Config struct {
	APIKey        string
	APISecret     string
	ApplicationID string
	PrivateKeyPEM string
}

// NewClient creates a new Vonage API client
func NewClient(config Config) (*Client, error) {
	client := &Client{
		APIKey:      config.APIKey,
		APISecret:   config.APISecret,
		APIBaseURL:  DefaultAPIBaseURL,
		RESTBaseURL: DefaultRESTBaseURL,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}

	// Parse private key if provided
	if config.PrivateKeyPEM != "" {
		privateKey, err := parsePrivateKey(config.PrivateKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		client.PrivateKey = privateKey
		client.ApplicationID = config.ApplicationID
	}

	return client, nil
}

// parsePrivateKey parses a PEM-encoded RSA private key
func parsePrivateKey(pemData string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// Try parsing as PKCS8 first, then PKCS1
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("private key is not RSA")
	}

	return rsaKey, nil
}

// GenerateJWT generates a JWT token for API authentication
func (c *Client) GenerateJWT() (string, error) {
	if c.PrivateKey == nil || c.ApplicationID == "" {
		return "", fmt.Errorf("private key and application ID are required for JWT authentication")
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"iat":             now.Unix(),
		"exp":             now.Add(15 * time.Minute).Unix(),
		"jti":             fmt.Sprintf("%d", now.UnixNano()),
		"application_id":  c.ApplicationID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(c.PrivateKey)
}

// APIError represents an error response from the Vonage API
type APIError struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Status int    `json:"status"`
	Code   string `json:"error-code"`
	Msg    string `json:"error-code-label"`
}

func (e *APIError) Error() string {
	if e.Title != "" {
		return fmt.Sprintf("%s: %s (status: %d)", e.Title, e.Detail, e.Status)
	}
	if e.Msg != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Msg)
	}
	return fmt.Sprintf("API error (status: %d)", e.Status)
}

// DoRequest performs an HTTP request with authentication
func (c *Client) DoRequest(ctx context.Context, method, path string, body interface{}, useJWT bool) (*http.Response, error) {
	var baseURL string
	if strings.HasPrefix(path, "/number") || strings.HasPrefix(path, "/account") {
		baseURL = c.RESTBaseURL
	} else {
		baseURL = c.APIBaseURL
	}

	fullURL := baseURL + path

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Set authentication
	if useJWT && c.PrivateKey != nil {
		token, err := c.GenerateJWT()
		if err != nil {
			return nil, fmt.Errorf("failed to generate JWT: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	} else {
		// Use Basic Auth with API key and secret
		req.SetBasicAuth(c.APIKey, c.APISecret)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// DoFormRequest performs an HTTP request with form-encoded body
func (c *Client) DoFormRequest(ctx context.Context, method, path string, data url.Values) (*http.Response, error) {
	fullURL := c.RESTBaseURL + path

	// Add API credentials to form data
	data.Set("api_key", c.APIKey)
	data.Set("api_secret", c.APISecret)

	req, err := http.NewRequestWithContext(ctx, method, fullURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// DecodeResponse decodes a JSON response
func DecodeResponse(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for error status codes
	if resp.StatusCode >= 400 {
		var apiErr APIError
		if err := json.Unmarshal(bodyBytes, &apiErr); err != nil {
			return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
		}
		apiErr.Status = resp.StatusCode
		return &apiErr
	}

	if v != nil && len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, v); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// IsNotFoundError checks if an error is a 404 not found error
func IsNotFoundError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.Status == 404
	}
	return false
}
