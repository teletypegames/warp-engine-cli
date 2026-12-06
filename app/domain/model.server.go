package domain

import "encoding/json"

// LocalURL is the address of WarpEngine Local on this machine with its
// default port; "warp-engine login" signs in there when it is given no URL.
const LocalURL = "http://127.0.0.1:7470"

// SignInTokenFile is the sign-in method of an engine whose token is in a
// file on this machine (WarpEngine Local): [ServerModel.SignIn] lists it.
const SignInTokenFile = "token-file"

// SignInDevice is the sign-in method of an engine that approves devices in
// the browser: [ServerModel.SignIn] lists it.
const SignInDevice = "device"

// ServerModel is what an engine says about itself at /.well-known/warp-engine.
// Older engines do not answer there; their fields are then zero.
type ServerModel struct {
	// Engine is always "warp-engine".
	Engine string `json:"engine"`
	// Version is the engine's version, "5.5.3".
	Version string `json:"version"`
	// API is the version of the catalog API (WECP) it serves.
	API int `json:"api"`
	// Name is the host's display name.
	Name string `json:"name"`
	// Profile is "server" for a hosted engine, "local" for WarpEngine Local.
	Profile string `json:"profile"`
	// SignIn lists the sign-in methods: [SignInDevice], [SignInTokenFile].
	SignIn []string `json:"signIn"`
	// AdminAPI is the path of the Admin API, or empty when it is off.
	AdminAPI string `json:"adminApi"`
	// Admin reports whether the admin web UI is on.
	Admin bool `json:"admin"`
	// Feeds are the public feeds of the catalog descriptor (GET /api/service),
	// filled by [AuthServiceInterface.Describe]; nil when the engine does not
	// serve the catalog API.
	Feeds []ServiceFeedModel `json:"feeds,omitempty"`
}

// Feed capabilities of the catalog descriptor, in the order the engine lists
// them ([ServiceFeedModel.Capabilities]).
const (
	// CapabilityStatic: the feed writes files (a directory).
	CapabilityStatic = "static"
	// CapabilityDynamic: the feed answers requests.
	CapabilityDynamic = "dynamic"
	// CapabilityPushing: the feed sends changes to others.
	CapabilityPushing = "pushing"
	// CapabilityReceiving: the feed takes changes from others.
	CapabilityReceiving = "receiving"
)

// ServiceModel is the part of the catalog descriptor (GET /api/service) this
// program reads: the WECP version and the public feeds. Decoding it applies
// the api 8 reading: below api 9 every feed has no capabilities and no
// version, whatever the engine sent.
type ServiceModel struct {
	// API is the WECP version, api.version.
	API int
	// Feeds are the public feeds, in the engine's order.
	Feeds []ServiceFeedModel
}

// UnmarshalJSON decodes a catalog descriptor tolerantly: an api given as a
// bare number, a missing feeds list and fields of an unexpected type are
// taken as absent; it fails only on input that is not a JSON object.
func (s *ServiceModel) UnmarshalJSON(data []byte) error {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	items := []json.RawMessage{}
	_ = json.Unmarshal(fields["feeds"], &items)
	*s = ServiceModel{API: apiVersionOf(fields["api"])}
	for _, item := range items {
		feed, ok := decodeServiceFeed(item)
		if !ok {
			continue
		}
		if s.API < 9 {
			feed.Audience = ""
			feed.Capabilities = []string{}
			feed.Version = nil
		}
		s.Feeds = append(s.Feeds, feed)
	}
	return nil
}

// ServiceFeedModel is one public feed of the catalog descriptor.
type ServiceFeedModel struct {
	// Key is the feed key, by default its type.
	Key string `json:"key"`
	// Type is the feed type: wecp, directory, assembly64, forks, activity_pub
	// or one of the host's.
	Type string `json:"type"`
	// Audience is who may read it, "public"; empty below api 9.
	Audience string `json:"audience,omitempty"`
	// Capabilities are a subset of [CapabilityStatic], [CapabilityDynamic],
	// [CapabilityPushing] and [CapabilityReceiving]; empty below api 9.
	Capabilities []string `json:"capabilities"`
	// Version is the version of the feed's own contract (WECP: the api number,
	// directory: 2, the others from 1), or nil below api 9.
	Version *int `json:"version"`
	// Platforms are the platforms it carries; empty for every platform.
	Platforms []string `json:"platforms"`
}

// apiVersionOf reads the api field of a descriptor: {"version": N} or a bare
// N; anything else is 0.
func apiVersionOf(raw json.RawMessage) int {
	number := 0
	if json.Unmarshal(raw, &number) == nil {
		return number
	}
	block := struct {
		Version int `json:"version"`
	}{}
	if json.Unmarshal(raw, &block) == nil {
		return block.Version
	}
	return 0
}

