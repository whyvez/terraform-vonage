// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ReportProduct represents the product type for reports
type ReportProduct string

const (
	ReportProductSMS              ReportProduct = "SMS"
	ReportProductVoice            ReportProduct = "VOICE"
	ReportProductVoiceCall        ReportProduct = "VOICE-CALL"
	ReportProductVerify           ReportProduct = "VERIFY-API"
	ReportProductNumberInsight    ReportProduct = "NI"
	ReportProductMessages         ReportProduct = "MESSAGES"
	ReportProductConversations    ReportProduct = "CONVERSATIONS"
	ReportProductASR              ReportProduct = "ASR"
)

// ReportDirection represents the direction of messages/calls
type ReportDirection string

const (
	ReportDirectionInbound  ReportDirection = "inbound"
	ReportDirectionOutbound ReportDirection = "outbound"
)

// ReportStatus represents the status of an async report
type ReportStatus string

const (
	ReportStatusPending    ReportStatus = "PENDING"
	ReportStatusProcessing ReportStatus = "PROCESSING"
	ReportStatusCompleted  ReportStatus = "COMPLETED"
	ReportStatusFailed     ReportStatus = "FAILED"
	ReportStatusTruncated  ReportStatus = "TRUNCATED"
	ReportStatusExpired    ReportStatus = "EXPIRED"
)

// ReportRequest represents a request to create a report
type ReportRequest struct {
	Product           ReportProduct   `json:"product"`
	AccountID         string          `json:"account_id,omitempty"`
	Direction         ReportDirection `json:"direction,omitempty"`
	DateStart         string          `json:"date_start"`
	DateEnd           string          `json:"date_end"`
	IncludeSubaccounts bool           `json:"include_subaccounts,omitempty"`
	CallbackURL       string          `json:"callback_url,omitempty"`
	IncludeMessage    bool            `json:"include_message,omitempty"`
	Status            string          `json:"status,omitempty"`
}

// ReportRecord represents a single record in a report
type ReportRecord struct {
	AccountID      string  `json:"account_id,omitempty"`
	MessageID      string  `json:"message_id,omitempty"`
	ClientRef      string  `json:"client_ref,omitempty"`
	Direction      string  `json:"direction,omitempty"`
	From           string  `json:"from,omitempty"`
	To             string  `json:"to,omitempty"`
	Network        string  `json:"network,omitempty"`
	NetworkName    string  `json:"network_name,omitempty"`
	Country        string  `json:"country,omitempty"`
	CountryName    string  `json:"country_name,omitempty"`
	DateReceived   string  `json:"date_received,omitempty"`
	DateFinalized  string  `json:"date_finalized,omitempty"`
	Latency        int     `json:"latency,omitempty"`
	Status         string  `json:"status,omitempty"`
	ErrorCode      string  `json:"error_code,omitempty"`
	TotalPrice     string  `json:"total_price,omitempty"`
	Currency       string  `json:"currency,omitempty"`
	MessageBody    string  `json:"message_body,omitempty"`
}

// SyncReportResponse represents the response from a synchronous report request
type SyncReportResponse struct {
	RequestID      string         `json:"request_id"`
	RequestStatus  string         `json:"request_status"`
	Product        string         `json:"product"`
	AccountID      string         `json:"account_id"`
	DateStart      string         `json:"date_start"`
	DateEnd        string         `json:"date_end"`
	IncludeSubaccounts bool       `json:"include_subaccounts"`
	Direction      string         `json:"direction,omitempty"`
	IncludeMessage bool           `json:"include_message,omitempty"`
	ItemsCount     int            `json:"items_count"`
	Records        []ReportRecord `json:"records,omitempty"`
}

// AsyncReportResponse represents the response from an async report request
type AsyncReportResponse struct {
	RequestID      string       `json:"request_id"`
	RequestStatus  ReportStatus `json:"request_status"`
	Product        string       `json:"product"`
	AccountID      string       `json:"account_id"`
	DateStart      string       `json:"date_start"`
	DateEnd        string       `json:"date_end"`
	IncludeSubaccounts bool     `json:"include_subaccounts"`
	Direction      string       `json:"direction,omitempty"`
	IncludeMessage bool         `json:"include_message,omitempty"`
	CallbackURL    string       `json:"callback_url,omitempty"`
	ReceiveTime    string       `json:"receive_time,omitempty"`
	StartTime      string       `json:"start_time,omitempty"`
	ItemsCount     int          `json:"items_count,omitempty"`
	DownloadFile   string       `json:"_links,omitempty"`
}

