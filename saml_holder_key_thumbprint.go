package task

import "errors"

// errNotImplemented is returned by every public entry that has no behaviour yet.
var errNotImplemented = errors.New("not implemented")

var (
	// ErrMaterialMissing reports an assertion that carries no holder key
	// material, or a lookup for a material that was never bound to an
	// assertion.
	ErrMaterialMissing = errors.New("holder key material is missing")
	// ErrThumbprintMismatch reports that no material matches the declared
	// thumbprint after normalization.
	ErrThumbprintMismatch = errors.New("declared thumbprint matches no material")
	// ErrThumbprintMalformed reports a thumbprint that is not a non-empty
	// even-length hexadecimal string once separators are removed.
	ErrThumbprintMalformed = errors.New("thumbprint is not a valid hex string")
	// ErrChainUntrusted reports a matched thumbprint that is not in the
	// trusted set of the identity provider.
	ErrChainUntrusted = errors.New("thumbprint chain is not trusted")
	// ErrProofReused reports a holder proof number that was already consumed.
	ErrProofReused = errors.New("holder proof has already been used")
	// ErrAssertionRejected reports a holder assertion that was rejected.
	ErrAssertionRejected = errors.New("holder assertion rejected")
	// ErrThumbprintRevoked reports a matched thumbprint that has been revoked.
	ErrThumbprintRevoked = errors.New("thumbprint has been revoked")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid holder key snapshot")
)

// HolderKeyMaterial is one key carried by a holder-of-key assertion.
type HolderKeyMaterial struct {
	ID         string
	Chain      string
	Thumbprint string
}

// AssertionResult records the outcome of one holder-of-key assertion.
type AssertionResult struct {
	AssertionID string
	ProofID     string
	Accepted    bool
	Tick        int64
}

// Stats summarizes the trusted thumbprints, revoked thumbprints and assertion
// outcomes held by one validator.
type Stats struct {
	Trusted  int
	Revoked  int
	Accepted int
	Rejected int
	Reused   int
}

// Snapshot is a portable copy of the validator state.
type Snapshot struct {
	materials []HolderKeyMaterial
}

// SamlHolderKeyThumbprint matches holder key material against the thumbprint
// declared by a holder-of-key assertion and keeps the proof numbers that were
// already consumed.
type SamlHolderKeyThumbprint struct {
	maxProofs int
}

// NewSamlHolderKeyThumbprint creates a validator with a hard limit on the
// number of proof numbers held at one time.
func NewSamlHolderKeyThumbprint(maxProofs int) *SamlHolderKeyThumbprint {
	return &SamlHolderKeyThumbprint{maxProofs: maxProofs}
}

// RegisterTrustedThumbprint adds one thumbprint to the trusted set of an
// identity provider.
func (s *SamlHolderKeyThumbprint) RegisterTrustedThumbprint(spID, thumbprint string) error {
	return errNotImplemented
}

// RevokeThumbprint removes one thumbprint from the trusted set of an identity
// provider and records the revocation.
func (s *SamlHolderKeyThumbprint) RevokeThumbprint(spID, thumbprint string) error {
	return errNotImplemented
}

// Validate checks one holder-of-key assertion against its declared thumbprint
// and the trusted set of the identity provider.
func (s *SamlHolderKeyThumbprint) Validate(spID, assertionID string, materials []HolderKeyMaterial, declaredThumbprint, proofID string, tick int64) error {
	return errNotImplemented
}

// ConsumeProof records one holder proof number as used.
func (s *SamlHolderKeyThumbprint) ConsumeProof(proofID string) error {
	return errNotImplemented
}

// Expire releases proof numbers older than the logical liveness window and
// returns how many numbers were released.
func (s *SamlHolderKeyThumbprint) Expire(tick int64) int {
	return 0
}

// GetMaterial reports the holder key material bound to an accepted assertion.
func (s *SamlHolderKeyThumbprint) GetMaterial(assertionID string) (HolderKeyMaterial, error) {
	return HolderKeyMaterial{}, errNotImplemented
}

// Snapshot serializes the trusted thumbprints, revoked thumbprints, used proof
// numbers, assertion results and material records.
func (s *SamlHolderKeyThumbprint) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the validator state with the snapshot content.
func (s *SamlHolderKeyThumbprint) Restore(snapshot Snapshot) error {
	return errNotImplemented
}

// Stats summarizes trusted thumbprints, revocations and assertion outcomes.
func (s *SamlHolderKeyThumbprint) Stats() Stats {
	return Stats{}
}
