// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
)

// Application represents a Vonage application
type Application struct {
	ID           string                 `json:"id,omitempty"`
	Name         string                 `json:"name"`
	Capabilities *ApplicationCapabilities `json:"capabilities,omitempty"`
	Keys         *ApplicationKeys       `json:"keys,omitempty"`
}

// ApplicationCapabilities represents the capabilities of an application
type ApplicationCapabilities struct {
	Voice    *VoiceCapability    `json:"voice,omitempty"`
	Messages *MessagesCapability `json:"messages,omitempty"`
	RTC      *RTCCapability      `json:"rtc,omitempty"`
	VBC      *VBCCapability      `json:"vbc,omitempty"`
	Verify   *VerifyCapability   `json:"verify,omitempty"`
}

// VoiceCapability represents voice capabilities
type VoiceCapability struct {
	Webhooks                  *VoiceWebhooks `json:"webhooks,omitempty"`
	SignedCallbacks           bool           `json:"signed_callbacks,omitempty"`
	ConversationsTTL          int            `json:"conversations_ttl,omitempty"`
	Region                    string         `json:"region,omitempty"`
	PaymentEnabled            bool           `json:"payment_enabled,omitempty"`
	FraudConversationDetection bool          `json:"fraud_conversation_detection,omitempty"`
}

// VoiceWebhooks represents webhooks for voice capability
type VoiceWebhooks struct {
	AnswerURL           *Webhook `json:"answer_url,omitempty"`
	FallbackAnswerURL   *Webhook `json:"fallback_answer_url,omitempty"`
	EventURL            *Webhook `json:"event_url,omitempty"`
}

// MessagesCapability represents messages capabilities
type MessagesCapability struct {
	Webhooks            *MessagesWebhooks `json:"webhooks,omitempty"`
	AuthenticateInbound bool              `json:"authenticate_inbound_media,omitempty"`
}

// MessagesWebhooks represents webhooks for messages capability
type MessagesWebhooks struct {
	InboundURL *Webhook `json:"inbound_url,omitempty"`
	StatusURL  *Webhook `json:"status_url,omitempty"`
}

// RTCCapability represents RTC capabilities
type RTCCapability struct {
	Webhooks *RTCWebhooks `json:"webhooks,omitempty"`
}

// RTCWebhooks represents webhooks for RTC capability
type RTCWebhooks struct {
	EventURL *Webhook `json:"event_url,omitempty"`
}

// VBCCapability represents VBC (Voice Business Cloud) capabilities
type VBCCapability struct{}

// VerifyCapability represents verify capabilities
type VerifyCapability struct {
	Webhooks *VerifyWebhooks `json:"webhooks,omitempty"`
}

// VerifyWebhooks represents webhooks for verify capability
type VerifyWebhooks struct {
	StatusURL *Webhook `json:"status_url,omitempty"`
}

// Webhook represents a webhook configuration
type Webhook struct {
	Address      string `json:"address"`
	HTTPMethod   string `json:"http_method,omitempty"`
	ConnectionTimeout int `json:"connection_timeout,omitempty"`
	SocketTimeout     int `json:"socket_timeout,omitempty"`
}

// ApplicationKeys represents the keys for an application
type ApplicationKeys struct {
	PublicKey  string `json:"public_key,omitempty"`
	PrivateKey string `json:"private_key,omitempty"`
}

// ApplicationsListResponse represents the response from listing applications
type ApplicationsListResponse struct {
	PageSize     int            `json:"page_size"`
	Page         int            `json:"page"`
	TotalItems   int            `json:"total_items"`
	TotalPages   int            `json:"total_pages"`
	Embedded     *EmbeddedApps  `json:"_embedded"`
}

// EmbeddedApps contains the list of applications
type EmbeddedApps struct {
	Applications []Application `json:"applications"`
}

// CreateApplication creates a new Vonage application
func (c *Client) CreateApplication(ctx context.Context, app *Application) (*Application, error) {
	resp, err := c.DoRequest(ctx, http.MethodPost, "/v2/applications", app, false)
	if err != nil {
		return nil, err
	}

	var result Application
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to create application: %w", err)
	}

	return &result, nil
}

// GetApplication retrieves a Vonage application by ID
func (c *Client) GetApplication(ctx context.Context, id string) (*Application, error) {
	resp, err := c.DoRequest(ctx, http.MethodGet, "/v2/applications/"+id, nil, false)
	if err != nil {
		return nil, err
	}

	var result Application
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	return &result, nil
}

// UpdateApplication updates an existing Vonage application
func (c *Client) UpdateApplication(ctx context.Context, id string, app *Application) (*Application, error) {
	resp, err := c.DoRequest(ctx, http.MethodPut, "/v2/applications/"+id, app, false)
	if err != nil {
		return nil, err
	}

	var result Application
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to update application: %w", err)
	}

	return &result, nil
}

// DeleteApplication deletes a Vonage application
func (c *Client) DeleteApplication(ctx context.Context, id string) error {
	resp, err := c.DoRequest(ctx, http.MethodDelete, "/v2/applications/"+id, nil, false)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return DecodeResponse(resp, nil)
	}

	resp.Body.Close()
	return nil
}

// ListApplications lists all Vonage applications
func (c *Client) ListApplications(ctx context.Context, page, pageSize int) (*ApplicationsListResponse, error) {
	path := fmt.Sprintf("/v2/applications?page=%d&page_size=%d", page, pageSize)
	resp, err := c.DoRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, err
	}

	var result ApplicationsListResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}

	return &result, nil
}
