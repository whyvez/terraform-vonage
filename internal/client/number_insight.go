// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// NumberInsightBasicResponse represents a basic number insight response
type NumberInsightBasicResponse struct {
	Status            int    `json:"status"`
	StatusMessage     string `json:"status_message"`
	RequestID         string `json:"request_id"`
	InternationalFormatNumber string `json:"international_format_number"`
	NationalFormatNumber      string `json:"national_format_number"`
	CountryCode       string `json:"country_code"`
	CountryCodeISO3   string `json:"country_code_iso3"`
	CountryName       string `json:"country_name"`
	CountryPrefix     string `json:"country_prefix"`
}

// NumberInsightStandardResponse represents a standard number insight response
type NumberInsightStandardResponse struct {
	NumberInsightBasicResponse
	RequestPrice     string        `json:"request_price"`
	RefundPrice      string        `json:"refund_price"`
	RemainingBalance string        `json:"remaining_balance"`
	CurrentCarrier   *CarrierInfo  `json:"current_carrier,omitempty"`
	OriginalCarrier  *CarrierInfo  `json:"original_carrier,omitempty"`
	Ported           string        `json:"ported,omitempty"`
	CallerIdentity   *CallerIdentity `json:"caller_identity,omitempty"`
	CallerName       string        `json:"caller_name,omitempty"`
	FirstName        string        `json:"first_name,omitempty"`
	LastName         string        `json:"last_name,omitempty"`
	CallerType       string        `json:"caller_type,omitempty"`
}

// NumberInsightAdvancedResponse represents an advanced number insight response
type NumberInsightAdvancedResponse struct {
	NumberInsightStandardResponse
	ValidNumber      string     `json:"valid_number,omitempty"`
	Reachable        string     `json:"reachable,omitempty"`
	LookupOutcome    int        `json:"lookup_outcome,omitempty"`
	LookupOutcomeMessage string `json:"lookup_outcome_message,omitempty"`
	Roaming          *RoamingInfo `json:"roaming,omitempty"`
	IP               *IPInfo    `json:"ip,omitempty"`
	IPWarnings       string     `json:"ip_warnings,omitempty"`
	RealTimeData     *RealTimeData `json:"real_time_data,omitempty"`
}

// CarrierInfo represents carrier information
type CarrierInfo struct {
	NetworkCode string `json:"network_code"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	NetworkType string `json:"network_type"`
}

// CallerIdentity represents caller identity information
type CallerIdentity struct {
	CallerType       string `json:"caller_type"`
	CallerName       string `json:"caller_name"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	SubscriptionType string `json:"subscription_type"`
}

// RoamingInfo represents roaming information
type RoamingInfo struct {
	Status          string `json:"status"`
	RoamingCountryCode string `json:"roaming_country_code,omitempty"`
	RoamingNetworkCode string `json:"roaming_network_code,omitempty"`
	RoamingNetworkName string `json:"roaming_network_name,omitempty"`
}

// IPInfo represents IP information
type IPInfo struct {
	Address         string `json:"address"`
	MatchType       string `json:"address_match_type"`
	MatchStatus     string `json:"address_match_status"`
}

// RealTimeData represents real-time data information
type RealTimeData struct {
	ActiveStatus    string `json:"active_status"`
	HandsetStatus   string `json:"handset_status"`
}

// GetNumberInsightBasic performs a basic number insight lookup
func (c *Client) GetNumberInsightBasic(ctx context.Context, number string, country string) (*NumberInsightBasicResponse, error) {
	data := url.Values{}
	data.Set("api_key", c.APIKey)
	data.Set("api_secret", c.APISecret)
	data.Set("number", number)
	if country != "" {
		data.Set("country", country)
	}

	fullURL := c.APIBaseURL + "/ni/basic/json?" + data.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result NumberInsightBasicResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get number insight: %w", err)
	}

	if result.Status != 0 {
		return nil, fmt.Errorf("number insight error: %s", result.StatusMessage)
	}

	return &result, nil
}

// GetNumberInsightStandard performs a standard number insight lookup
func (c *Client) GetNumberInsightStandard(ctx context.Context, number string, country string, cnam bool) (*NumberInsightStandardResponse, error) {
	data := url.Values{}
	data.Set("api_key", c.APIKey)
	data.Set("api_secret", c.APISecret)
	data.Set("number", number)
	if country != "" {
		data.Set("country", country)
	}
	if cnam {
		data.Set("cnam", "true")
	}

	fullURL := c.APIBaseURL + "/ni/standard/json?" + data.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result NumberInsightStandardResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get number insight: %w", err)
	}

	if result.Status != 0 {
		return nil, fmt.Errorf("number insight error: %s", result.StatusMessage)
	}

	return &result, nil
}

// GetNumberInsightAdvanced performs an advanced number insight lookup
func (c *Client) GetNumberInsightAdvanced(ctx context.Context, number string, country string, cnam bool, ip string) (*NumberInsightAdvancedResponse, error) {
	data := url.Values{}
	data.Set("api_key", c.APIKey)
	data.Set("api_secret", c.APISecret)
	data.Set("number", number)
	if country != "" {
		data.Set("country", country)
	}
	if cnam {
		data.Set("cnam", "true")
	}
	if ip != "" {
		data.Set("ip", ip)
	}

	fullURL := c.APIBaseURL + "/ni/advanced/json?" + data.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result NumberInsightAdvancedResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get number insight: %w", err)
	}

	if result.Status != 0 {
		return nil, fmt.Errorf("number insight error: %s", result.StatusMessage)
	}

	return &result, nil
}
