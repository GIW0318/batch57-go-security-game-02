package task

import "errors"

// errNotImplemented marks an entry point whose behaviour is still missing.
var errNotImplemented = errors.New("not implemented")

var (
	// ErrHintLimit reports a hint budget that is zero or negative, or a new
	// hint offered after the registry has already reached the budget.
	ErrHintLimit = errors.New("tutorial hint limit is invalid or reached")
	// ErrReasonUnknown reports a suppression reason outside the four known
	// scene contexts.
	ErrReasonUnknown = errors.New("suppression context reason is unknown")
	// ErrContextUnbalanced reports a leave that has no matching enter.
	ErrContextUnbalanced = errors.New("suppression context is unbalanced")
	// ErrHintUnknown reports a hint identifier that cannot be used.
	ErrHintUnknown = errors.New("tutorial hint is unknown")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid tutorial hint snapshot")
)

// Suppression context reasons. Only these four scene contexts may open or
// close a suppression layer.
const (
	ContextCutscene = "cutscene"
	ContextCombat   = "combat"
	ContextMenu     = "menu"
	ContextLoading  = "loading"
)

// Hint eligibility states reported by the game. Only HintReady counts as
// satisfied when a hint is re-evaluated before release.
const (
	HintReady   = "ready"
	HintBlocked = "blocked"
)

// Hint registry status values.
const (
	HintWaiting = "waiting"
	HintShown   = "shown"
	HintDropped = "dropped"
)

// Hint is one entry of the tutorial hint registry.
type Hint struct {
	// ID is the hint identifier.
	ID string
	// State is the latest eligibility state reported for the hint.
	State string
	// Status is the registry status: waiting, shown or dropped.
	Status string
}

// Snapshot is the complete restorable state of one suppression coordinator.
type Snapshot struct {
	// Contexts is the suppression layer stack from bottom to top.
	Contexts []string
	// Hints is the hint registry in first-registration order.
	Hints []Hint
	// Shown lists the hint identifiers that have been displayed, in release
	// order.
	Shown []string
	// Released counts the hints released so far.
	Released int
	// Tick is the current logical tick.
	Tick int64
}

// Stats summarizes one suppression coordinator.
type Stats struct {
	Depth      int
	Registered int
	Released   int
	Dropped    int
	Shown      int
}

// TutorialHintSuppression coordinates tutorial hints against scene contexts
// that suppress them.
type TutorialHintSuppression struct {
	maxHints int
}

// NewTutorialHintSuppression creates a coordinator that accepts at most
// maxHints distinct hints.
func NewTutorialHintSuppression(maxHints int) (*TutorialHintSuppression, error) {
	return &TutorialHintSuppression{maxHints: maxHints}, nil
}

// Enter opens one suppression layer for the given scene reason.
func (s *TutorialHintSuppression) Enter(reason string) error {
	return errNotImplemented
}

// Leave closes the matching suppression layer.
func (s *TutorialHintSuppression) Leave(reason string) error {
	return errNotImplemented
}

// Suppressed reports whether at least one suppression layer is open.
func (s *TutorialHintSuppression) Suppressed() bool {
	return false
}

// Offer registers a hint or refreshes the eligibility state of a known hint.
func (s *TutorialHintSuppression) Offer(id, state string) error {
	return errNotImplemented
}

// Release lets at most one waiting hint pass at the given logical tick.
func (s *TutorialHintSuppression) Release(tick int64) (string, error) {
	return "", errNotImplemented
}

// Pending lists the waiting hint identifiers in registration order.
func (s *TutorialHintSuppression) Pending() []string {
	return nil
}

// Snapshot returns the restorable state of the coordinator.
func (s *TutorialHintSuppression) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the coordinator state with the snapshot content.
func (s *TutorialHintSuppression) Restore(snap Snapshot) error {
	return errNotImplemented
}

// Stats summarizes suppression depth and hint counters.
func (s *TutorialHintSuppression) Stats() Stats {
	return Stats{}
}
