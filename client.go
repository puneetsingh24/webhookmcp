package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL              = "https://devapi.lrinternal.com/v2/manage"
	defaultTokenURL      = "https://dev-puneet.devhub.lrinternal.com/service/oauth/token"
	defaultTokenAudience = "https://devapi.lrinternal.com/v2/manage"
)

type LoginRadiusClient struct {
	apiKey        string
	apiSecret     string
	httpClient    *http.Client
	bearerToken   string
	tokenURL      string
	tokenAudience string
}

// Webhook represents a webhook configuration
type Webhook struct {
	ID                   string                 `json:"Id"`
	TargetUrl            string                 `json:"TargetUrl"`
	Event                string                 `json:"Event"`
	CreatedDate          string                 `json:"CreatedDate"`
	LastModifiedDate     string                 `json:"LastModifiedDate"`
	SecretName           string                 `json:"SecretName"`
	Name                 string                 `json:"Name"`
	IsIntegrationWebhook bool                   `json:"IsIntegrationWebhook"`
	Headers              map[string]string      `json:"Headers,omitempty"`
	QueryParams          map[string]string      `json:"QueryParams,omitempty"`
	Authentication       *WebhookAuthentication `json:"Authentication,omitempty"`
}

// WebhookAuthentication represents authentication configuration
type WebhookAuthentication struct {
	AuthType    string       `json:"AuthType"`
	BasicAuth   *BasicAuth   `json:"BasicAuth,omitempty"`
	BearerToken *BearerToken `json:"BearerToken,omitempty"`
}

type BasicAuth struct {
	Username string  `json:"Username"`
	Password *string `json:"Password,omitempty"`
}

type BearerToken struct {
	Token *string `json:"Token,omitempty"`
}

// WebhookListResponse represents the response for listing webhooks
type WebhookListResponse struct {
	Data []Webhook `json:"Data"`
}

// WebhookCreateRequest represents the request to create a webhook
type WebhookCreateRequest struct {
	Event          string                 `json:"Event"`
	TargetUrl      string                 `json:"TargetUrl"`
	Name           string                 `json:"Name,omitempty"`
	SecretName     string                 `json:"SecretName,omitempty"`
	CustomObjects  string                 `json:"CustomObjects,omitempty"`
	Headers        map[string]string      `json:"Headers,omitempty"`
	QueryParams    map[string]string      `json:"QueryParams,omitempty"`
	Authentication *WebhookAuthentication `json:"Authentication,omitempty"`
}

// WebhookUpdateRequest represents the request to update a webhook
type WebhookUpdateRequest struct {
	TargetUrl      string                 `json:"TargetUrl"`
	Name           *string                `json:"Name,omitempty"`
	SecretName     string                 `json:"SecretName,omitempty"`
	CustomObjects  string                 `json:"CustomObjects,omitempty"`
	Headers        map[string]string      `json:"Headers,omitempty"`
	QueryParams    map[string]string      `json:"QueryParams,omitempty"`
	Authentication *WebhookAuthentication `json:"Authentication,omitempty"`
}

// DeleteResponse represents the delete operation response
type DeleteResponse struct {
	IsDeleted bool `json:"IsDeleted"`
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Message     string `json:"Message"`
	Description string `json:"Description"`
	ErrorCode   int    `json:"ErrorCode"`
	Code        *int   `json:"Code,omitempty"`
}

func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("%s: %s (ErrorCode: %d)", e.Message, e.Description, e.ErrorCode)
}

// NewLoginRadiusClient creates a new LoginRadius API client
func NewLoginRadiusClient(apiKey, apiSecret string) *LoginRadiusClient {
	return &LoginRadiusClient{
		apiKey:        apiKey,
		apiSecret:     apiSecret,
		httpClient:    &http.Client{Timeout: 30 * time.Second},
		tokenURL:      defaultTokenURL,
		tokenAudience: defaultTokenAudience,
	}
}

// SetTokenURL sets a custom token URL (optional, uses default if not set)
func (c *LoginRadiusClient) SetTokenURL(url string) {
	if url != "" {
		c.tokenURL = url
	}
}

// SetTokenAudience sets a custom token audience (optional, uses default if not set)
func (c *LoginRadiusClient) SetTokenAudience(audience string) {
	if audience != "" {
		c.tokenAudience = audience
	}
}

