package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrDialogLimit reports a non-positive dialog limit, or an admission that
	// would exceed the configured number of active dialogs.
	ErrDialogLimit = errors.New("dialog limit reached")
	// ErrTombstoneExpired reports a non-positive tombstone retention window.
	ErrTombstoneExpired = errors.New("tombstone retention window must be positive")
	// ErrDialogTerminated reports a request for a dialog whose tombstone is
	// still retained.
	ErrDialogTerminated = errors.New("dialog has been terminated")
	// ErrDialogNotFound reports a dialog identifier the table does not hold.
	ErrDialogNotFound = errors.New("dialog not found")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid dialog tombstone snapshot")
)

// Request methods observed by the table. The method name is recorded for the
// session audit only and never changes an admission decision.
const (
	MethodInvite = "INVITE"
	MethodBye    = "BYE"
	MethodCancel = "CANCEL"
	MethodAck    = "ACK"
)

// Snapshot is the transferable state of one dialog table. Active is the set of
// active dialog identifiers, Tombstones the retained terminated ones, Expires
// maps each retained tombstone to the logical tick at which it expires and
// Limit is the number of active dialogs the table admits.
type Snapshot struct {
	Active     []string
	Tombstones []string
	Expires    map[string]int64
	Limit      int
}

// Stats summarizes the dialog table. Expired counts tombstones released by
// Expire and Rejected counts requests the table refused.
type Stats struct {
	Active     int
	Tombstones int
	Expired    int
	Rejected   int
}

// SipDialogTombstone keeps the active dialogs of one registration table, the
// tombstone of every terminated dialog and the retention window that governs
// how long a tombstone refuses late requests.
type SipDialogTombstone struct {
	maxDialogs     int64
	tombstoneTicks int64
}

// NewSipDialogTombstone creates a dialog table that admits at most maxDialogs
// active dialogs and retains each tombstone for tombstoneTicks logical ticks.
func NewSipDialogTombstone(maxDialogs, tombstoneTicks int64) (*SipDialogTombstone, error) {
	return &SipDialogTombstone{maxDialogs: maxDialogs, tombstoneTicks: tombstoneTicks}, nil
}

// Terminate moves an active dialog to a tombstone at the given logical tick.
func (t *SipDialogTombstone) Terminate(dialogID string, tick int64) error {
	return errNotImplemented
}

// Admit registers a request of a dialog and admits a new dialog as active.
func (t *SipDialogTombstone) Admit(dialogID, method string) error {
	return errNotImplemented
}

// IsTombstone reports whether the dialog is still inside its retention window.
func (t *SipDialogTombstone) IsTombstone(dialogID string) bool {
	return false
}

// Expire releases every tombstone whose retention window ended at or before
// the given tick and returns how many were released.
func (t *SipDialogTombstone) Expire(tick int64) int {
	return 0
}

// Usage reports the number of active dialogs and the configured limit.
func (t *SipDialogTombstone) Usage() (active, limit int) {
	return 0, 0
}

// ActiveCount reports the number of active dialogs.
func (t *SipDialogTombstone) ActiveCount() int {
	return 0
}

// TombstoneCount reports the number of retained tombstones.
func (t *SipDialogTombstone) TombstoneCount() int {
	return 0
}

// List returns the identifiers of the dialogs the table still tracks, sorted.
func (t *SipDialogTombstone) List() []string {
	return nil
}

// Snapshot returns a copy of the active dialogs, tombstones, expiry ticks and
// quota.
func (t *SipDialogTombstone) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the table state with snapshot content.
func (t *SipDialogTombstone) Restore(s Snapshot) error {
	return errNotImplemented
}

// Stats summarizes active dialogs, retained tombstones and refusal counters.
func (t *SipDialogTombstone) Stats() Stats {
	return Stats{}
}
