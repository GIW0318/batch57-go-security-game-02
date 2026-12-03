package task

import (
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented")

var (
	// ErrGroupNotFound reports an unknown group number.
	ErrGroupNotFound = errors.New("resample group not found")
	// ErrGroupClosed reports a write against a group that has been closed.
	ErrGroupClosed = errors.New("resample group is closed")
	// ErrGroupLimit reports that the configured group limit is already in use.
	ErrGroupLimit = errors.New("resample group limit reached")
	// ErrInvalidRate reports a non-positive sample rate.
	ErrInvalidRate = errors.New("invalid sample rate")
	// ErrInvalidFrames reports a negative frame count.
	ErrInvalidFrames = errors.New("invalid frame count")
	// ErrFramesRegressed reports an advance that would move the group frame
	// count backwards.
	ErrFramesRegressed = errors.New("frame count would move backwards")
	// ErrStreamNotFound reports an unknown stream or a stream that is not a
	// member of the named group.
	ErrStreamNotFound = errors.New("sampling stream not found")
	// ErrRateUnchanged reports a split that would keep the same input rate.
	ErrRateUnchanged = errors.New("stream input rate is unchanged")
	// ErrAlreadySplit reports a second split of the same stream.
	ErrAlreadySplit = errors.New("stream has already been split")
	// ErrCrossGroupWrite reports a write that would make one stream belong to
	// two groups at the same time.
	ErrCrossGroupWrite = errors.New("write crosses group generations")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid group snapshot")
	// ErrInvalidLimit reports a non-positive group limit.
	ErrInvalidLimit = errors.New("invalid group limit")
)

// Group life states reported by Stats. A group is locked while it serves
// members and closed once it can no longer be written.
const (
	GroupLocked = "locked"
	GroupClosed = "closed"
)

// Config carries the settings of one splitter. MaxGroups caps how many live
// groups may exist at the same time; a non-positive value means no cap.
type Config struct {
	MaxGroups int
}

// GroupGeneration is the exported view of one group generation: its number,
// generation depth, locked ratio, output origin, advanced frames and member
// count.
type GroupGeneration struct {
	ID         int
	Generation int
	InRate     int
	OutRate    int
	Origin     int
	Frames     int
	Members    int
	State      string
}

// LaneOwner is the exported view of the membership of one sampling stream.
type LaneOwner struct {
	StreamID   string
	GroupID    int
	Generation int
	Split      bool
}

// GroupStats summarizes live and closed groups, stream ownership and the
// counters kept by the splitter. Generations is ordered by group number and
// Owners is ordered by stream number.
type GroupStats struct {
	Groups      int
	Closed      int
	Members     int
	Splits      int
	Advances    int
	Frames      int
	Generations []GroupGeneration
	Owners      []LaneOwner
}

// ResampleGroupSplit registers sampling streams, locks resample ratios into
// groups and rebuilds a group whenever one member changes its input rate.
type ResampleGroupSplit struct {
	mu        sync.RWMutex
	maxGroups int
}

// NewResampleGroupSplit creates a splitter with the given configuration.
func NewResampleGroupSplit(cfg Config) *ResampleGroupSplit {
	return &ResampleGroupSplit{maxGroups: cfg.MaxGroups}
}

// Lock returns the group number for the given ratio. An existing live group
// with the same reduced ratio is reused; otherwise a new group is created and
// locked.
func (r *ResampleGroupSplit) Lock(inRate, outRate int) (int, error) {
	return 0, errNotImplemented
}

// Split moves one stream out of its current group and into a fresh group
// locked at the new input rate, returning the new group number.
func (r *ResampleGroupSplit) Split(streamID string, newInRate int) (int, error) {
	return 0, errNotImplemented
}

// Join attaches a stream to a live group.
func (r *ResampleGroupSplit) Join(groupID int, streamID string) error {
	return errNotImplemented
}

// Leave detaches a stream from the named group.
func (r *ResampleGroupSplit) Leave(groupID int, streamID string) error {
	return errNotImplemented
}

// GroupOf reports which group currently owns the stream.
func (r *ResampleGroupSplit) GroupOf(streamID string) (int, bool) {
	return 0, false
}

// Origin returns the output origin of a group.
func (r *ResampleGroupSplit) Origin(groupID int) int {
	return 0
}

// Advance moves a group to the given output frame count.
func (r *ResampleGroupSplit) Advance(groupID, frames int) error {
	return errNotImplemented
}

// SetMaxGroups changes the cap on live groups without touching groups that
// already exist.
func (r *ResampleGroupSplit) SetMaxGroups(n int) error {
	return errNotImplemented
}

// Snapshot serializes the groups, their generations, origins and stream
// ownership.
func (r *ResampleGroupSplit) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the whole state with the snapshot content.
func (r *ResampleGroupSplit) Restore(data []byte) error {
	return errNotImplemented
}

// Stats reports group, membership and counter totals in a deterministic
// order.
func (r *ResampleGroupSplit) Stats() GroupStats {
	return GroupStats{}
}
