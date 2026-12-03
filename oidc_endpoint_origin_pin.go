package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrProviderUnknown reports a provider identifier that has no registration.
	ErrProviderUnknown = errors.New("identity provider is unknown")
	// ErrIssuerMismatch reports a blank issuer or an issuer that does not match
	// the value registered for the provider.
	ErrIssuerMismatch = errors.New("issuer does not match the provider registration")
	// ErrOriginMismatch reports a missing or foreign token endpoint origin or
	// jwks origin.
	ErrOriginMismatch = errors.New("endpoint origin does not match the provider registration")
	// ErrRedirectRefused reports a token endpoint response that is a redirect;
	// the redirect is never followed.
	ErrRedirectRefused = errors.New("token endpoint redirect is refused")
	// ErrMetadataExpired reports provider metadata that is at or past its
	// deadline, or that has already been marked expired.
	ErrMetadataExpired = errors.New("provider metadata has expired")
	// ErrStateUnknown reports an authorization state that is not available for
	// the provider.
	ErrStateUnknown = errors.New("authorization state is unknown")
	// ErrExchangeDenied reports a token exchange that is refused.
	ErrExchangeDenied = errors.New("token exchange is denied")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid provider snapshot")
)

// Supported origin schemes and their default ports. An origin without an
// explicit port is compared with the default port of its scheme.
const (
	SchemeHTTP  = "http"
	SchemeHTTPS = "https"
	PortHTTP    = "80"
	PortHTTPS   = "443"
)

// ProviderMetadata is the binding of one provider: the issuer identifier, the
// token endpoint origin, the jwks origin and the deadline of the metadata.
type ProviderMetadata struct {
	Issuer      string
	TokenOrigin string
	JwksOrigin  string
	ExpiresTick int64
}

// Grant is the credential issued for one redeemed authorization code.
type Grant struct {
	Provider   string
	Code       string
	IssuedTick int64
}

// ProviderBinding is the serialized form of one provider registration.
type ProviderBinding struct {
	ProviderID  string
	Issuer      string
	TokenOrigin string
	JwksOrigin  string
	ExpiresTick int64
}

// StateBinding is the serialized form of one authorization state.
type StateBinding struct {
	ProviderID  string
	State       string
	RedirectURI string
	Code        string
	BeginTick   int64
	Issuer      string
	TokenOrigin string
	JwksOrigin  string
	Responded   bool
	Consumed    bool
}

// Snapshot carries the provider bindings, the authorization states and the
// providers already marked expired.
type Snapshot struct {
	Providers []ProviderBinding
	States    []StateBinding
	Expired   []string
}

// Stats summarizes providers, states and refused exchanges.
type Stats struct {
	Active  int
	Expired int
	Denied  int
	States  int
}

// OidcEndpointOriginPin binds each provider's issuer identifier, token
// endpoint origin and jwks origin together and checks the binding before a
// token exchange.
type OidcEndpointOriginPin struct {
	skewTicks int64
}

// NewOidcEndpointOriginPin creates a pin that tolerates the given clock skew
// when a callback is compared with the begin tick.
func NewOidcEndpointOriginPin(skewTicks int64) (*OidcEndpointOriginPin, error) {
	return &OidcEndpointOriginPin{skewTicks: skewTicks}, nil
}

// Register stores or refreshes the metadata of one provider. A blank issuer is
// refused; a blank token endpoint origin or jwks origin is refused; a repeated
// registration may only move the deadline forward.
func (o *OidcEndpointOriginPin) Register(providerID, issuer, tokenOrigin, jwksOrigin string, expiresTick int64) error {
	return errNotImplemented
}

// Begin issues one authorization state for a provider and records the redirect
// address used by the authorization request.
func (o *OidcEndpointOriginPin) Begin(providerID, state, redirectURI string, tick int64) error {
	return errNotImplemented
}

// Callback accepts an authorization response for the provider after checking
// the issuer identifier and the token endpoint origin against the registered
// binding. A rejected response leaves the state answerable.
func (o *OidcEndpointOriginPin) Callback(providerID, issuer, tokenOrigin, code string, tick int64) error {
	return errNotImplemented
}

// Exchange redeems one authorization code for a grant after checking the
// provider binding, the metadata deadline and the one-time use of the state.
func (o *OidcEndpointOriginPin) Exchange(providerID, code string, tick int64) (Grant, error) {
	return Grant{}, errNotImplemented
}

// RefreshMetadata moves the metadata deadline of one provider forward.
func (o *OidcEndpointOriginPin) RefreshMetadata(providerID string, expiresTick, tick int64) error {
	return errNotImplemented
}

// Expire marks every provider whose deadline is at or before the given tick as
// expired and returns how many providers changed state.
func (o *OidcEndpointOriginPin) Expire(tick int64) int {
	return 0
}

// GetMetadata returns a copy of the registered metadata of one provider.
func (o *OidcEndpointOriginPin) GetMetadata(providerID string) (ProviderMetadata, bool) {
	return ProviderMetadata{}, false
}

// Snapshot serializes the provider bindings, the authorization states and the
// expired marks of the pin.
func (o *OidcEndpointOriginPin) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the pin content with the snapshot content.
func (o *OidcEndpointOriginPin) Restore(snapshot Snapshot) error {
	return errNotImplemented
}

// Stats summarizes active providers, expired providers, refused exchanges and
// the number of authorization states on record.
func (o *OidcEndpointOriginPin) Stats() Stats {
	return Stats{}
}
