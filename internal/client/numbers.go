// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// Number represents a Vonage virtual number
type Number struct {
	Country       string   `json:"country"`
	MSISDN        string   `json:"msisdn"`
	MoHTTPURL     string   `json:"moHttpUrl,omitempty"`
	Type          string   `json:"type,omitempty"`
	Features      []string `json:"features,omitempty"`
	VoiceCallbackType  string `json:"voiceCallbackType,omitempty"`
	VoiceCallbackValue string `json:"voiceCallbackValue,omitempty"`
	MessagesCallbackType  string `json:"messagesCallbackType,omitempty"`
	MessagesCallbackValue string `json:"messagesCallbackValue,omitempty"`
	AppID         string   `json:"app_id,omitempty"`
}

// NumbersListResponse represents the response from listing numbers
type NumbersListResponse struct {
	Count   int      `json:"count"`
	Numbers []Number `json:"numbers"`
}

// AvailableNumber represents an available number for purchase
type AvailableNumber struct {
	Country  string   `json:"country"`
	MSISDN   string   `json:"msisdn"`
	Type     string   `json:"type"`
	Cost     string   `json:"cost"`
	Features []string `json:"features"`
}

// AvailableNumbersResponse represents the response from searching available numbers
type AvailableNumbersResponse struct {
	Count   int               `json:"count"`
	Numbers []AvailableNumber `json:"numbers"`
}

// NumberActionResponse represents the response from buy/cancel operations
type NumberActionResponse struct {
	ErrorCode      string `json:"error-code"`
	ErrorCodeLabel string `json:"error-code-label"`
}

// ListNumbers lists all owned numbers
func (c *Client) ListNumbers(ctx context.Context, hasApplication *bool, applicationID string, pattern string) (*NumbersListResponse, error) {
	data := url.Values{}
	data.Set("api_key", c.APIKey)
	data.Set("api_secret", c.APISecret)

	if hasApplication != nil {
		if *hasApplication {
			data.Set("has_application", "true")
		} else {
			data.Set("has_application", "false")
		}
	}

	if applicationID != "" {
		data.Set("application_id", applicationID)
	}

	if pattern != "" {
		data.Set("pattern", pattern)
	}

	fullURL := c.RESTBaseURL + "/account/numbers?" + data.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result NumbersListResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to list numbers: %w", err)
	}

	return &result, nil
}

// GetNumber retrieves a specific number by MSISDN
func (c *Client) GetNumber(ctx context.Context, msisdn string) (*Number, error) {
	result, err := c.ListNumbers(ctx, nil, "", msisdn)
	if err != nil {
		return nil, err
	}

	for _, num := range result.Numbers {
		if num.MSISDN == msisdn {
			return &num, nil
		}
	}

	return nil, &APIError{
		Status: 404,
		Title:  "Not Found",
		Detail: fmt.Sprintf("Number %s not found", msisdn),
	}
}

// SearchAvailableNumbers searches for available numbers to purchase
func (c *Client) SearchAvailableNumbers(ctx context.Context, country string, opts SearchNumbersOptions) (*AvailableNumbersResponse, error) {
	data := url.Values{}
	data.Set("api_key", c.APIKey)
	data.Set("api_secret", c.APISecret)
	data.Set("country", country)

	if opts.Type != "" {
		data.Set("type", opts.Type)
	}
	if opts.Pattern != "" {
		data.Set("pattern", opts.Pattern)
	}
	if opts.SearchPattern != 0 {
		data.Set("search_pattern", fmt.Sprintf("%d", opts.SearchPattern))
	}
	if opts.Features != "" {
		data.Set("features", opts.Features)
	}
	if opts.Size > 0 {
		data.Set("size", fmt.Sprintf("%d", opts.Size))
	}
	if opts.Index > 0 {
		data.Set("index", fmt.Sprintf("%d", opts.Index))
	}

	fullURL := c.RESTBaseURL + "/number/search?" + data.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result AvailableNumbersResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to search available numbers: %w", err)
	}

	return &result, nil
}

