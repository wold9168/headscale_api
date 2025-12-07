// Package main provides an example of how to use the Headscale API client.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/wold9168/headscale_api/client"
	"github.com/wold9168/headscale_api/types"
)

func main() {
	// Create a new client with your API key and Headscale server URL
	// In a real application, you'd get these from environment variables or config
	c := client.New(
		client.WithBaseURL("http://localhost:8080"), // Replace with your Headscale URL
		client.WithAPIKey("your-api-key-here"),       // Replace with your actual API key
	)

	ctx := context.Background()

	// Example 1: List all API keys
	fmt.Println("Listing API keys...")
	apiKeysResp, err := c.ListApiKeys(ctx)
	if err != nil {
		log.Printf("Error listing API keys: %v", err)
	} else {
		fmt.Printf("Found %d API keys\n", len(apiKeysResp.APIKeys))
		for _, key := range apiKeysResp.APIKeys {
			fmt.Printf("  - ID: %d, Prefix: %s, Created: %s\n",
				key.ID, key.Prefix, key.CreatedAt.Format(time.RFC3339))
		}
	}

	// Example 2: Create a new API key (with 24 hour expiration)
	fmt.Println("\nCreating a new API key with 24 hour expiration...")
	expiration := time.Now().Add(24 * time.Hour)
	createKeyReq := &types.CreateApiKeyRequest{
		Expiration: expiration,
	}
	newKeyResp, err := c.CreateApiKey(ctx, createKeyReq)
	if err != nil {
		log.Printf("Error creating API key: %v", err)
	} else {
		fmt.Printf("Created new API key: %s\n", newKeyResp.APIKey)
	}

	// Example 3: List all users
	fmt.Println("\nListing users...")
	usersResp, err := c.ListUsers(ctx, "", "", "")
	if err != nil {
		log.Printf("Error listing users: %v", err)
	} else {
		fmt.Printf("Found %d users\n", len(usersResp.Users))
		for _, user := range usersResp.Users {
			fmt.Printf("  - ID: %d, Name: %s, Created: %s\n",
				user.ID, user.Name, user.CreatedAt.Format(time.RFC3339))
		}
	}

	// Example 4: Create a new user
	fmt.Println("\nCreating a new user...")
	createUserReq := &types.CreateUserRequest{
		Name:        "example-user",
		DisplayName: "Example User",
		Email:       "example@example.com",
	}
	newUserResp, err := c.CreateUser(ctx, createUserReq)
	if err != nil {
		log.Printf("Error creating user: %v", err)
	} else {
		fmt.Printf("Created new user: ID %d, Name: %s\n",
			newUserResp.User.ID, newUserResp.User.Name)
	}

	// Example 5: List all nodes
	fmt.Println("\nListing nodes...")
	nodesResp, err := c.ListNodes(ctx, "")
	if err != nil {
		log.Printf("Error listing nodes: %v", err)
	} else {
		fmt.Printf("Found %d nodes\n", len(nodesResp.Nodes))
		for _, node := range nodesResp.Nodes {
			fmt.Printf("  - ID: %d, Name: %s, User: %s, Online: %t\n",
				node.ID, node.Name, node.User.Name, node.Online)
		}
	}

	// Example 6: Check health of the Headscale service
	fmt.Println("\nChecking health...")
	healthResp, err := c.Health(ctx)
	if err != nil {
		log.Printf("Error checking health: %v", err)
	} else {
		fmt.Printf("Health check result - Database connectivity: %t\n", healthResp.DatabaseConnectivity)
	}

	// Example 7: Get current policy
	fmt.Println("\nGetting current policy...")
	policyResp, err := c.GetPolicy(ctx)
	if err != nil {
		log.Printf("Error getting policy: %v", err)
	} else {
		fmt.Printf("Policy updated at: %s\n", policyResp.UpdatedAt.Format(time.RFC3339))
	}

	fmt.Println("\nExample completed!")
}
