// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
)

// RedactProduct represents the product type for redaction
type RedactProduct string

const (
	RedactProductSMS             RedactProduct = "sms"
	RedactProductVoice           RedactProduct = "voice"
	RedactProductNumberInsight   RedactProduct = "number-insight"
	RedactProductVerify          RedactProduct = "verify"
	RedactProductVerifySDK       RedactProduct = "verify-sdk"
	RedactProductMessages        RedactProduct = "messages"
	RedactProductWorkflows       RedactProduct = "workflows"
)

// RedactType represents what type of data to redact
type RedactType string

const (
	RedactTypeInbound  RedactType = "inbound"
	RedactTypeOutbound RedactType = "outbound"
)

// RedactRequest represents a request to redact a transaction
type RedactRequest struct {
	// ID is the transaction ID to redact (message-id for SMS, call-uuid for voice, etc.)
	ID string `json:"id"`
	// Product is the product the transaction belongs to
	Product RedactProduct `json:"product"`
	// Type is the type of transaction (inbound or outbound) - required for SMS
	Type RedactType `json:"type,omitempty"`
}

// RedactTransaction redacts a transaction record
// This operation is irreversible and will permanently remove personally identifiable
// information (PII) from the transaction record
func (c *Client) RedactTransaction(ctx context.Context, req *RedactRequest) error {
	path := "/v1/redact/transaction"
	resp, err := c.DoRequest(ctx, http.MethodPost, path, req, false)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 204 No Content is the expected success response
	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	// Handle errors
	if resp.StatusCode >= 400 {
		var apiErr APIError
		if err := DecodeResponse(resp, &apiErr); err != nil {
			return fmt.Errorf("redact failed with status %d", resp.StatusCode)
		}
		return &apiErr
	}

	return nil
}

// RedactSMSTransaction is a convenience method to redact an SMS transaction
func (c *Client) RedactSMSTransaction(ctx context.Context, messageID string, direction RedactType) error {
	return c.RedactTransaction(ctx, &RedactRequest{
		ID:      messageID,
		Product: RedactProductSMS,
		Type:    direction,
	})
}

// RedactVoiceTransaction is a convenience method to redact a Voice transaction
func (c *Client) RedactVoiceTransaction(ctx context.Context, callUUID string, direction RedactType) error {
	return c.RedactTransaction(ctx, &RedactRequest{
		ID:      callUUID,
		Product: RedactProductVoice,
		Type:    direction,
	})
}

// RedactVerifyTransaction is a convenience method to redact a Verify transaction
func (c *Client) RedactVerifyTransaction(ctx context.Context, requestID string) error {
	return c.RedactTransaction(ctx, &RedactRequest{
		ID:      requestID,
		Product: RedactProductVerify,
	})
}

// RedactMessagesTransaction is a convenience method to redact a Messages API transaction
func (c *Client) RedactMessagesTransaction(ctx context.Context, messageUUID string, direction RedactType) error {
	return c.RedactTransaction(ctx, &RedactRequest{
		ID:      messageUUID,
		Product: RedactProductMessages,
		Type:    direction,
	})
}

// RedactNumberInsightTransaction is a convenience method to redact a Number Insight transaction
func (c *Client) RedactNumberInsightTransaction(ctx context.Context, requestID string) error {
	return c.RedactTransaction(ctx, &RedactRequest{
		ID:      requestID,
		Product: RedactProductNumberInsight,
	})
}
