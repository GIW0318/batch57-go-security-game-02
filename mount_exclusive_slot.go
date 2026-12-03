package task

import "errors"

// errNotImplemented is returned by every entry point until the module is
// filled in.
var errNotImplemented = errors.New("not implemented")

var (
	// ErrContextNotFound reports an unknown mount context number.
	ErrContextNotFound = errors.New("mount context not found")
	// ErrSlotBusy reports that the source already holds an occupancy the
	// request may not share.
	ErrSlotBusy = errors.New("exclusive slot is busy")
	// ErrBadPhase reports that the context is not in a phase that allows the
	// requested operation.
	ErrBadPhase = errors.New("mount context phase does not allow the operation")
	// ErrUnknownParam reports a mount parameter outside the fixed write set.
	ErrUnknownParam = errors.New("unknown mount parameter")
	// ErrAlreadyAttached reports that the context already has a mount target.
	ErrAlreadyAttached = errors.New("mount context is already attached")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid mount slot snapshot")
)

// Context phases. A context starts opened, becomes created when it holds an
// occupancy, and ends released after Release.
const (
	PhaseOpened   = "opened"
	PhaseCreated  = "created"
	PhaseReleased = "released"
)

// SnapshotVersion is the only snapshot layout this build accepts.
const SnapshotVersion = 1

// Param is one mount parameter of a context.
type Param struct {
	Key   string
	Value string
}

// ContextView is the read-only projection of one mount context inside a
// snapshot.
type ContextView struct {
	ID        string
	Source    string
	FSType    string
	Params    []Param
	Digest    string
	SlotKey   string
	Phase     string
	Target    string
	Attached  bool
	Exclusive bool
}

// Occupancy is one entry of the occupancy table inside a snapshot.
type Occupancy struct {
	Source  string
	Holder  string
	Digest  string
	SlotKey string
}

// Snapshot is a point-in-time copy of the context table, the occupancy table
// and the layout version.
type Snapshot struct {
	Version  int
	Contexts []ContextView
	Occupied []Occupancy
	NextID   int
}

// Stats summarizes the slot.
type Stats struct {
	Contexts int
	Occupied int
	Attached int
	Rejected int
}

// ExclusiveMountSlot arbitrates exclusive mount contexts by source and
// parameter digest.
type ExclusiveMountSlot struct{}

// NewExclusiveMountSlot creates an empty slot.
func NewExclusiveMountSlot() *ExclusiveMountSlot {
	return &ExclusiveMountSlot{}
}

// Open allocates a context number for a source and filesystem type.
func (s *ExclusiveMountSlot) Open(source, fstype string) (string, error) {
	return "", errNotImplemented
}

// SetParam writes one mount parameter before the context is created.
func (s *ExclusiveMountSlot) SetParam(id, key, value string) error {
	return errNotImplemented
}

// Create turns an opened context into a created context and claims the
// occupancy of its source.
func (s *ExclusiveMountSlot) Create(id string, exclusive bool) error {
	return errNotImplemented
}

// Attach records the mount target of a created context.
func (s *ExclusiveMountSlot) Attach(id, target string) error {
	return errNotImplemented
}

// Release drops the occupancy of a context and moves it to the released
// phase.
func (s *ExclusiveMountSlot) Release(id string) error {
	return errNotImplemented
}

// Holder reports the current occupant of a source.
func (s *ExclusiveMountSlot) Holder(source string) (string, bool) {
	return "", false
}

// Digest reports the parameter digest of a context.
func (s *ExclusiveMountSlot) Digest(id string) (string, error) {
	return "", errNotImplemented
}

// Params reports a read-only copy of the parameters of a context.
func (s *ExclusiveMountSlot) Params(id string) ([]Param, error) {
	return nil, errNotImplemented
}

// Snapshot copies the context table, the occupancy table and the version.
func (s *ExclusiveMountSlot) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the slot state with a previously captured snapshot.
func (s *ExclusiveMountSlot) Restore(snap Snapshot) error {
	return errNotImplemented
}

// Stats summarizes contexts, occupancies and rejected creates.
func (s *ExclusiveMountSlot) Stats() Stats {
	return Stats{}
}
