package task

import (
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented")

var (
	// ErrContextNotFound reports an unknown mount context.
	ErrContextNotFound = errors.New("mount context not found")
	// ErrBadPhase reports an operation attempted outside its allowed phase.
	ErrBadPhase = errors.New("operation is not allowed in the current phase")
	// ErrFdClosed reports a descriptor the caller has already closed.
	ErrFdClosed = errors.New("descriptor is closed")
	// ErrFdTypeMismatch reports a parameter key that expects a different
	// descriptor kind than the one that was registered.
	ErrFdTypeMismatch = errors.New("descriptor kind does not match the parameter key")
	// ErrDoubleRelease reports closing a descriptor whose references are all
	// gone already.
	ErrDoubleRelease = errors.New("descriptor reference was already released")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid mount reference snapshot")
)

// Context phases. A fresh context starts in phaseNew, becomes writable in
// PhaseParams after Open, moves to PhaseCreated after Create and ends in
// PhaseMounted after Attach.
const (
	phaseNew     = "new"
	PhaseParams  = "params"
	PhaseCreated = "created"
	PhaseMounted = "mounted"
)

// Descriptor kinds accepted by RegisterFd. The kind also names the expected
// prefix of a descriptor parameter key: "file:", "dir:" or "socket:".
const (
	KindFile   = "file"
	KindDir    = "dir"
	KindSocket = "socket"
	KindString = "string"
)

// Param is one mount parameter held by a context. String parameters carry
// their value in Value and keep FD at -1. Descriptor parameters carry the
// descriptor number in FD, the resolved path in Value and report Released once
// the context has given its taken-over reference back.
type Param struct {
	Key      string
	Kind     string
	Value    string
	FD       int
	Released bool
}

// FdSnapshot records one registered descriptor together with the number of
// contexts that currently hold a taken-over reference to it.
type FdSnapshot struct {
	FD         int
	Path       string
	Kind       string
	CallerOpen bool
	RefCount   int
}

// ContextSnapshot records one context phase, its source and its parameters.
type ContextSnapshot struct {
	ID     string
	Phase  string
	Source string
	FSType string
	Target string
	Params []Param
}

// Snapshot is a full copy of the descriptor and context bookkeeping.
type Snapshot struct {
	NextFD   int
	Fds      []FdSnapshot
	Contexts []ContextSnapshot
}

// Stats summarizes contexts, descriptors and outstanding references.
type Stats struct {
	Contexts int
	Open     int
	Created  int
	Mounted  int
	Fds      int
	Refs     int
}

// MountFdReference keeps mount contexts and the descriptor references they
// take over when descriptor parameters are written.
type MountFdReference struct {
	mu       sync.Mutex
	nextFD   int
	fds      map[int]*fdEntry
	contexts map[string]*mountContext
}

type fdEntry struct {
	id         int
	path       string
	kind       string
	callerOpen bool
	refs       int
}

type mountContext struct {
	id     string
	phase  string
	source string
	fstype string
	target string
	params []*paramEntry
}

type paramEntry struct {
	key      string
	kind     string
	value    string
	fd       int
	hasFd    bool
	released bool
}

// NewMountFdReference creates an empty reference table.
func NewMountFdReference() *MountFdReference {
	return &MountFdReference{
		nextFD:   3,
		fds:      make(map[int]*fdEntry),
		contexts: make(map[string]*mountContext),
	}
}

// NewContext creates a context in its initial phase.
func (m *MountFdReference) NewContext(id string) error {
	return errNotImplemented
}

// RegisterFd records an open descriptor owned by the caller and returns its
// number.
func (m *MountFdReference) RegisterFd(path, kind string) (int, error) {
	return 0, errNotImplemented
}

// Open records the mount source and filesystem type, making the context ready
// to accept parameters.
func (m *MountFdReference) Open(contextID, source, fstype string) error {
	return errNotImplemented
}

// SetFd writes a descriptor parameter and takes over one independent reference
// to that descriptor.
func (m *MountFdReference) SetFd(contextID, key string, fd int) error {
	return errNotImplemented
}

// SetString writes a string parameter.
func (m *MountFdReference) SetString(contextID, key, value string) error {
	return errNotImplemented
}

// Create builds the mount from the recorded parameters and releases the
// references held by the context.
func (m *MountFdReference) Create(contextID string) error {
	return errNotImplemented
}

// Attach mounts a created context at the target path.
func (m *MountFdReference) Attach(contextID, target string) error {
	return errNotImplemented
}

// ReleaseFd gives back the reference held for one descriptor parameter.
func (m *MountFdReference) ReleaseFd(contextID, key string) error {
	return errNotImplemented
}

// CallerClose closes the caller's own copy of a registered descriptor.
func (m *MountFdReference) CallerClose(fd int) error {
	return errNotImplemented
}

// RefCount reports how many contexts currently hold a reference to the
// descriptor.
func (m *MountFdReference) RefCount(fd int) int {
	return 0
}

// Params returns a copy of the parameters of one context in write order.
func (m *MountFdReference) Params(contextID string) []Param {
	return nil
}

// Snapshot copies the phases, parameters and reference counts.
func (m *MountFdReference) Snapshot() Snapshot {
	return Snapshot{}
}

// Restore replaces the state with the snapshot content after validation.
func (m *MountFdReference) Restore(snapshot Snapshot) error {
	return errNotImplemented
}

// Stats summarizes contexts, descriptors and outstanding references.
func (m *MountFdReference) Stats() Stats {
	return Stats{}
}
