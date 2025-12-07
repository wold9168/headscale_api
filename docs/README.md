# Headscale API Client

A Go client library for the Headscale API based on the OpenAPI v2 specification.

## Installation

```bash
go get github.com/wold9168/headscale_api
```

## Usage

### Basic Setup

```go
package main

import (
    "context"
    "log"

    "github.com/wold9168/headscale_api/client"
)

func main() {
    // Create a new client
    c := client.New(
        client.WithBaseURL("http://localhost:8080"),
        client.WithAPIKey("your-api-key"),
    )

    ctx := context.Background()
    
    // Use the client
    health, err := c.Health(ctx)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("Database connectivity: %t", health.DatabaseConnectivity)
}
```

## API Reference

### Client Options

- `WithBaseURL(string)` - Set the base URL for the Headscale API
- `WithAPIKey(string)` - Set the API key for authentication
- `WithHTTPClient(*http.Client)` - Set a custom HTTP client

### API Key Methods

- `ListApiKeys(ctx)` - List all API keys
- `CreateApiKey(ctx, req)` - Create a new API key
- `ExpireApiKey(ctx, req)` - Expire an existing API key
- `DeleteApiKey(ctx, prefix)` - Delete an API key by prefix

### Node Methods

- `ListNodes(ctx, user)` - List all nodes, optionally filtered by user
- `GetNode(ctx, nodeID)` - Get a specific node by ID
- `DeleteNode(ctx, nodeID)` - Delete a node by ID
- `RenameNode(ctx, nodeID, newName)` - Rename a node
- `SetTags(ctx, nodeID, tags)` - Set tags for a node
- `SetApprovedRoutes(ctx, nodeID, routes)` - Set approved routes for a node
- `ExpireNode(ctx, nodeID, expiry)` - Set expiration for a node
- `MoveNode(ctx, nodeID, user)` - Move a node to a different user
- `RegisterNode(ctx, user, key)` - Register a new node
- `BackfillNodeIPs(ctx, confirmed)` - Backfill node IP addresses
- `DebugCreateNode(ctx, req)` - Create a debug node

### User Methods

- `ListUsers(ctx, id, name, email)` - List users with optional filters
- `CreateUser(ctx, req)` - Create a new user
- `DeleteUser(ctx, userID)` - Delete a user by ID
- `RenameUser(ctx, userID, newName)` - Rename a user

### PreAuthKey Methods

- `ListPreAuthKeys(ctx, userID)` - List pre-authentication keys with optional user filter
- `CreatePreAuthKey(ctx, req)` - Create a new pre-authentication key
- `ExpirePreAuthKey(ctx, req)` - Expire a pre-authentication key

### Health Methods

- `Health(ctx)` - Check the health of the Headscale service

### Policy Methods

- `GetPolicy(ctx)` - Retrieve the current ACL policy
- `SetPolicy(ctx, req)` - Set a new ACL policy

## Examples

For complete examples, see the [examples](examples/) directory.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request
