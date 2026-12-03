package task

import (
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented")

var (
	// ErrDeviceUnknown reports a report or a mapping for a device that was not
	// registered when the mirror was created.
	ErrDeviceUnknown = errors.New("device not registered")
	// ErrMilestoneUnknown reports a report for a device milestone that has no
	// active mapping to a canonical milestone.
	ErrMilestoneUnknown = errors.New("device milestone mapping not registered")
	// ErrMappingConflict reports an attempt to move one device milestone to a
	// second canonical milestone.
	ErrMappingConflict = errors.New("device milestone already mapped to another canonical milestone")
	// ErrMappingLimit reports that the mapping table already holds as many
	// entries as the mirror was configured to accept.
	ErrMappingLimit = errors.New("milestone mapping limit reached")
	// ErrInvalidValue reports a progress value outside the accepted range.
	ErrInvalidValue = errors.New("progress value out of range")
	// ErrStaleSequence reports a report whose sequence number is older than the
	// last accepted sequence number of that device.
	ErrStaleSequence = errors.New("report sequence older than the accepted one")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid progress snapshot")
)

// Accepted progress value bounds. A canonical milestone is reached when its
// merged value equals MaxProgressValue.
const (
	MinProgressValue = 0
	MaxProgressValue = 100
)

// Progress is the merged view of one canonical milestone: the highest value any
// device has driven it to, whether that value is the full value, and the device
// whose report produced the value.
type Progress struct {
	Value     int
	Reached   bool
	UpdatedBy string
}

// DeviceProgress is the view one device keeps for itself: the last accepted
// value of every device milestone it reported and its last accepted sequence
// number.
type DeviceProgress struct {
	Values  map[string]int
	LastSeq int64
}

// Stats summarizes a mirror: the registered devices, the active mappings and
// the outcomes of the reports it has seen.
type Stats struct {
	Devices  int
	Mappings int
	Accepted int
	Ignored  int
	Rejected int
}

// MappingEntry is one persisted mapping from a device milestone number to a
// canonical milestone.
type MappingEntry struct {
	Device          string
	DeviceMilestone string
	Canonical       string
}

// DeviceEntry is the persisted view of one device.
type DeviceEntry struct {
	Device  string
	Values  map[string]int
	LastSeq int64
	HasSeq  bool
}

// CanonicalEntry is the persisted merged value of one canonical milestone.
type CanonicalEntry struct {
	Name      string
	Value     int
	UpdatedBy string
}

// Snapshot is the complete persisted state of a mirror: its devices, mappings,
// device views, merged milestone values and revision.
type Snapshot struct {
	Devices    []string
	Mappings   []MappingEntry
	Views      []DeviceEntry
	Canonicals []CanonicalEntry
	Revision   int64
	Accepted   int
	Ignored    int
	Rejected   int
}

// ProgressHighWater merges progress reported under per-device milestone numbers
// into canonical milestones and keeps the highest value every canonical
// milestone has reached. Reports are idempotent per device and sequence number,
// and every entry point is safe for concurrent use.
type ProgressHighWater struct {
	mu          sync.Mutex
	maxMappings int
}

// NewProgressHighWater creates a mirror that knows the given devices and
// accepts at most maxMappings device milestone mappings.
func NewProgressHighWater(devices []string, maxMappings int) *ProgressHighWater {
	return &ProgressHighWater{maxMappings: maxMappings}
}

// Map registers that one device milestone number means one canonical
// milestone. Registering the same pair again is idempotent; moving one device
// milestone to another canonical milestone reports ErrMappingConflict.
func (p *ProgressHighWater) Map(device, deviceMilestone, canonical string) error {
	return errNotImplemented
}

// Unmap disables one device milestone mapping. Reports under the number are
// treated as unregistered afterwards and the merged values do not roll back.
func (p *ProgressHighWater) Unmap(device, deviceMilestone string) error {
	return errNotImplemented
}

// Report accepts one progress report from a device. The report is idempotent
// per device and sequence number, and the merged milestone never moves down.
func (p *ProgressHighWater) Report(device, deviceMilestone string, value int, seq int64) error {
	return errNotImplemented
}

// Canonical reports the merged progress of one canonical milestone.
func (p *ProgressHighWater) Canonical(name string) (Progress, error) {
	return Progress{}, errNotImplemented
}

// DeviceView reports the values and the last sequence number one device has
// reported.
func (p *ProgressHighWater) DeviceView(device string) (DeviceProgress, error) {
	return DeviceProgress{}, errNotImplemented
}

// Unlocked reports whether one canonical milestone has reached the full value.
func (p *ProgressHighWater) Unlocked(canonical string) (bool, error) {
	return false, errNotImplemented
}

// Revision reports how many accepted reports advanced a merged value.
func (p *ProgressHighWater) Revision() int64 {
	return 0
}

// Snapshot returns the complete state of the mirror.
func (p *ProgressHighWater) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the whole state of the mirror with the snapshot content.
func (p *ProgressHighWater) Restore(snapshot Snapshot) error {
	return errNotImplemented
}

// Stats summarizes the devices, the active mappings and the report outcomes.
func (p *ProgressHighWater) Stats() Stats {
	return Stats{}
}
