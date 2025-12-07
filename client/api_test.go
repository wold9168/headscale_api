package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/wold9168/headscale_api/types"
)

// TestHealthEndpoint tests the Health endpoint with a mock server
func TestHealthEndpoint(t *testing.T) {
	// Create a test server that returns health info
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify that the request is for the correct endpoint
		assert.Equal(t, "/api/v1/health", r.URL.Path)

		// Return a health response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		healthResp := &types.HealthResponse{
			DatabaseConnectivity: true,
		}
		json.NewEncoder(w).Encode(healthResp)
	}))
	defer server.Close()

	// Create a client with the test server URL
	client := New(WithBaseURL(server.URL))

	// Call the Health method
	ctx := context.Background()
	result, err := client.Health(ctx)

	// Verify the result
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.DatabaseConnectivity)
}

// TestListUsersEndpoint tests the ListUsers endpoint with a mock server
func TestListUsersEndpoint(t *testing.T) {
	// Create a test server that returns a list of users
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify that the request is for the correct endpoint
		assert.Equal(t, "/api/v1/user", r.URL.Path)

		// Return a list of users
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		usersResp := &types.ListUsersResponse{
			Users: []types.User{
				{
					ID:        types.UInt64(1),
					Name:      "testuser",
					CreatedAt: time.Now(),
				},
			},
		}
		json.NewEncoder(w).Encode(usersResp)
	}))
	defer server.Close()

	// Create a client with the test server URL
	client := New(WithBaseURL(server.URL))

	// Call the ListUsers method with no filters
	ctx := context.Background()
	result, err := client.ListUsers(ctx, "", "", "")

	// Verify the result
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Users, 1)
	assert.Equal(t, types.UInt64(1), result.Users[0].ID)
	assert.Equal(t, "testuser", result.Users[0].Name)
}
