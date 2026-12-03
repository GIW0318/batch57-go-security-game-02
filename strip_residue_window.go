package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrUnknownSigil reports a sigil identifier that was never registered or
	// a band that falls outside the configured tier table.
	ErrUnknownSigil = errors.New("unknown sigil")
	// ErrUnknownSlot reports an equipment or slot number that the window does
	// not know. Requests aimed at it change nothing.
	ErrUnknownSlot = errors.New("unknown slot")
	// ErrResidueActive reports an anchor refused because the slot already
	// carries a sigil or a residue of the same affix group.
	ErrResidueActive = errors.New("residue active")
	// ErrEmptySlot reports a strip request on a slot that carries neither a
	// sigil nor a residue.
	ErrEmptySlot = errors.New("empty slot")
	// ErrInvalidTick reports a negative tick advance.
	ErrInvalidTick = errors.New("invalid tick")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid residue snapshot")
)

// Config carries the residue length of every sigil band. A band is valid only
// while its index falls inside TierTicks.
type Config struct {
	TierTicks []int64
}

// StripResult is the outcome of stripping one slot. Stripped is false for a
// slot that is already empty but still carries a residue.
type StripResult struct {
	Stripped     bool
	SigilID      string
	ResidueTicks int64
}

// Residue is the affix group left behind on one slot and the logical ticks it
// still has to run.
type Residue struct {
	Group     string
	Remaining int64
}

// SlotSnapshot is the restorable state of one slot: the sigil it carries, if
// any, and the residue with its remaining ticks.
type SlotSnapshot struct {
	EquipID      string
	Slot         int
	SigilID      string
	ResidueGroup string
	ResidueTicks int64
}

// Snapshot is the restorable state of a whole window: the logical tick
// counter, the running counters and every registered slot.
type Snapshot struct {
	Ticks int64
	Stats Stats
	Slots []SlotSnapshot
}

// Stats summarizes the running window.
type Stats struct {
	Anchored int
	Stripped int
	Blocked  int
	Expired  int
}

// StripResidueWindow tracks the sigils anchored on equipment slots, the
// residue left behind by stripping and the logical ticks that age it.
type StripResidueWindow struct {
	cfg Config
}

// NewStripResidueWindow returns a window that reads residue lengths from cfg.
func NewStripResidueWindow(cfg Config) *StripResidueWindow {
	return &StripResidueWindow{cfg: cfg}
}

// RegisterSigil records a sigil with its band and affix group.
func (w *StripResidueWindow) RegisterSigil(sigilID string, band int, group string) error {
	return errNotImplemented
}

// Anchor places a registered sigil on one slot of one equipment.
func (w *StripResidueWindow) Anchor(sigilID, equipID string, slot int) error {
	return errNotImplemented
}

// Strip removes the sigil carried by one slot and leaves a residue.
func (w *StripResidueWindow) Strip(equipID string, slot int) (StripResult, error) {
	return StripResult{}, errNotImplemented
}

// ResidueOf reports the residue held by one slot.
func (w *StripResidueWindow) ResidueOf(equipID string, slot int) (Residue, error) {
	return Residue{}, errNotImplemented
}

// ResidueTicks reports the remaining ticks of the residue held by one slot.
func (w *StripResidueWindow) ResidueTicks(equipID string, slot int) int {
	return 0
}

// Anchorable reports whether one affix group may anchor on one slot right
// now, without changing any state.
func (w *StripResidueWindow) Anchorable(equipID string, slot int, group string) (bool, error) {
	return false, errNotImplemented
}

// AdvanceTicks moves the logical tick counter forward by n.
func (w *StripResidueWindow) AdvanceTicks(n int64) error {
	return errNotImplemented
}

// Snapshot returns the restorable state of the window.
func (w *StripResidueWindow) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the restorable state with the snapshot content.
func (w *StripResidueWindow) Restore(s Snapshot) error {
	return errNotImplemented
}

// Stats returns a copy of the running counters.
func (w *StripResidueWindow) Stats() Stats {
	return Stats{}
}
