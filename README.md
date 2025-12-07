# Headscale API Client

**This code was created by AI and requires further verification before it can be applied in production.**

A Go client library for the Headscale API based on the OpenAPI v2 specification.

## Features

- Complete coverage of the Headscale API endpoints
- Context-aware requests
- Type-safe API calls
- Comprehensive error handling
- Minimal dependencies
- Full test coverage

## Installation

```bash
go get github.com/wold9168/headscale_api
```

## Quick Start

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

    // Example: Check health
    health, err := c.Health(ctx)
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Database connectivity: %t", health.DatabaseConnectivity)
}
```

## API Coverage

The client includes methods for all Headscale API operations:

- **API Keys**: Create, list, expire, and delete API keys
- **Nodes**: Manage nodes including listing, getting, deleting, renaming, and setting routes/tags
- **Users**: Create, list, delete, and rename users
- **Pre-auth Keys**: Manage pre-authentication keys
- **Health**: Check service health
- **Policy**: Get and set ACL policies

## Documentation

See the [docs](docs/) directory for detailed documentation or check out the [examples](examples/).

## Contributing

See our contributing guidelines in the [docs](docs/) directory.
