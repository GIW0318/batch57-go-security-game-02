package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrInvalidLimit reports a non-positive per-chunk byte or command limit.
	ErrInvalidLimit = errors.New("chunk byte and command limits must be positive")
	// ErrCommandTooLarge reports one command whose bytes exceed the per-chunk
	// byte limit. The command is rejected whole, never truncated.
	ErrCommandTooLarge = errors.New("command exceeds the per-chunk byte limit")
	// ErrPassUnbalanced reports a render pass that is nested, ended without a
	// matching begin, or still open when a plan is requested.
	ErrPassUnbalanced = errors.New("render pass is not balanced")
	// ErrQueryUnbalanced reports query begin and end markers that do not pair
	// by identifier and order.
	ErrQueryUnbalanced = errors.New("query begin and end are not balanced")
	// ErrBarrierSplit reports an odd barrier run, so one barrier has no pair.
	ErrBarrierSplit = errors.New("barrier pair is not complete")
	// ErrEmptyCommand reports an append with zero or negative bytes.
	ErrEmptyCommand = errors.New("command has no bytes")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid command chunk snapshot")
	// ErrInvalidChunk reports a chunk number outside the current plan.
	ErrInvalidChunk = errors.New("chunk index is out of range")
	// ErrDebugMarkerUnpaired reports an odd number of debug marker commands, so
	// one marker has no partner.
	ErrDebugMarkerUnpaired = errors.New("debug marker is not paired")
)

// Kinds of marker commands recorded inside the command sequence.
const (
	KindPassBegin  = "pass-begin"
	KindPassEnd    = "pass-end"
	KindBarrier    = "barrier"
	KindQueryBegin = "query-begin"
	KindQueryEnd   = "query-end"
)

// FlagDebugMarker marks a command as a debug marker. Debug markers pair in
// order of appearance: the first with the second, the third with the fourth.
const FlagDebugMarker uint32 = 1 << 0

// Chunk is one closed block of the pending command sequence.
type Chunk struct {
	Index        int `json:"index"`
	Bytes        int `json:"bytes"`
	Commands     int `json:"commands"`
	FirstCommand int `json:"firstCommand"`
}

// Command is one entry of the pending command sequence. Marker commands added
// by the pass, barrier and query entry points carry zero bytes.
type Command struct {
	Kind  string `json:"kind"`
	Bytes int    `json:"bytes"`
	Flags uint32 `json:"flags"`
	Pass  string `json:"pass"`
}

// ChunkStats summarizes the planner limits, the last plan and rejected appends.
type ChunkStats struct {
	Planned          int
	Rejected         int
	MaxChunkBytes    int
	MaxChunkCommands int
}

// CommandChunkPlanner collects a pending command sequence and cuts it into
// chunks only on safe boundaries.
type CommandChunkPlanner struct {
	maxBytes    int
	maxCommands int
}

// NewCommandChunkPlanner creates a planner with a per-chunk byte limit and a
// per-chunk command count limit. Both limits must be positive.
func NewCommandChunkPlanner(maxBytes, maxCommands int) *CommandChunkPlanner {
	return &CommandChunkPlanner{maxBytes: maxBytes, maxCommands: maxCommands}
}

// Append records one data command. The byte count must be positive and must
// not exceed the per-chunk byte limit.
func (p *CommandChunkPlanner) Append(kind string, bytes int, flags uint32) error {
	return errNotImplemented
}

// BeginPass opens a render pass. Passes must pair and must not nest.
func (p *CommandChunkPlanner) BeginPass(name string) error {
	return errNotImplemented
}

// EndPass closes the open render pass.
func (p *CommandChunkPlanner) EndPass() error {
	return errNotImplemented
}

// Barrier records one barrier command. Barriers are submitted in pairs.
func (p *CommandChunkPlanner) Barrier() error {
	return errNotImplemented
}

// BeginQuery opens a query interval identified by id.
func (p *CommandChunkPlanner) BeginQuery(id string) error {
	return errNotImplemented
}

// EndQuery closes the query interval opened with the same identifier.
func (p *CommandChunkPlanner) EndQuery(id string) error {
	return errNotImplemented
}

// Plan validates the sequence and cuts it into chunks on safe boundaries.
// Planning is read only and repeated calls return the same partition.
func (p *CommandChunkPlanner) Plan() ([]Chunk, error) {
	return nil, errNotImplemented
}

// Chunks returns the chunks of the last successful plan.
func (p *CommandChunkPlanner) Chunks() []Chunk {
	return nil
}

// Bytes returns the byte total of one chunk of the last plan.
func (p *CommandChunkPlanner) Bytes(chunk int) (int, error) {
	return 0, errNotImplemented
}

// Snapshot serializes the pending command sequence and the committed chunk
// partition.
func (p *CommandChunkPlanner) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the pending sequence and chunk partition from a snapshot.
func (p *CommandChunkPlanner) Restore(data []byte) error {
	return errNotImplemented
}

// Stats reports the limits, the chunk count of the last plan and the number of
// rejected appends.
func (p *CommandChunkPlanner) Stats() ChunkStats {
	return ChunkStats{}
}
