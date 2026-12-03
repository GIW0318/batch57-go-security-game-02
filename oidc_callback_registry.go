package task

import (
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented")

var (
	// ErrCallbackUnknown reports a callback address that has no registration
	// for the named provider.
	ErrCallbackUnknown = errors.New("callback is not registered for the provider")
	// ErrCallbackMismatch reports a callback address that differs from the
	// named provider's registration in protocol, host, port or path.
	ErrCallbackMismatch = errors.New("callback does not match the provider registration")
	// ErrCallbackDisabled reports a callback address whose registration is
	// marked disabled.
	ErrCallbackDisabled = errors.New("callback registration is disabled")
	// ErrStateUnknown reports a state string that was never begun, was already
	// answered, or was swept after its lifetime.
	ErrStateUnknown = errors.New("state string is unknown")
	// ErrStateExpired reports a state string whose lifetime has elapsed.
	ErrStateExpired = errors.New("state string has expired")
	// ErrOwnershipConflict reports an attempt to register a callback address
	// that already belongs to another provider.
	ErrOwnershipConflict = errors.New("callback address belongs to another provider")
	// ErrLimitExceeded reports that the registration ceiling is reached.
	ErrLimitExceeded = errors.New("callback registration limit reached")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid callback registry snapshot")
)

// StateLifetimeTicks is the number of logical ticks a state string stays
// answerable after Begin.
const StateLifetimeTicks = 600

// CallbackResult describes one accepted callback answer.
type CallbackResult struct {
	ProviderID string
	URI        string
	State      string
	IssuedAt   int
	AcceptedAt int
}

// RegistrationView is one callback registration as reported by Registrations.
type RegistrationView struct {
	ProviderID string
	URI        string
	Disabled   bool
}

// CallbackStats summarizes the registrations and state strings of a registry.
type CallbackStats struct {
	Providers int
	Callbacks int
	Disabled  int
	Pending   int
	Accepted  int
	Expired   int
}

type callbackRegistration struct {
	providerID string
	uri        string
	scheme     string
	host       string
	hostname   string
	port       string
	path       string
	disabled   bool
	seq        int
}

type callbackState struct {
	state      string
	providerID string
	key        string
	issued     int
	consumed   bool
	acceptedAt int
}

// OidcCallbackRegistry holds callback addresses per provider, locks the
// provider and callback used by each authorization start, and answers a
// callback only against the registration of the provider that started it.
type OidcCallbackRegistry struct {
	mu            sync.RWMutex
	maxCallbacks  int
	nextSeq       int
	expired       int
	registrations map[string]map[string]*callbackRegistration
	states        map[string]*callbackState
}

// NewOidcCallbackRegistry creates a registry with a ceiling on the number of
// callback registrations it accepts.
func NewOidcCallbackRegistry(maxCallbacks int) *OidcCallbackRegistry {
	return &OidcCallbackRegistry{
		maxCallbacks:  maxCallbacks,
		registrations: make(map[string]map[string]*callbackRegistration),
		states:        make(map[string]*callbackState),
	}
}

// Register adds one callback address for a provider. Registering the same
// address again for the same provider is idempotent and also lifts a disable
// mark.
func (o *OidcCallbackRegistry) Register(providerID, uri string) error {
	return errNotImplemented
}

// Disable marks one registered callback address as disabled without removing
// its registration.
func (o *OidcCallbackRegistry) Disable(providerID, uri string) error {
	return errNotImplemented
}

// Begin records a state string for one provider and one of its registered
// callback addresses, locking both to the state.
func (o *OidcCallbackRegistry) Begin(providerID, uri, state string, tick int) error {
	return errNotImplemented
}

// Callback answers one callback, checking the provider and the callback
// address against the registration and consuming the state once.
func (o *OidcCallbackRegistry) Callback(providerID, uri, state string, tick int) (CallbackResult, error) {
	return CallbackResult{}, errNotImplemented
}

// Expire sweeps the unanswered state strings whose lifetime has elapsed and
// returns how many were removed.
func (o *OidcCallbackRegistry) Expire(tick int) int {
	return 0
}

// Registrations reports the callback registrations of one provider, or every
// provider when the provider argument is empty.
func (o *OidcCallbackRegistry) Registrations(providerID string) []RegistrationView {
	return nil
}

// CheckRegistered reports whether one callback address is registered for the
// named provider.
func (o *OidcCallbackRegistry) CheckRegistered(providerID, uri string) (bool, error) {
	return false, errNotImplemented
}

// Snapshot serializes the registrations, disable marks and unanswered state
// strings of the registry.
func (o *OidcCallbackRegistry) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the registry content with the snapshot payload.
func (o *OidcCallbackRegistry) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes registrations and state strings by state.
func (o *OidcCallbackRegistry) Stats() CallbackStats {
	return CallbackStats{}
}
