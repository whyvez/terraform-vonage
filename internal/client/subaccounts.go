// Copyright (c) Keelco
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"fmt"
	"net/http"
)

// Subaccount represents a Vonage subaccount
type Subaccount struct {
	APIKey                   string `json:"api_key,omitempty"`
	Name                     string `json:"name"`
	PrimaryAccountAPIKey     string `json:"primary_account_api_key,omitempty"`
	UsePrimaryAccountBalance bool   `json:"use_primary_account_balance"`
	CreatedAt                string `json:"created_at,omitempty"`
	Suspended                bool   `json:"suspended,omitempty"`
	Balance                  *Balance `json:"balance,omitempty"`
	Secret                   string `json:"secret,omitempty"`
}

// Balance represents account balance
type Balance struct {
	Value          float64 `json:"value"`
	Currency       string  `json:"currency"`
	CreditLimit    float64 `json:"credit_limit,omitempty"`
	AutoReload     bool    `json:"auto_reload,omitempty"`
}

// SubaccountsListResponse represents the response from listing subaccounts
type SubaccountsListResponse struct {
	Embedded *EmbeddedSubaccounts `json:"_embedded"`
}

// EmbeddedSubaccounts contains the list of subaccounts
type EmbeddedSubaccounts struct {
	PrimaryAccount *Subaccount   `json:"primary_account"`
	Subaccounts    []Subaccount  `json:"subaccounts"`
}

// CreateSubaccountRequest represents the request to create a subaccount
type CreateSubaccountRequest struct {
	Name                     string `json:"name"`
	Secret                   string `json:"secret,omitempty"`
	UsePrimaryAccountBalance bool   `json:"use_primary_account_balance"`
}

// UpdateSubaccountRequest represents the request to update a subaccount
type UpdateSubaccountRequest struct {
	Name                     string `json:"name,omitempty"`
	UsePrimaryAccountBalance *bool  `json:"use_primary_account_balance,omitempty"`
	Suspended                *bool  `json:"suspended,omitempty"`
}

// CreditTransferRequest represents a credit transfer request
type CreditTransferRequest struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
}

// CreditTransferResponse represents the response from a credit transfer
type CreditTransferResponse struct {
	ID                   string  `json:"id"`
	From                 string  `json:"from"`
	To                   string  `json:"to"`
	Amount               float64 `json:"amount"`
	Reference            string  `json:"reference,omitempty"`
	CreatedAt            string  `json:"created_at"`
}

// BalanceTransferRequest represents a balance transfer request
type BalanceTransferRequest struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
	Reference string `json:"reference,omitempty"`
}

// CreateSubaccount creates a new subaccount
func (c *Client) CreateSubaccount(ctx context.Context, req *CreateSubaccountRequest) (*Subaccount, error) {
	path := fmt.Sprintf("/accounts/%s/subaccounts", c.APIKey)
	resp, err := c.DoRequest(ctx, http.MethodPost, path, req, false)
	if err != nil {
		return nil, err
	}

	var result Subaccount
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to create subaccount: %w", err)
	}

	return &result, nil
}

// GetSubaccount retrieves a subaccount by API key
func (c *Client) GetSubaccount(ctx context.Context, subaccountKey string) (*Subaccount, error) {
	path := fmt.Sprintf("/accounts/%s/subaccounts/%s", c.APIKey, subaccountKey)
	resp, err := c.DoRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, err
	}

	var result Subaccount
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to get subaccount: %w", err)
	}

	return &result, nil
}

// UpdateSubaccount updates a subaccount
func (c *Client) UpdateSubaccount(ctx context.Context, subaccountKey string, req *UpdateSubaccountRequest) (*Subaccount, error) {
	path := fmt.Sprintf("/accounts/%s/subaccounts/%s", c.APIKey, subaccountKey)
	resp, err := c.DoRequest(ctx, http.MethodPatch, path, req, false)
	if err != nil {
		return nil, err
	}

	var result Subaccount
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to update subaccount: %w", err)
	}

	return &result, nil
}

// ListSubaccounts lists all subaccounts
func (c *Client) ListSubaccounts(ctx context.Context) (*SubaccountsListResponse, error) {
	path := fmt.Sprintf("/accounts/%s/subaccounts", c.APIKey)
	resp, err := c.DoRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, err
	}

	var result SubaccountsListResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to list subaccounts: %w", err)
	}

	return &result, nil
}

// TransferCredit transfers credit between accounts
func (c *Client) TransferCredit(ctx context.Context, req *CreditTransferRequest) (*CreditTransferResponse, error) {
	path := fmt.Sprintf("/accounts/%s/credit-transfers", c.APIKey)
	resp, err := c.DoRequest(ctx, http.MethodPost, path, req, false)
	if err != nil {
		return nil, err
	}

	var result CreditTransferResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to transfer credit: %w", err)
	}

	return &result, nil
}

// TransferBalance transfers balance between accounts
func (c *Client) TransferBalance(ctx context.Context, req *BalanceTransferRequest) (*CreditTransferResponse, error) {
	path := fmt.Sprintf("/accounts/%s/balance-transfers", c.APIKey)
	resp, err := c.DoRequest(ctx, http.MethodPost, path, req, false)
	if err != nil {
		return nil, err
	}

	var result CreditTransferResponse
	if err := DecodeResponse(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to transfer balance: %w", err)
	}

	return &result, nil
}
