package task

import (
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented")

var (
	// ErrStreamNotFound reports an operation on a lane that is not registered
	// with the group.
	ErrStreamNotFound = errors.New("stream not found")
	// ErrDebtMismatch reports a negative missing count or a catch-up request
	// larger than the debt currently recorded for the lane.
	ErrDebtMismatch = errors.New("underrun debt mismatch")
	// ErrCatchupOverLimit reports a catch-up request above the single-call
	// ceiling.
	ErrCatchupOverLimit = errors.New("catchup exceeds the single-call limit")
	// ErrNotUnderrun reports a catch-up for a lane that carries no debt.
	ErrNotUnderrun = errors.New("stream is not underrun")
	// ErrInvalidLimit reports a limit outside the configured interval.
	ErrInvalidLimit = errors.New("catchup limit outside the allowed interval")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid catchup snapshot")
	// ErrInvalidAdvance reports a negative frame advance.
	ErrInvalidAdvance = errors.New("invalid frame advance")
)

// Lane phases. A lane is normal while it carries no debt, becomes underrun
// when missing samples are recorded and enters catching after a catch-up that
// leaves debt behind; reaching zero debt ends in normal again.
const (
	PhaseNormal   = "normal"
	PhaseUnderrun = "underrun"
	PhaseCatching = "catching"
)

// CatchupConfig carries the settings of one group. Limit is the initial
// single-call catch-up ceiling; MinLimit and MaxLimit bound the values
// SetLimit accepts.
type CatchupConfig struct {
	Limit    int
	MinLimit int
	MaxLimit int
}

// LaneTick is the per-lane result of one Advance. Emitted is the number of
// samples the lane contributed during that advance, Debt is the remaining
// underrun debt and Origin is the group origin after the advance.
type LaneTick struct {
	StreamID string
	Phase    string
	Emitted  int
	Debt     int
	Origin   int
}

// LaneState is the recorded state of one lane.
type LaneState struct {
	StreamID string
	Phase    string
	Marked   bool
	Debt     int
	Emitted  int
	Caught   int
}

// CatchupStats summarizes the group. Origin is the current group origin,
// Missing is the total number of missing samples recorded, Caught is the total
// number of samples dispensed by catch-up calls and Catchups counts the calls
// that dispensed samples.
type CatchupStats struct {
	Origin    int
	Streams   int
	Normal    int
	Underrun  int
	Catching  int
	TotalDebt int
	Missing   int
	Caught    int
	Catchups  int
}

type laneRecord struct {
	streamID string
	phase    string
	marked   bool
	debt     int
	emitted  int
	caught   int
}

// ResampleUnderrunCatchup keeps a group of lanes advancing on a shared origin
// while individual lanes may fall behind, accumulate underrun debt and catch
// up in bounded steps.
type ResampleUnderrunCatchup struct {
	mu       sync.Mutex
	origin   int
	limit    int
	minLimit int
	maxLimit int
	missing  int
	caught   int
	catchups int
	lanes    map[string]*laneRecord
}

// NewResampleUnderrunCatchup creates a group whose origin is zero and whose
// limit interval comes from the configuration.
func NewResampleUnderrunCatchup(cfg CatchupConfig) *ResampleUnderrunCatchup {
	return &ResampleUnderrunCatchup{
		limit:    cfg.Limit,
		minLimit: cfg.MinLimit,
		maxLimit: cfg.MaxLimit,
		lanes:    make(map[string]*laneRecord),
	}
}

// Join registers a stream with the group. Rejoining a registered stream
// succeeds without touching its recorded phase, debt or counters.
func (r *ResampleUnderrunCatchup) Join(streamID string) error {
	return errNotImplemented
}

// Advance moves the group origin forward by frames and reports one tick per
// registered lane. A lane that carries debt contributes no samples during the
// advance; every other lane contributes the full frame count. Advance(0) is a
// no-op that reports the current ticks.
func (r *ResampleUnderrunCatchup) Advance(frames int) ([]LaneTick, error) {
	return nil, errNotImplemented
}

// MarkUnderrun records missing samples for one lane. The count is added to the
// lane's current debt; a negative count changes nothing.
func (r *ResampleUnderrunCatchup) MarkUnderrun(streamID string, missing int) error {
	return errNotImplemented
}

// Catchup dispenses n samples of one lane's debt. The single-call ceiling is
// checked before the debt itself: a request above the ceiling returns
// ErrCatchupOverLimit and changes nothing.
func (r *ResampleUnderrunCatchup) Catchup(streamID string, n int) (int, error) {
	return 0, errNotImplemented
}

// Debt reports the remaining underrun debt of one lane, zero when the lane is
// not registered.
func (r *ResampleUnderrunCatchup) Debt(streamID string) int {
	return 0
}

// Limit reports the current single-call catch-up ceiling.
func (r *ResampleUnderrunCatchup) Limit() int {
	return 0
}

// SetLimit replaces the single-call ceiling. Values outside the configured
// interval return ErrInvalidLimit; an accepted value never changes recorded
// debt.
func (r *ResampleUnderrunCatchup) SetLimit(n int) error {
	return errNotImplemented
}

// State reports the recorded state of one lane.
func (r *ResampleUnderrunCatchup) State(streamID string) (LaneState, error) {
	return LaneState{}, errNotImplemented
}

// Leave removes a lane from the group. Its accumulated figures stay in the
// group totals; a later Join starts the lane fresh.
func (r *ResampleUnderrunCatchup) Leave(streamID string) error {
	return errNotImplemented
}

// Snapshot serializes the group origin, limit interval, totals and every lane
// record.
func (r *ResampleUnderrunCatchup) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the group state with snapshot content. Malformed or
// inconsistent content returns ErrInvalidSnapshot and leaves the group
// untouched.
func (r *ResampleUnderrunCatchup) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes the group origin, lane phases and cumulative sample counts.
func (r *ResampleUnderrunCatchup) Stats() CatchupStats {
	return CatchupStats{}
}