// TokenRequest represents the OAuth2 token request
type TokenRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	GrantType    string `json:"grant_type"`
	Audience     string `json:"audience"`
}

// TokenResponse represents the OAuth2 token response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// authenticate gets a bearer token using M2M authentication
func (c *LoginRadiusClient) authenticate(ctx context.Context) error {
	tokenReq := TokenRequest{
		ClientID:     c.apiKey,
		ClientSecret: c.apiSecret,
		GrantType:    "client_credentials",
		Audience:     c.tokenAudience,
	}

	jsonData, err := json.Marshal(tokenReq)
	if err != nil {
		return fmt.Errorf("failed to marshal token request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, bytes.NewReader(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(respBody, &tokenResp); err != nil {
		return fmt.Errorf("failed to unmarshal token response: %w", err)
	}

	c.bearerToken = tokenResp.AccessToken
	return nil
}

// doRequest performs an HTTP request with authentication
func (c *LoginRadiusClient) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	// Ensure we have a bearer token
	if c.bearerToken == "" {
		if err := c.authenticate(ctx); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}
	}

	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.bearerToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for error responses
	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err != nil {
			return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
		}
		return &errResp
	}

	// Parse success response
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// ListWebhooks retrieves all webhook configurations
func (c *LoginRadiusClient) ListWebhooks(ctx context.Context) (*WebhookListResponse, error) {
	var response WebhookListResponse
	err := c.doRequest(ctx, http.MethodGet, "/webhooks", nil, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

// GetWebhook retrieves a specific webhook by ID
func (c *LoginRadiusClient) GetWebhook(ctx context.Context, hookID string) (*Webhook, error) {
	var webhook Webhook
	path := fmt.Sprintf("/webhooks/%s", hookID)
	err := c.doRequest(ctx, http.MethodGet, path, nil, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// CreateWebhook creates a new webhook configuration
func (c *LoginRadiusClient) CreateWebhook(ctx context.Context, req WebhookCreateRequest) (*Webhook, error) {
	var webhook Webhook
	err := c.doRequest(ctx, http.MethodPost, "/webhooks", req, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// UpdateWebhook updates an existing webhook configuration
func (c *LoginRadiusClient) UpdateWebhook(ctx context.Context, hookID string, req WebhookUpdateRequest) (*Webhook, error) {
	var webhook Webhook
	path := fmt.Sprintf("/webhooks/%s", hookID)
	err := c.doRequest(ctx, http.MethodPut, path, req, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// DeleteWebhook deletes a webhook configuration
func (c *LoginRadiusClient) DeleteWebhook(ctx context.Context, hookID string) error {
	var response DeleteResponse
	path := fmt.Sprintf("/webhooks/%s", hookID)
	err := c.doRequest(ctx, http.MethodDelete, path, nil, &response)
	if err != nil {
		return err
	}
	if !response.IsDeleted {
		return fmt.Errorf("webhook was not deleted")
	}
	return nil
}

// ListWebhookEvents retrieves all available webhook event types
func (c *LoginRadiusClient) ListWebhookEvents(ctx context.Context) ([]string, error) {
	// Based on the OpenAPI spec, this endpoint returns a single string (enum value)
	// But logically it should return all available events
	// We'll return the predefined list of events from the spec
	events := []string{
		"Login", "Register", "UpdateProfile", "ResetPassword", "ChangePassword",
		"EmailVerification", "AddEmail", "RemoveEmail", "BlockAccount", "DeleteAccount",
		"SetUsername", "AssignRoles", "UnassignRoles", "SetPassword", "LinkAccount",
		"UnlinkAccount", "UpdatePhoneId", "VerifyPhoneNumber", "InvalidateEmailVerification",
		"RemoveRoleContext", "CreateCustomObject", "UpdateCustomObject", "DeleteCustomObject",
		"InvalidatePhoneVerification", "RemovePhoneId", "ConsentProfileUpdate", "SetPIN",
		"ResetPIN", "ChangePIN", "UpdateUid", "OrgCreated", "OrgUpdated", "OrgDeleted",
		"OrgRoleCreated", "OrgRoleUpdated", "OrgRoleDeleted", "OrgConnectionCreated",
		"OrgConnectionUpdated", "OrgConnectionDeleted", "OrgMembershipCreated",
		"OrgMembershipUpdated", "OrgMembershipDeleted", "OrgInvitationCreated",
	}
	return events, nil
}
