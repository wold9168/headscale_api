// Package types defines the data structures for the Headscale API.
package types

import (
	"encoding/json"
	"strconv"
	"time"
)

// APIKey represents an API key in the Headscale system.
type APIKey struct {
	ID          UInt64    `json:"id"`
	Prefix      string    `json:"prefix"`
	Expiration  time.Time `json:"expiration"`
	CreatedAt   time.Time `json:"createdAt"`
	LastSeen    time.Time `json:"lastSeen"`
}

// UInt64 is a uint64 type that handles JSON marshaling/unmarshaling.
type UInt64 uint64

// UnmarshalJSON implements the json.Unmarshaler interface for UInt64.
func (u *UInt64) UnmarshalJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		*u = UInt64(x)
	case string:
		parsed, err := strconv.ParseUint(x, 10, 64)
		if err != nil {
			return err
		}
		*u = UInt64(parsed)
	}
	return nil
}

// MarshalJSON implements the json.Marshaler interface for UInt64.
func (u UInt64) MarshalJSON() ([]byte, error) {
	return json.Marshal(uint64(u))
}

// User represents a user in the Headscale system.
type User struct {
	ID           UInt64    `json:"id"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"createdAt"`
	DisplayName  string    `json:"displayName"`
	Email        string    `json:"email"`
	ProviderID   string    `json:"providerId"`
	Provider     string    `json:"provider"`
	ProfilePicURL string   `json:"profilePicUrl"`
}

// Node represents a node in the Headscale system.
type Node struct {
	ID              UInt64           `json:"id"`
	MachineKey      string           `json:"machineKey"`
	NodeKey         string           `json:"nodeKey"`
	DiscoKey        string           `json:"discoKey"`
	IPAddresses     []string         `json:"ipAddresses"`
	Name            string           `json:"name"`
	User            User             `json:"user"`
	LastSeen        time.Time        `json:"lastSeen"`
	Expiry          time.Time        `json:"expiry"`
	PreAuthKey      PreAuthKey       `json:"preAuthKey"`
	CreatedAt       time.Time        `json:"createdAt"`
	RegisterMethod  RegisterMethod   `json:"registerMethod"`
	ForcedTags      []string         `json:"forcedTags"`
	InvalidTags     []string         `json:"invalidTags"`
	ValidTags       []string         `json:"validTags"`
	GivenName       string           `json:"givenName"`
	Online          bool             `json:"online"`
	ApprovedRoutes  []string         `json:"approvedRoutes"`
	AvailableRoutes []string         `json:"availableRoutes"`
	SubnetRoutes    []string         `json:"subnetRoutes"`
}

// PreAuthKey represents a pre-authentication key in the Headscale system.
type PreAuthKey struct {
	User        User      `json:"user"`
	ID          UInt64    `json:"id"`
	Key         string    `json:"key"`
	Reusable    bool      `json:"reusable"`
	Ephemeral   bool      `json:"ephemeral"`
	Used        bool      `json:"used"`
	Expiration  time.Time `json:"expiration"`
	CreatedAt   time.Time `json:"createdAt"`
	ACLTags     []string  `json:"aclTags"`
}

// RegisterMethod represents how a node was registered.
type RegisterMethod string

const (
	RegisterMethodUnspecified RegisterMethod = "REGISTER_METHOD_UNSPECIFIED"
	RegisterMethodAuthKey     RegisterMethod = "REGISTER_METHOD_AUTH_KEY"
	RegisterMethodCLI         RegisterMethod = "REGISTER_METHOD_CLI"
	RegisterMethodOIDC        RegisterMethod = "REGISTER_METHOD_OIDC"
)

// RPCStatus represents an error response from the API.
type RPCStatus struct {
	Code    int32                  `json:"code"`
	Message string                 `json:"message"`
	Details []map[string]interface{} `json:"details"`
}

// API Key Response Types
type ListApiKeysResponse struct {
	APIKeys []APIKey `json:"apiKeys"`
}

type CreateApiKeyResponse struct {
	APIKey string `json:"apiKey"`
}

type CreateApiKeyRequest struct {
	Expiration time.Time `json:"expiration"`
}

type ExpireApiKeyRequest struct {
	Prefix string `json:"prefix"`
}

type ExpireApiKeyResponse struct{}

type DeleteApiKeyResponse struct{}

// Node Response Types
type ListNodesResponse struct {
	Nodes []Node `json:"nodes"`
}

type GetNodeResponse struct {
	Node Node `json:"node"`
}

type DeleteNodeResponse struct{}

type ExpireNodeResponse struct {
	Node Node `json:"node"`
}

type RenameNodeResponse struct {
	Node Node `json:"node"`
}

type SetTagsResponse struct {
	Node Node `json:"node"`
}

type SetApprovedRoutesResponse struct {
	Node Node `json:"node"`
}

type MoveNodeResponse struct {
	Node Node `json:"node"`
}

type RegisterNodeResponse struct {
	Node Node `json:"node"`
}

type BackfillNodeIPsResponse struct {
	Changes []string `json:"changes"`
}

type CreateNodeRequest struct {
	User      string   `json:"user"`
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	Routes    []string `json:"routes"`
}

type CreateNodeResponse struct {
	Node Node `json:"node"`
}

type ExpireNodeRequest struct {
	Expiry time.Time `json:"expiry"`
}

type SetTagsRequest struct {
	Tags []string `json:"tags"`
}

type SetApprovedRoutesRequest struct {
	Routes []string `json:"routes"`
}

type MoveNodeRequest struct {
	User string `json:"user"`
}

type DebugCreateNodeRequest struct {
	User  string   `json:"user"`
	Key   string   `json:"key"`
	Name  string   `json:"name"`
	Routes []string `json:"routes"`
}

type DebugCreateNodeResponse struct {
	Node Node `json:"node"`
}

// User Response Types
type ListUsersResponse struct {
	Users []User `json:"users"`
}

type CreateUserRequest struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	PictureURL  string `json:"pictureUrl"`
}

type CreateUserResponse struct {
	User User `json:"user"`
}

type DeleteUserResponse struct{}

type RenameUserResponse struct {
	User User `json:"user"`
}

// PreAuthKey Response Types
type ListPreAuthKeysResponse struct {
	PreAuthKeys []PreAuthKey `json:"preAuthKeys"`
}

type CreatePreAuthKeyRequest struct {
	User       string    `json:"user"`
	Reusable   bool      `json:"reusable"`
	Ephemeral  bool      `json:"ephemeral"`
	Expiration time.Time `json:"expiration"`
	ACLTags    []string  `json:"aclTags"`
}

type CreatePreAuthKeyResponse struct {
	PreAuthKey PreAuthKey `json:"preAuthKey"`
}

type ExpirePreAuthKeyRequest struct {
	User string `json:"user"`
	Key  string `json:"key"`
}

type ExpirePreAuthKeyResponse struct{}

// Health Response Types
type HealthResponse struct {
	DatabaseConnectivity bool `json:"databaseConnectivity"`
}

// Policy Response Types
type GetPolicyResponse struct {
	Policy    string    `json:"policy"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type SetPolicyRequest struct {
	Policy string `json:"policy"`
}

type SetPolicyResponse struct {
	Policy    string    `json:"policy"`
	UpdatedAt time.Time `json:"updatedAt"`
}