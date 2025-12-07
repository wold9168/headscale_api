package client

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	client := New()
	assert.Equal(t, "http://localhost:8080", client.GetBaseURL())
	assert.Equal(t, 30, int(client.httpClient.Timeout.Seconds()))
}

func TestWithBaseURL(t *testing.T) {
	expectedURL := "https://my-headscale.example.com"
	client := New(WithBaseURL(expectedURL))
	assert.Equal(t, expectedURL, client.GetBaseURL())
}

func TestWithAPIKey(t *testing.T) {
	expectedKey := "my-api-key"
	client := New(WithAPIKey(expectedKey))
	assert.Equal(t, expectedKey, client.apiKey)
}

func TestWithHTTPClient(t *testing.T) {
	httpClient := &http.Client{}
	client := New(WithHTTPClient(httpClient))
	assert.Equal(t, httpClient, client.httpClient)
}

func TestAddQueryParams(t *testing.T) {
	baseURL := "https://example.com"
	path := "/api/test"

	// Test with no params
	result := AddQueryParams(baseURL, path, nil)
	assert.Equal(t, "https://example.com/api/test", result)

	// Test with params
	params := map[string]string{
		"param1": "value1",
		"param2": "value2",
	}
	result = AddQueryParams(baseURL, path, params)
	assert.Equal(t, "https://example.com/api/test?param1=value1&param2=value2", result)

	// Test with empty params
	params = map[string]string{}
	result = AddQueryParams(baseURL, path, params)
	assert.Equal(t, "https://example.com/api/test", result)
}

// Test that the client can make a basic request
func TestClientBasicRequest(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "test"}`))
	}))
	defer server.Close()

	// Create a client with the test server URL
	client := New(WithBaseURL(server.URL))

	// Test that we can make a request (although this specific request won't work with our test server)
	// This is just to ensure the client can be created and used
	assert.Equal(t, server.URL, client.GetBaseURL())
}