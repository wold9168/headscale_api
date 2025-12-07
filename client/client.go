// Package client provides a client for the Headscale API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wold9168/headscale_api/types"
)

// Client represents a client for the Headscale API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// Option is a function that configures a Client.
type Option func(*Client)

// WithBaseURL sets the base URL for the client.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithAPIKey sets the API key for authentication.
func WithAPIKey(apiKey string) Option {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

// WithHTTPClient sets the HTTP client to use for requests.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// New creates a new Headscale API client.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL: "http://localhost:8080", // Default Headscale URL
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// doRequest performs an HTTP request to the API with context.
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonData)
	}

	// Create the full URL
	url := fmt.Sprintf("%s%s", c.baseURL, path)

	// Create the request
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}

	// Perform the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	return resp, nil
}

// processResponse reads and processes the response from the API.
func (c *Client) processResponse(resp *http.Response, out interface{}) error {
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-success status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// If out is not nil, unmarshal the response
	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// GetBaseURL returns the base URL of the client.
func (c *Client) GetBaseURL() string {
	return c.baseURL
}

// AddQueryParams adds query parameters to a URL.
func AddQueryParams(baseURL, path string, params map[string]string) string {
	if len(params) == 0 {
		return fmt.Sprintf("%s%s", baseURL, path)
	}

	u, err := url.Parse(fmt.Sprintf("%s%s", baseURL, path))
	if err != nil {
		return fmt.Sprintf("%s%s", baseURL, path) // return original if parsing fails
	}

	q := u.Query()
	for key, value := range params {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()

	return u.String()
}

// API Key Methods

// ListApiKeys lists all API keys.
func (c *Client) ListApiKeys(ctx context.Context) (*types.ListApiKeysResponse, error) {
	resp, err := c.doRequest(ctx, "GET", "/api/v1/apikey", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.ListApiKeysResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateApiKey creates a new API key.
func (c *Client) CreateApiKey(ctx context.Context, req *types.CreateApiKeyRequest) (*types.CreateApiKeyResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/apikey", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.CreateApiKeyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ExpireApiKey expires an API key.
func (c *Client) ExpireApiKey(ctx context.Context, req *types.ExpireApiKeyRequest) (*types.ExpireApiKeyResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/apikey/expire", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.ExpireApiKeyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DeleteApiKey deletes an API key by prefix.
func (c *Client) DeleteApiKey(ctx context.Context, prefix string) (*types.DeleteApiKeyResponse, error) {
	path := fmt.Sprintf("/api/v1/apikey/%s", prefix)
	resp, err := c.doRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.DeleteApiKeyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// Node Methods

// ListNodes lists all nodes.
func (c *Client) ListNodes(ctx context.Context, user string) (*types.ListNodesResponse, error) {
	params := make(map[string]string)
	if user != "" {
		params["user"] = user
	}

	url := AddQueryParams(c.baseURL, "/api/v1/node", params)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	var response types.ListNodesResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetNode gets a specific node by ID.
func (c *Client) GetNode(ctx context.Context, nodeID uint64) (*types.GetNodeResponse, error) {
	path := fmt.Sprintf("/api/v1/node/%d", nodeID)
	resp, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.GetNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DeleteNode deletes a node by ID.
func (c *Client) DeleteNode(ctx context.Context, nodeID uint64) (*types.DeleteNodeResponse, error) {
	path := fmt.Sprintf("/api/v1/node/%d", nodeID)
	resp, err := c.doRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.DeleteNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// RenameNode renames a node.
func (c *Client) RenameNode(ctx context.Context, nodeID uint64, newName string) (*types.RenameNodeResponse, error) {
	path := fmt.Sprintf("/api/v1/node/%d/rename/%s", nodeID, newName)
	resp, err := c.doRequest(ctx, "POST", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.RenameNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// SetTags sets tags for a node.
func (c *Client) SetTags(ctx context.Context, nodeID uint64, tags []string) (*types.SetTagsResponse, error) {
	path := fmt.Sprintf("/api/v1/node/%d/tags", nodeID)
	req := types.SetTagsRequest{
		Tags: tags,
	}
	resp, err := c.doRequest(ctx, "POST", path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.SetTagsResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// SetApprovedRoutes sets approved routes for a node.
func (c *Client) SetApprovedRoutes(ctx context.Context, nodeID uint64, routes []string) (*types.SetApprovedRoutesResponse, error) {
	path := fmt.Sprintf("/api/v1/node/%d/approve_routes", nodeID)
	req := types.SetApprovedRoutesRequest{
		Routes: routes,
	}
	resp, err := c.doRequest(ctx, "POST", path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.SetApprovedRoutesResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ExpireNode expires a node at a specific time.
func (c *Client) ExpireNode(ctx context.Context, nodeID uint64, expiry time.Time) (*types.ExpireNodeResponse, error) {
	params := make(map[string]string)
	params["expiry"] = expiry.Format(time.RFC3339)

	url := AddQueryParams(c.baseURL, fmt.Sprintf("/api/v1/node/%d/expire", nodeID), params)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	var response types.ExpireNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// MoveNode moves a node to a different user.
func (c *Client) MoveNode(ctx context.Context, nodeID uint64, user string) (*types.MoveNodeResponse, error) {
	path := fmt.Sprintf("/api/v1/node/%d/user", nodeID)
	req := types.MoveNodeRequest{
		User: user,
	}
	resp, err := c.doRequest(ctx, "POST", path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.MoveNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// RegisterNode registers a new node.
func (c *Client) RegisterNode(ctx context.Context, user, key string) (*types.RegisterNodeResponse, error) {
	params := make(map[string]string)
	if user != "" {
		params["user"] = user
	}
	if key != "" {
		params["key"] = key
	}

	url := AddQueryParams(c.baseURL, "/api/v1/node/register", params)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	var response types.RegisterNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// BackfillNodeIPs backfills node IP addresses.
func (c *Client) BackfillNodeIPs(ctx context.Context, confirmed bool) (*types.BackfillNodeIPsResponse, error) {
	params := make(map[string]string)
	params["confirmed"] = fmt.Sprintf("%t", confirmed)

	url := AddQueryParams(c.baseURL, "/api/v1/node/backfillips", params)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	var response types.BackfillNodeIPsResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DebugCreateNode creates a debug node.
func (c *Client) DebugCreateNode(ctx context.Context, req *types.DebugCreateNodeRequest) (*types.DebugCreateNodeResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/debug/node", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.DebugCreateNodeResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// User Methods

// ListUsers lists all users with optional filters.
func (c *Client) ListUsers(ctx context.Context, id string, name string, email string) (*types.ListUsersResponse, error) {
	params := make(map[string]string)
	if id != "" {
		params["id"] = id
	}
	if name != "" {
		params["name"] = name
	}
	if email != "" {
		params["email"] = email
	}

	url := AddQueryParams(c.baseURL, "/api/v1/user", params)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	var response types.ListUsersResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateUser creates a new user.
func (c *Client) CreateUser(ctx context.Context, req *types.CreateUserRequest) (*types.CreateUserResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/user", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.CreateUserResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DeleteUser deletes a user by ID.
func (c *Client) DeleteUser(ctx context.Context, userID uint64) (*types.DeleteUserResponse, error) {
	path := fmt.Sprintf("/api/v1/user/%d", userID)
	resp, err := c.doRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.DeleteUserResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// RenameUser renames a user.
func (c *Client) RenameUser(ctx context.Context, userID uint64, newName string) (*types.RenameUserResponse, error) {
	path := fmt.Sprintf("/api/v1/user/%d/rename/%s", userID, newName)
	resp, err := c.doRequest(ctx, "POST", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.RenameUserResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// PreAuthKey Methods

// ListPreAuthKeys lists all pre-authentication keys with optional user filter.
func (c *Client) ListPreAuthKeys(ctx context.Context, userID string) (*types.ListPreAuthKeysResponse, error) {
	params := make(map[string]string)
	if userID != "" {
		params["user"] = userID
	}

	url := AddQueryParams(c.baseURL, "/api/v1/preauthkey", params)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	var response types.ListPreAuthKeysResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreatePreAuthKey creates a new pre-authentication key.
func (c *Client) CreatePreAuthKey(ctx context.Context, req *types.CreatePreAuthKeyRequest) (*types.CreatePreAuthKeyResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/preauthkey", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.CreatePreAuthKeyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ExpirePreAuthKey expires a pre-authentication key.
func (c *Client) ExpirePreAuthKey(ctx context.Context, req *types.ExpirePreAuthKeyRequest) (*types.ExpirePreAuthKeyResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/preauthkey/expire", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.ExpirePreAuthKeyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// Health Methods

// Health checks the health of the Headscale service.
func (c *Client) Health(ctx context.Context) (*types.HealthResponse, error) {
	resp, err := c.doRequest(ctx, "GET", "/api/v1/health", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.HealthResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// Policy Methods

// GetPolicy retrieves the current ACL policy.
func (c *Client) GetPolicy(ctx context.Context) (*types.GetPolicyResponse, error) {
	resp, err := c.doRequest(ctx, "GET", "/api/v1/policy", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.GetPolicyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// SetPolicy sets a new ACL policy.
func (c *Client) SetPolicy(ctx context.Context, req *types.SetPolicyRequest) (*types.SetPolicyResponse, error) {
	resp, err := c.doRequest(ctx, "PUT", "/api/v1/policy", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response types.SetPolicyResponse
	err = c.processResponse(resp, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}
