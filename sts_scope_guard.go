package task

import "errors"

// errNotImplemented marks entry points whose behavior is not filled in yet.
var errNotImplemented = errors.New("not implemented")

var (
	// ErrHostInvalid reports a host name that is not a bare lowercase domain.
	ErrHostInvalid = errors.New("host name is invalid")
	// ErrMaxAgeInvalid reports a negative policy lifetime.
	ErrMaxAgeInvalid = errors.New("max age is invalid")
	// ErrHeaderInvalid reports a policy field combination that cannot be stored.
	ErrHeaderInvalid = errors.New("policy field combination is invalid")
	// ErrPolicyNotFound reports that no stored policy applies to a host.
	ErrPolicyNotFound = errors.New("no policy applies to the host")
	// ErrHostLimit reports that the guard already holds the maximum number of
	// host entries.
	ErrHostLimit = errors.New("host limit reached")
	// ErrStaleGeneration reports a snapshot whose generation is older than the
	// generation already held by the guard.
	ErrStaleGeneration = errors.New("snapshot generation is stale")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid policy snapshot")
)

// Policy is one strict transport policy resolved for a host.
type Policy struct {
	// Host is the host the policy was resolved for.
	Host string
	// MaxAge is the policy lifetime in seconds as observed.
	MaxAge int64
	// IncludeSubDomains extends the policy to hosts below the stored host.
	IncludeSubDomains bool
	// Preload marks a policy that may be embedded in client defaults.
	Preload bool
	// Generation is the generation of the stored record that supplied the
	// policy.
	Generation int64
	// Origin is the host that owns the stored record: the host itself for an
	// exact entry, or an ancestor host for inherited coverage.
	Origin string
}

// Verdict is the outcome of judging one request against the effective policy.
type Verdict struct {
	// Upgrade reports that a plaintext request must be raised to encryption.
	Upgrade bool
	// Policy is the effective policy the verdict was based on; it is the zero
	// value when no policy applies.
	Policy Policy
}

// Generation is the version number returned for one stored policy update.
type Generation int64

// ScopeStats summarizes the host entries held by one guard.
type ScopeStats struct {
	// Hosts is the number of stored host entries.
	Hosts int
	// Covered is the number of stored entries that include subdomains.
	Covered int
	// Inherited is the number of stored hosts that also fall inside the
	// coverage of an ancestor entry.
	Inherited int
	// Expired is the number of entries removed by Sweep so far.
	Expired int
}

// StsScopeGuard stores strict transport policies per host and resolves them
// along the parent domain chain.
type StsScopeGuard struct {
	maxHosts int
}

// NewStsScopeGuard creates a guard that holds at most maxHosts host entries.
func NewStsScopeGuard(maxHosts int) *StsScopeGuard {
	return &StsScopeGuard{maxHosts: maxHosts}
}

// Observe stores the policy of one host, replacing an earlier entry for the
// same host, and reports the generation of the new entry.
func (g *StsScopeGuard) Observe(host string, maxAge int64, includeSubDomains, preload bool, tick int64) (Generation, error) {
	return 0, errNotImplemented
}

// Check judges one request scheme against the effective policy of a host.
func (g *StsScopeGuard) Check(host, scheme string, tick int64) (Verdict, error) {
	return Verdict{}, errNotImplemented
}

// Resolve returns the effective policy of a host.
func (g *StsScopeGuard) Resolve(host string, tick int64) (Policy, error) {
	return Policy{}, errNotImplemented
}

// InScope reports whether any stored policy applies to a host.
func (g *StsScopeGuard) InScope(host string, tick int64) (bool, error) {
	return false, errNotImplemented
}

// Clear removes the stored entry of one host.
func (g *StsScopeGuard) Clear(host string, tick int64) error {
	return errNotImplemented
}

// Sweep removes entries whose lifetime ended at or before tick and reports how
// many entries it removed.
func (g *StsScopeGuard) Sweep(tick int64) int {
	return 0
}

// Snapshot serializes the stored policies, the generation and the coverage
// relations of the guard.
func (g *StsScopeGuard) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the guard content with a snapshot payload.
func (g *StsScopeGuard) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes the host entries of the guard.
func (g *StsScopeGuard) Stats() ScopeStats {
	return ScopeStats{}
}
