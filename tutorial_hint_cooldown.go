package task

import "errors"

// errNotImplemented marks an entry point whose behaviour is still missing.
var errNotImplemented = errors.New("not implemented")

var (
	// ErrHintUnknown reports an identifier that was never registered.
	ErrHintUnknown = errors.New("tutorial hint is not registered")
	// ErrCooldownInvalid reports a cooldown length that is zero or negative.
	ErrCooldownInvalid = errors.New("tutorial hint cooldown length is invalid")
	// ErrContextUnknown reports a blank context key.
	ErrContextUnknown = errors.New("tutorial hint context is invalid")
	// ErrHintSuppressed reports a write against a permanently suppressed hint.
	ErrHintSuppressed = errors.New("tutorial hint is permanently suppressed")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid tutorial hint snapshot")
	// ErrTickRegressed reports a logical tick that moves backwards.
	ErrTickRegressed = errors.New("logical tick moved backwards")
)

// CurrentSnapshotVersion is the snapshot format version this store writes and
// reads back.
const CurrentSnapshotVersion = 1

// CooldownWindow is one recorded dismissal of a hint inside one context key.
type CooldownWindow struct {
	// HintID is the hint the dismissal belongs to.
	HintID string
	// Context is the player or scene key the hint was dismissed in.
	Context string
	// DismissedTick is the logical tick of the dismissal.
	DismissedTick int
	// Length is the cooldown length that was in force at that dismissal.
	Length int
}

// HintStat summarizes one registered hint.
type HintStat struct {
	// ID is the registered hint identifier.
	ID string
	// Once reports the one-time display mark carried by the hint.
	Once bool
	// Suppressed reports whether the hint is permanently suppressed.
	Suppressed bool
	// EligibleCount counts the eligibility queries that answered true.
	EligibleCount int
	// CoolingContexts counts the context windows still cooling.
	CoolingContexts int
}

// HintStats summarizes the registered hints. Hints are ordered by identifier so
// repeated calls over the same state produce the same result.
type HintStats struct {
	// Hints holds one entry per registered hint.
	Hints []HintStat
	// Suppressed counts the permanently suppressed hints.
	Suppressed int
	// CoolingContexts counts every context window still cooling.
	CoolingContexts int
	// LastTick is the highest logical tick the store has observed.
	LastTick int
}

// TutorialHintCooldown keeps the dismissal tick, the cooldown window and the
// permanent suppression of tutorial hints apart per hint and per context key.
type TutorialHintCooldown struct {
	defaultCooldown int
}

// NewTutorialHintCooldown creates a store whose hints share the given default
// cooldown length until a per-hint length is set.
func NewTutorialHintCooldown(defaultCooldown int) *TutorialHintCooldown {
	return &TutorialHintCooldown{defaultCooldown: defaultCooldown}
}

// Register records one hint with its one-time display mark. Registering the
// same identifier again keeps the existing record.
func (t *TutorialHintCooldown) Register(id string, once bool) error {
	return errNotImplemented
}

// SetCooldown sets the cooldown length used by dismissals that happen after
// this call.
func (t *TutorialHintCooldown) SetCooldown(id string, ticks int) error {
	return errNotImplemented
}

// Dismiss records a player closing a hint inside one context key at one
// logical tick.
func (t *TutorialHintCooldown) Dismiss(id, context string, tick int) error {
	return errNotImplemented
}

// Suppress marks a hint as permanently suppressed by the player.
func (t *TutorialHintCooldown) Suppress(id string) error {
	return errNotImplemented
}

// ClearCooldown drops the cooldown window of one hint inside one context key.
func (t *TutorialHintCooldown) ClearCooldown(id, context string) error {
	return errNotImplemented
}

// Eligible reports whether a hint may trigger again in one context at one
// logical tick.
func (t *TutorialHintCooldown) Eligible(id, context string, tick int) (bool, error) {
	return false, errNotImplemented
}

// CooldownOf reports the recorded cooldown window of one hint inside one
// context key.
func (t *TutorialHintCooldown) CooldownOf(id, context string) (CooldownWindow, bool) {
	return CooldownWindow{}, false
}

// Remaining reports how many logical ticks are left before the hint may
// trigger again inside one context key.
func (t *TutorialHintCooldown) Remaining(id, context string, tick int) int {
	return 0
}

// Snapshot serializes the suppression marks, the one-time marks and every
// recorded cooldown window.
func (t *TutorialHintCooldown) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the store state with the snapshot content.
func (t *TutorialHintCooldown) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes the registered hints, their suppression marks and their
// cooling contexts.
func (t *TutorialHintCooldown) Stats() HintStats {
	return HintStats{}
}