// SearchNumbersOptions contains options for searching available numbers
type SearchNumbersOptions struct {
	Type          string // mobile, landline, landline-toll-free
	Pattern       string // Number pattern to search
	SearchPattern int    // 0=starts with, 1=anywhere, 2=ends with
	Features      string // SMS, VOICE, SMS,VOICE, MMS, SMS,MMS, VOICE,MMS, SMS,MMS,VOICE
	Size          int    // Number of results (1-100)
	Index         int    // Page index
}

// BuyNumber purchases a number
func (c *Client) BuyNumber(ctx context.Context, country, msisdn string, targetAPIKey string) error {
	data := url.Values{}
	data.Set("country", country)
	data.Set("msisdn", msisdn)

	if targetAPIKey != "" {
		data.Set("target_api_key", targetAPIKey)
	}

	resp, err := c.DoFormRequest(ctx, http.MethodPost, "/number/buy", data)
	if err != nil {
		return err
	}

	var result NumberActionResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return fmt.Errorf("failed to buy number: %w", err)
	}

	if result.ErrorCode != "" && result.ErrorCode != "200" {
		return fmt.Errorf("failed to buy number: %s - %s", result.ErrorCode, result.ErrorCodeLabel)
	}

	return nil
}

// CancelNumber cancels (releases) a number
func (c *Client) CancelNumber(ctx context.Context, country, msisdn string, targetAPIKey string) error {
	data := url.Values{}
	data.Set("country", country)
	data.Set("msisdn", msisdn)

	if targetAPIKey != "" {
		data.Set("target_api_key", targetAPIKey)
	}

	resp, err := c.DoFormRequest(ctx, http.MethodPost, "/number/cancel", data)
	if err != nil {
		return err
	}

	var result NumberActionResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return fmt.Errorf("failed to cancel number: %w", err)
	}

	if result.ErrorCode != "" && result.ErrorCode != "200" {
		return fmt.Errorf("failed to cancel number: %s - %s", result.ErrorCode, result.ErrorCodeLabel)
	}

	return nil
}

// UpdateNumber updates a number's configuration
func (c *Client) UpdateNumber(ctx context.Context, country, msisdn string, opts UpdateNumberOptions) error {
	data := url.Values{}
	data.Set("country", country)
	data.Set("msisdn", msisdn)

	if opts.MoHTTPURL != "" {
		data.Set("moHttpUrl", opts.MoHTTPURL)
	}
	if opts.MoSMPPSysType != "" {
		data.Set("moSmppSysType", opts.MoSMPPSysType)
	}
	if opts.AppID != "" {
		data.Set("app_id", opts.AppID)
	}
	if opts.VoiceCallbackType != "" {
		data.Set("voiceCallbackType", opts.VoiceCallbackType)
	}
	if opts.VoiceCallbackValue != "" {
		data.Set("voiceCallbackValue", opts.VoiceCallbackValue)
	}
	if opts.VoiceStatusCallback != "" {
		data.Set("voiceStatusCallback", opts.VoiceStatusCallback)
	}
	if opts.MessagesCallbackType != "" {
		data.Set("messagesCallbackType", opts.MessagesCallbackType)
	}
	if opts.MessagesCallbackValue != "" {
		data.Set("messagesCallbackValue", opts.MessagesCallbackValue)
	}

	resp, err := c.DoFormRequest(ctx, http.MethodPost, "/number/update", data)
	if err != nil {
		return err
	}

	var result NumberActionResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return fmt.Errorf("failed to update number: %w", err)
	}

	if result.ErrorCode != "" && result.ErrorCode != "200" {
		return fmt.Errorf("failed to update number: %s - %s", result.ErrorCode, result.ErrorCodeLabel)
	}

	return nil
}

// UpdateNumberOptions contains options for updating a number
type UpdateNumberOptions struct {
	MoHTTPURL             string
	MoSMPPSysType         string
	AppID                 string
	VoiceCallbackType     string // app, sip, tel, vxml
	VoiceCallbackValue    string
	VoiceStatusCallback   string
	MessagesCallbackType  string // app
	MessagesCallbackValue string
}
