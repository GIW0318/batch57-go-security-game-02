package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrUnknownEquip reports an equipment the guard does not know. Requests
	// aimed at it change nothing.
	ErrUnknownEquip = errors.New("unknown equipment")
	// ErrStaleGeneration reports an impact warrant signed at an older wear
	// generation than the one the equipment carries now.
	ErrStaleGeneration = errors.New("stale wear generation")
	// ErrGenerationOverflow reports an advance request on an equipment that
	// already sits at the configured generation ceiling.
	ErrGenerationOverflow = errors.New("wear generation overflow")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid wear snapshot")
	// ErrUnknownWarrant reports an impact warrant number the guard never
	// issued for that equipment.
	ErrUnknownWarrant = errors.New("unknown impact warrant")
	// ErrUnknownSlot reports a slot the equipment does not carry.
	ErrUnknownSlot = errors.New("unknown wear slot")
	// ErrInvalidConfig reports a configuration that cannot describe a guard:
	// a negative generation ceiling, a non-positive wear ceiling or failure
	// threshold, a blank or repeated equipment identifier, or an equipment
	// without uniquely named slots.
	ErrInvalidConfig = errors.New("invalid wear generation configuration")
	// ErrInvalidImpact reports a non-positive impact amount.
	ErrInvalidImpact = errors.New("invalid impact amount")
	// ErrInvalidWarrant reports a blank impact warrant number.
	ErrInvalidWarrant = errors.New("invalid impact warrant")
)

// Config describes the equipment layout and the wear limits every equipment
// is judged on. MaxGeneration is the highest generation Advance may reach,
// MaxWear is the per-slot wear ceiling, and FailThreshold is the wear value at
// which a part counts as failed.
type Config struct {
	MaxGeneration int
	MaxWear       int
	FailThreshold int
	Equips        []EquipSpec
}

// EquipSpec names one equipment and its main slots. Slot order is kept in
// every view the guard returns.
type EquipSpec struct {
	EquipID string
	Slots   []string
}

// Warrant is an impact receipt signed at one wear generation. Generation is
// the wear generation the equipment carried when the warrant was issued, and
// an impact is only posted while that generation is still current.
type Warrant struct {
	EquipID    string
	ImpactID   string
	Generation int
}

// SparePart is one removed part kept in the spare area: its slot name, the
// wear it carried when it was removed, and the failure mode derived from that
// wear.
type SparePart struct {
	Slot   string
	Wear   int
	Failed bool
}

// SlotState is the wear and failure mode of one main slot at snapshot time.
type SlotState struct {
	Slot   string
	Wear   int
	Failed bool
}

// EquipSnapshot is the restorable state of one equipment: its wear
// generation, the wear of every main slot, and the parts kept in the spare
// area.
type EquipSnapshot struct {
	EquipID    string
	Generation int
	Slots      []SlotState
	Spares     []SparePart
}

// Snapshot is the restorable state of a whole guard: every registered
// equipment and every impact warrant number that has been issued.
type Snapshot struct {
	Equips   []EquipSnapshot
	Warrants []Warrant
}

// Stats summarizes the running guard. Impacts and Rejected count accepted and
// refused Impact calls, Wear is the sum of the wear currently held by main
// slots, and Generation is the highest wear generation among registered
// equipment.
type Stats struct {
	Impacts    int
	Rejected   int
	Wear       int
	Generation int
}

// WearGenerationGuard advances the wear generation of equipment, issues
// impact warrants bound to the current generation, posts impacts to main
// slots and restores the whole state from a snapshot.
type WearGenerationGuard struct {
	cfg Config
}

// NewWearGenerationGuard validates the configuration and returns a guard for
// the declared equipment.
func NewWearGenerationGuard(cfg Config) (*WearGenerationGuard, error) {
	return nil, errNotImplemented
}

// Advance raises the wear generation of one equipment by one step and returns
// the new generation. The parts carried so far move into the spare area and
// the main slots start at zero wear.
func (g *WearGenerationGuard) Advance(equipID string) (int, error) {
	return 0, errNotImplemented
}

// Generation reports the current wear generation of one equipment.
func (g *WearGenerationGuard) Generation(equipID string) (int, error) {
	return 0, errNotImplemented
}

// IssueWarrant signs an impact receipt for one equipment at its current wear
// generation. Issuing the same impact number again returns the original
// receipt without registering a second one.
func (g *WearGenerationGuard) IssueWarrant(equipID, impactID string) (Warrant, error) {
	return Warrant{}, errNotImplemented
}

// Impact posts one impact to a main slot using a receipt issued at the current
// wear generation. A receipt from an older generation is refused as a whole
// and leaves every slot untouched.
func (g *WearGenerationGuard) Impact(w Warrant, slot string, amount int) error {
	return errNotImplemented
}

// WearOf reports the wear currently held by one main slot.
func (g *WearGenerationGuard) WearOf(equipID, slot string) (int, error) {
	return 0, errNotImplemented
}

// SpareParts reports the parts kept in the spare area, in main slot order,
// with the wear and failure mode they carried when they were removed.
func (g *WearGenerationGuard) SpareParts(equipID string) ([]SparePart, error) {
	return nil, errNotImplemented
}

// Availability reports whether every main slot of one equipment is still
// below the failure threshold. The spare area does not take part in the
// verdict.
func (g *WearGenerationGuard) Availability(equipID string) (bool, error) {
	return false, errNotImplemented
}

// Snapshot returns the restorable state of every registered equipment and
// every registered impact warrant number.
func (g *WearGenerationGuard) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the restorable state with the snapshot content. A snapshot
// that cannot describe this guard is refused as a whole, and restoring the
// same snapshot again leaves the state unchanged.
func (g *WearGenerationGuard) Restore(s Snapshot) error {
	return errNotImplemented
}

// Stats returns a copy of the running counters and totals.
func (g *WearGenerationGuard) Stats() Stats {
	return Stats{}
}
