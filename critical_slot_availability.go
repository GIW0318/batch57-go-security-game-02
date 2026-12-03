package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrUnknownEquip reports an equipment that the fitting bench does not
	// know. Requests aimed at it change nothing.
	ErrUnknownEquip = errors.New("unknown equipment")
	// ErrUnknownSlot reports a slot that the equipment does not carry. Requests
	// aimed at it change nothing.
	ErrUnknownSlot = errors.New("unknown equipment slot")
	// ErrSlotNotCritical reports an unmark request aimed at a slot that is not
	// marked critical while the equipment still carries critical marks.
	ErrSlotNotCritical = errors.New("slot is not marked critical")
	// ErrItemUnavailable reports an assembly request for an equipment whose
	// availability verdict is false.
	ErrItemUnavailable = errors.New("equipment is unavailable")
	// ErrNoCriticalSlot reports an assembly request for an equipment that
	// carries no critical slot.
	ErrNoCriticalSlot = errors.New("equipment has no critical slot")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid availability snapshot")
	// ErrInvalidConfig reports a layout that cannot describe an availability
	// bench: a negative repair limit, a break limit that does not sit above the
	// repair limit, a non-positive factor step, a factor floor outside (0,1],
	// or an equipment without named slots.
	ErrInvalidConfig = errors.New("invalid availability configuration")
)

// SlotState is the wear state of one equipment slot. A slot moves from intact
// to repairable and then to broken as wear grows; the break limit itself still
// counts as repairable.
type SlotState int

const (
	// SlotUnknown reports a slot the bench cannot address.
	SlotUnknown SlotState = iota
	// SlotIntact reports wear at or below the repair limit.
	SlotIntact
	// SlotRepairable reports wear above the repair limit and at or below the
	// break limit.
	SlotRepairable
	// SlotBroken reports wear above the break limit.
	SlotBroken
)

// String renders the slot state for logs.
func (s SlotState) String() string {
	switch s {
	case SlotIntact:
		return "intact"
	case SlotRepairable:
		return "repairable"
	case SlotBroken:
		return "broken"
	default:
		return "unknown"
	}
}

// SlotSpec names one slot carried by an equipment.
type SlotSpec struct {
	Slot string
}

// AvailabilityConfig declares the equipment layout and the wear ladder every
// slot is judged on. RepairLimit is the highest wear that still counts as
// intact, BreakLimit is the highest wear that still counts as repairable, and
// FactorStep is the attribute factor lost for each broken non-critical slot,
// down to FactorFloor.
type AvailabilityConfig struct {
	Equips      map[string][]SlotSpec
	RepairLimit int
	BreakLimit  int
	FactorStep  float64
	FactorFloor float64
}

// AvailabilityStats summarizes one fitting bench: configured equipment, slots,
// critical marks, broken slots and equipment whose availability verdict is
// false.
type AvailabilityStats struct {
	Equips      int
	Slots       int
	Critical    int
	Broken      int
	Unavailable int
}

// CriticalSlotAvailability tracks the wear and the critical mark of every slot
// of every equipment and answers one availability verdict and one attribute
// factor per equipment. A broken critical slot makes the whole equipment
// unavailable; a broken non-critical slot only lowers the attribute factor.
type CriticalSlotAvailability struct {
	cfg AvailabilityConfig
}

// NewCriticalSlotAvailability builds a fitting bench for the layout carried by
// cfg. The constructor only records the layout; every slot starts intact and
// unmarked.
func NewCriticalSlotAvailability(cfg AvailabilityConfig) *CriticalSlotAvailability {
	return &CriticalSlotAvailability{cfg: cfg}
}

// MarkCritical marks one slot as critical. The mark survives repairs, wear and
// part swaps.
func (c *CriticalSlotAvailability) MarkCritical(equipID, slot string) error {
	return errNotImplemented
}

// UnmarkCritical removes the critical mark from one slot. A slot that is not
// the marked one reports ErrSlotNotCritical and keeps the mark as it was.
func (c *CriticalSlotAvailability) UnmarkCritical(equipID, slot string) error {
	return errNotImplemented
}

// Impact adds wear to one slot. A non-positive amount is invalid input: it
// reports success and changes nothing.
func (c *CriticalSlotAvailability) Impact(equipID, slot string, amount int) error {
	return errNotImplemented
}

// Judge reports the wear state of one slot.
func (c *CriticalSlotAvailability) Judge(equipID, slot string) SlotState {
	return SlotUnknown
}

// Repair brings one worn slot back to the intact boundary. Repairing an intact
// slot changes nothing.
func (c *CriticalSlotAvailability) Repair(equipID, slot string) error {
	return errNotImplemented
}

// SwapIn replaces the part sitting in one slot. An intact part starts unworn, a
// broken part starts past the break limit, and the critical mark of the slot
// stays as it was.
func (c *CriticalSlotAvailability) SwapIn(equipID, slot string, intact bool) error {
	return errNotImplemented
}

// Availability reports whether the whole equipment is available. The verdict is
// recomputed from every slot each time it is asked.
func (c *CriticalSlotAvailability) Availability(equipID string) bool {
	return false
}

// AttributeFactor reports the attribute factor of one equipment. Each broken
// non-critical slot lowers it by one step until the configured floor.
func (c *CriticalSlotAvailability) AttributeFactor(equipID string) float64 {
	return 0
}

// Assemble reports whether the equipment may enter assembly: it must be
// available and must carry at least one critical slot.
func (c *CriticalSlotAvailability) Assemble(equipID string) error {
	return errNotImplemented
}

// Snapshot serializes every slot state, critical mark, attribute factor step
// and availability verdict.
func (c *CriticalSlotAvailability) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the bench state with the snapshot content. Data that cannot
// describe a consistent bench is rejected and leaves the current state
// untouched.
func (c *CriticalSlotAvailability) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes the configured equipment, slots, critical marks, broken
// slots and unavailable equipment.
func (c *CriticalSlotAvailability) Stats() AvailabilityStats {
	return AvailabilityStats{}
}