// AsyncReportStatus represents the status of an async report with download link
type AsyncReportStatus struct {
	RequestID      string       `json:"request_id"`
	RequestStatus  ReportStatus `json:"request_status"`
	Product        string       `json:"product"`
	AccountID      string       `json:"account_id"`
	DateStart      string       `json:"date_start"`
	DateEnd        string       `json:"date_end"`
	IncludeSubaccounts bool     `json:"include_subaccounts"`
	Direction      string       `json:"direction,omitempty"`
	IncludeMessage bool         `json:"include_message,omitempty"`
	ReceiveTime    string       `json:"receive_time,omitempty"`
	StartTime      string       `json:"start_time,omitempty"`
	ItemsCount     int          `json:"items_count,omitempty"`
	Links          *ReportLinks `json:"_links,omitempty"`
}

// ReportLinks contains links for report download
type ReportLinks struct {
	Self         *LinkHref `json:"self,omitempty"`
	DownloadReport *LinkHref `json:"download_report,omitempty"`
}

// LinkHref represents a link with href
type LinkHref struct {
	Href string `json:"href"`
}

// GetSyncReport creates a synchronous report and returns the data immediately
// Note: Synchronous reports have limitations compared to async reports:
// - include_subaccounts is NOT supported
// - Limited to 1000 records
func (c *Client) GetSyncReport(ctx context.Context, req *ReportRequest) (*SyncReportResponse, error) {
	// Build query parameters
	// Note: Only include parameters supported by the synchronous /records endpoint
	params := url.Values{}
	params.Set("product", string(req.Product))
	params.Set("date_start", req.DateStart)
	params.Set("date_end", req.DateEnd)

	if req.AccountID != "" {
		params.Set("account_id", req.AccountID)
	} else {
		params.Set("account_id", c.APIKey)
	}

	if req.Direction != "" {
		params.Set("direction", string(req.Direction))
	}

	// Note: include_subaccounts is NOT supported for synchronous reports
	// Use async reports if you need to include subaccount data

	if req.Status != "" {
		params.Set("status", req.Status)
	}

	path := "/v2/reports/records?" + params.Encode()
	resp, err := c.DoRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, err
	}

	var result SyncReportResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get sync report: %w", err)
	}

	return &result, nil
}

// CreateAsyncReport creates an asynchronous report request
func (c *Client) CreateAsyncReport(ctx context.Context, req *ReportRequest) (*AsyncReportResponse, error) {
	// Set default account ID if not provided
	if req.AccountID == "" {
		req.AccountID = c.APIKey
	}

	path := "/v2/reports"
	resp, err := c.DoRequest(ctx, http.MethodPost, path, req, false)
	if err != nil {
		return nil, err
	}

	var result AsyncReportResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to create async report: %w", err)
	}

	return &result, nil
}

// GetAsyncReportStatus gets the status of an async report
func (c *Client) GetAsyncReportStatus(ctx context.Context, requestID string) (*AsyncReportStatus, error) {
	path := fmt.Sprintf("/v2/reports/%s", requestID)
	resp, err := c.DoRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, err
	}

	var result AsyncReportStatus
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get async report status: %w", err)
	}

	return &result, nil
}

// CancelAsyncReport cancels a pending async report
func (c *Client) CancelAsyncReport(ctx context.Context, requestID string) error {
	path := fmt.Sprintf("/v2/reports/%s", requestID)
	resp, err := c.DoRequest(ctx, http.MethodDelete, path, nil, false)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to cancel report, status: %d", resp.StatusCode)
	}

	resp.Body.Close()
	return nil
}

// ListAsyncReports lists all async reports for the account
func (c *Client) ListAsyncReports(ctx context.Context) ([]AsyncReportStatus, error) {
	path := "/v2/reports"
	resp, err := c.DoRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, err
	}

	// The response is a JSON array of report statuses
	var result []AsyncReportStatus
	if err := DecodeResponse(resp, &result); err != nil {
		// Try alternative response format with embedded data
		var embedded struct {
			Reports []AsyncReportStatus `json:"reports"`
		}
		if strings.Contains(err.Error(), "cannot unmarshal") {
			// Reset and retry with different format
			return nil, fmt.Errorf("failed to list async reports: %w", err)
		}
		return embedded.Reports, nil
	}

	return result, nil
}
