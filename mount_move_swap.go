package task

import (
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented")

// Error codes reported by MountMoveSwap.
var (
	// ErrMountNotFound reports an unknown mount identity.
	ErrMountNotFound = errors.New("mount not found")
	// ErrNamespaceMismatch reports a move whose source and target belong to
	// different mount namespaces.
	ErrNamespaceMismatch = errors.New("mount namespace mismatch")
	// ErrTargetDescendant reports a target path that lies below the source
	// path of the mount.
	ErrTargetDescendant = errors.New("target is a descendant of the source")
	// ErrSlotBusy reports a mount identity or a target slot that is already
	// taken.
	ErrSlotBusy = errors.New("mount slot is busy")
	// ErrMoveFailed reports a move that could not be completed; the source
	// and the target stay unchanged.
	ErrMoveFailed = errors.New("mount move failed")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid mount snapshot")
)

// Mount flags. FlagReadOnly marks a read-only mount, FlagNoDev forbids
// device nodes below the mount and FlagNoExec forbids executing binaries
// from the mount.
const (
	FlagReadOnly uint64 = 1 << 0
	FlagNoDev    uint64 = 1 << 3
	FlagNoExec   uint64 = 1 << 4
)

// MountHandle identifies one registered mount by its identifier, namespace,
// current path and flag word.
type MountHandle struct {
	ID        string
	Namespace string
	Path      string
	Flags     uint64
}

// TargetSlot is one path that can hold at most one mount.
type TargetSlot struct {
	Path string
	ID   string
}

// SwapReport describes one completed move.
type SwapReport struct {
	ID       string
	From     string
	To       string
	Replaced string
	Flags    uint64
}

// MountView is a read-only view of one occupied target slot.
type MountView struct {
	ID        string
	Namespace string
	Path      string
	Flags     uint64
}

// MountStats summarizes live mounts and the moves performed by one
// component.
type MountStats struct {
	Mounts       int
	Slots        int
	Moves        int
	Replacements int
}

// MountMoveSwap registers mount handles and target slots, checks move
// relationships and keeps the slot table consistent while replacing,
// detaching and restoring mounts.
type MountMoveSwap struct {
	mu sync.Mutex
}

// NewMountMoveSwap creates an empty component.
func NewMountMoveSwap() *MountMoveSwap {
	return &MountMoveSwap{}
}

// AddMount registers one mount handle at a target slot.
func (m *MountMoveSwap) AddMount(id, ns, path string, flags uint64) error {
	return errNotImplemented
}

// Move moves a registered mount to a target path, replacing an existing
// same-namespace mount at that path.
func (m *MountMoveSwap) Move(id, target string) (SwapReport, error) {
	return SwapReport{}, errNotImplemented
}

// Slot reports the mount occupying one target path.
func (m *MountMoveSwap) Slot(target string) (MountView, bool) {
	return MountView{}, false
}

// Detach unregisters a mount and frees its slot.
func (m *MountMoveSwap) Detach(id string) error {
	return errNotImplemented
}

// Flags reports the flag word of a registered mount.
func (m *MountMoveSwap) Flags(id string) (uint64, bool) {
	return 0, false
}

// CheckTarget validates a prospective move without changing any state.
func (m *MountMoveSwap) CheckTarget(id, target string) error {
	return errNotImplemented
}

// Digest reports a stable digest of one registered mount.
func (m *MountMoveSwap) Digest(id string) string {
	return ""
}

// Snapshot serializes the slot table, the handles, the move counters and the
// move history.
func (m *MountMoveSwap) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the component state with the snapshot content.
func (m *MountMoveSwap) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes live mounts and completed moves.
func (m *MountMoveSwap) Stats() MountStats {
	return MountStats{}
}