// decodeServiceFeed decodes one feed field by field, so a field of an
// unexpected type is left empty instead of failing the descriptor; ok is
// false when item is not an object.
func decodeServiceFeed(item json.RawMessage) (ServiceFeedModel, bool) {
	fields := map[string]json.RawMessage{}
	if json.Unmarshal(item, &fields) != nil {
		return ServiceFeedModel{}, false
	}
	feed := ServiceFeedModel{Capabilities: []string{}, Platforms: []string{}}
	_ = json.Unmarshal(fields["key"], &feed.Key)
	_ = json.Unmarshal(fields["type"], &feed.Type)
	_ = json.Unmarshal(fields["audience"], &feed.Audience)
	feed.Capabilities = stringsOf(fields["capabilities"])
	feed.Platforms = stringsOf(fields["platforms"])
	version := 0
	if json.Unmarshal(fields["version"], &version) == nil && fields["version"] != nil && string(fields["version"]) != "null" {
		feed.Version = &version
	}
	return feed, true
}

// stringsOf reads a JSON array of strings, skipping the items that are not
// strings; anything else is an empty list.
func stringsOf(raw json.RawMessage) []string {
	items := []json.RawMessage{}
	values := []string{}
	if json.Unmarshal(raw, &items) != nil {
		return values
	}
	for _, item := range items {
		value := ""
		if json.Unmarshal(item, &value) == nil {
			values = append(values, value)
		}
	}
	return values
}

// Supports reports whether s lists the sign-in method method.
func (s ServerModel) Supports(method string) bool {
	for _, known := range s.SignIn {
		if known == method {
			return true
		}
	}
	return false
}

// PrincipalModel is who the server takes the token for (GET /me).
type PrincipalModel struct {
	// Label is the token's label, or nil.
	Label *string `json:"label"`
	// OwnerType is the kind of account the token belongs to, or nil.
	OwnerType *string `json:"ownerType"`
	// OwnerID is the account's identifier, or nil.
	OwnerID *int `json:"ownerId"`
	// Scopes are the scopes the token carries.
	Scopes []string `json:"scopes"`
	// Unrestricted reports a token that may use every resource.
	Unrestricted bool `json:"unrestricted"`
	// TokenPrefix is the first characters of the token, to recognise it.
	TokenPrefix *string `json:"tokenPrefix"`
	// ExpiresAt is when the token stops working (RFC 3339), or nil for never.
	ExpiresAt *string `json:"expiresAt"`
	// Resources are the Admin API resources the token may use.
	Resources []string `json:"resources"`
	// ReadOnly reports an engine whose Admin API only reads.
	ReadOnly bool `json:"readOnly"`
	// MCP reports whether the engine serves the Admin API over MCP too.
	MCP bool `json:"mcp"`
}

// DeviceGrantModel is a started device sign-in: the code the person types
// in the browser and the code this program polls with.
type DeviceGrantModel struct {
	// DeviceCode is the secret this program polls with.
	DeviceCode string `json:"deviceCode"`
	// UserCode is the code the person checks or types, "ABCD-1234".
	UserCode string `json:"userCode"`
	// VerificationURL is the page that approves the sign-in.
	VerificationURL string `json:"verificationUrl"`
	// VerificationURLComplete is VerificationURL with the code filled in.
	VerificationURLComplete string `json:"verificationUrlComplete"`
	// Scopes are the scopes asked for.
	Scopes []string `json:"scopes"`
	// Interval is how many seconds to wait between two polls.
	Interval int `json:"interval"`
	// ExpiresIn is how many seconds the codes live.
	ExpiresIn int `json:"expiresIn"`
}

// Token states of a device sign-in poll ([TokenPollModel.State]).
const (
	// TokenPending: the person has not answered yet.
	TokenPending = "pending"
	// TokenApproved: approved; the poll carries the token.
	TokenApproved = "approved"
	// TokenDenied: the person refused.
	TokenDenied = "denied"
	// TokenExpired: the codes expired.
	TokenExpired = "expired"
)

// TokenPollModel is one answer of polling a device sign-in.
type TokenPollModel struct {
	// State is one of [TokenPending], [TokenApproved], [TokenDenied], [TokenExpired].
	State string `json:"state"`
	// Token is the new token, only with [TokenApproved].
	Token string `json:"token"`
}

// DefaultScopes are the scopes a device sign-in asks for when none are named:
// reading and changing everything except the tokens.
var DefaultScopes = []string{"admin:read", "admin:write"}

// Scopes the Admin API knows.
const (
	// ScopeRead reads every resource.
	ScopeRead = "admin:read"
	// ScopeWrite creates, changes and deletes them.
	ScopeWrite = "admin:write"
	// ScopeTokens manages application tokens and reads generated sign-ins.
	ScopeTokens = "admin:tokens"
	// ScopePair pairs another engine for sync.
	ScopePair = "sync:pair"
)
