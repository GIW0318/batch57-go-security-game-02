package task

import "errors"

// errNotImplemented marks public entry points whose behaviour still has to be
// supplied by the implementation under test.
var errNotImplemented = errors.New("not implemented")

var (
	// ErrPolicyUnknown reports a service provider and operation pair that has
	// no usable confirmation method set registered.
	ErrPolicyUnknown = errors.New("policy is not registered")
	// ErrMethodMissing reports a validation call that carried no confirmation
	// statement at all.
	ErrMethodMissing = errors.New("no confirmation method was supplied")
	// ErrMethodNotAllowed reports a confirmation method outside the set that
	// was registered for the operation.
	ErrMethodNotAllowed = errors.New("confirmation method is not allowed")
	// ErrAssertionReused reports an assertion identifier that was already
	// accepted and has not been released.
	ErrAssertionReused = errors.New("assertion was already accepted")
	// ErrAssertionExpired reports an assertion that arrived at or past the end
	// of a confirmation's validity.
	ErrAssertionExpired = errors.New("assertion has expired")
	// ErrRecipientMismatch reports a confirmation issued for another recipient
	// than the one the assertion was delivered to.
	ErrRecipientMismatch = errors.New("confirmation recipient does not match")
	// ErrPolicyDisabled reports a registered policy pair that has been turned
	// off.
	ErrPolicyDisabled = errors.New("policy is disabled")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid policy snapshot")
)

// snapshotVersion identifies the snapshot layout accepted by Restore.
const snapshotVersion = 1

// ConfirmationMethod is one subject confirmation statement carried by an
// assertion: how the subject proved possession, the recipient it was issued
// for and the logical tick at which it stops being valid.
type ConfirmationMethod struct {
	Method       string
	Recipient    string
	NotOnOrAfter int64
}

// AssertionAcceptancePolicy is the method set a service provider registers for
// one operation, together with its disabled marker.
type AssertionAcceptancePolicy struct {
	SPID      string
	Operation string
	Methods   []string
	Disabled  bool
}

// PolicyStats summarizes what a policy has accepted, rejected and expired.
type PolicyStats struct {
	Accepted int
	Rejected int
	Expired  int
}

// SamlConfirmationMethodPolicy decides whether an assertion may establish a
// session for a service provider and operation. The record budget bounds how
// many accepted assertion identifiers are held at once.
type SamlConfirmationMethodPolicy struct {
	maxAssertions int
}

// NewSamlConfirmationMethodPolicy creates a policy with a hard budget on the
// number of accepted assertion identifiers it keeps at one time.
func NewSamlConfirmationMethodPolicy(maxAssertions int) *SamlConfirmationMethodPolicy {
	return &SamlConfirmationMethodPolicy{maxAssertions: maxAssertions}
}

// SetPolicy registers the confirmation methods allowed for one service
// provider and operation. Re-registering the same pair replaces the set.
func (p *SamlConfirmationMethodPolicy) SetPolicy(spID, operation string, methods []string) error {
	return errNotImplemented
}

// DisablePolicy turns a registered pair off. Disabling is final for that pair
// until it is registered again.
func (p *SamlConfirmationMethodPolicy) DisablePolicy(spID, operation string) error {
	return errNotImplemented
}

// GetPolicy reports the registered method set and the disabled marker.
func (p *SamlConfirmationMethodPolicy) GetPolicy(spID, operation string) (AssertionAcceptancePolicy, error) {
	return AssertionAcceptancePolicy{}, errNotImplemented
}

// Validate decides one assertion against the registered policy. It records the
// assertion identifier when the assertion is accepted.
func (p *SamlConfirmationMethodPolicy) Validate(spID, operation, assertionID string, confirmations []ConfirmationMethod, recipient string, tick int64) error {
	return errNotImplemented
}

// ConsumeAssertion releases the accepted record held for an assertion so its
// identifier may be presented again.
func (p *SamlConfirmationMethodPolicy) ConsumeAssertion(assertionID string) error {
	return errNotImplemented
}

// Expire clears accepted assertion records that are no longer valid at the
// given logical tick and returns how many records were released.
func (p *SamlConfirmationMethodPolicy) Expire(tick int64) int {
	return 0
}

// Snapshot serializes the registered policies, their disabled markers and the
// accepted assertion identifiers.
func (p *SamlConfirmationMethodPolicy) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the policy state with the snapshot content after checking
// it against the configured record budget.
func (p *SamlConfirmationMethodPolicy) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes accepted, rejected and expired assertions.
func (p *SamlConfirmationMethodPolicy) Stats() PolicyStats {
	return PolicyStats{}
}
