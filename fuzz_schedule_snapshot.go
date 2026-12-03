package task

import (
	"errors"
	"fmt"
)

var errNotImplemented = errors.New("not implemented")

// SnapshotVersion is the snapshot layout version this module writes and
// accepts when a configuration does not name one.
const SnapshotVersion = 1

var (
	// ErrSeedNotFound reports a seed number that is unknown, was not selected,
	// or has already been recorded.
	ErrSeedNotFound = errors.New("seed not found or not awaiting a record")
	// ErrInvalidSeed reports a blank seed number or a non-positive energy.
	ErrInvalidSeed = errors.New("invalid seed number or energy")
	// ErrFrozen reports a scheduling change attempted while the scheduler is
	// frozen.
	ErrFrozen = errors.New("scheduler is frozen")
	// ErrRestoreBusy reports a snapshot requested outside the frozen stage or a
	// restore that started while another restore was running.
	ErrRestoreBusy = errors.New("scheduler busy with a snapshot or restore")
	// ErrSnapshotCorrupt reports snapshot contents that disagree with each
	// other.
	ErrSnapshotCorrupt = errors.New("snapshot contents are inconsistent")
	// ErrCursorOutOfRange reports a snapshot cursor outside the valid range; it
	// also counts as a corrupt snapshot.
	ErrCursorOutOfRange = fmt.Errorf("snapshot cursor out of range: %w", ErrSnapshotCorrupt)
	// ErrGenerationMismatch reports a snapshot taken in a different generation.
	ErrGenerationMismatch = errors.New("snapshot generation does not match")
	// ErrInvalidSnapshot reports an unsupported snapshot version or a payload
	// without the expected top-level shape.
	ErrInvalidSnapshot = errors.New("invalid snapshot")
)

// Config holds the settings one scheduler starts with.
type Config struct {
	// Version is the snapshot layout version; zero means SnapshotVersion.
	Version int
}

// SeedView is the read-only projection of one seed.
type SeedView struct {
	ID      string
	Energy  int
	Covered bool
}

// SeedEnergy pairs a seed number with its energy inside a snapshot.
type SeedEnergy struct {
	ID     string
	Energy int
}

// Snapshot carries the scheduling state frozen at one moment: the seed energy
// table, the covered set, the generation, the cursor and the selection that had
// not been recorded yet.
type Snapshot struct {
	Version     int
	Generation  int
	EnergyEpoch int
	CoverEpoch  int
	CursorEpoch int
	Cursor      int
	Seeds       []SeedEnergy
	Covered     []string
	Pending     string
}

// Stats summarizes one scheduler.
type Stats struct {
	Seeds      int
	Covered    int
	Generation int
	Cursor     int
	Restores   int
}

// auditEntry records one accepted restore.
type auditEntry struct {
	generation int
	cursor     int
	covered    int
}

// FuzzScheduleSnapshot schedules seeds by energy and coverage, freezes that
// state, writes a snapshot and resumes scheduling from the recorded cursor.
type FuzzScheduleSnapshot struct {
	cfg        Config
	seeds      map[string]int
	covered    map[string]bool
	cursor     int
	generation int
	pending    string
	frozen     bool
	restores   int
	audit      []auditEntry
}

// NewFuzzScheduleSnapshot creates an empty scheduler for one configuration.
func NewFuzzScheduleSnapshot(cfg Config) *FuzzScheduleSnapshot {
	return &FuzzScheduleSnapshot{cfg: cfg}
}

// AddSeed registers a seed number with a positive energy. Registering a seed
// number that already exists updates its energy instead of adding an entry.
func (s *FuzzScheduleSnapshot) AddSeed(id string, energy int) error {
	return errNotImplemented
}

// Seeds returns the current seed views; the returned slice is a copy.
func (s *FuzzScheduleSnapshot) Seeds() []SeedView {
	return nil
}

// Pick returns the seed selected for the next run and moves the cursor past it.
func (s *FuzzScheduleSnapshot) Pick() (string, error) {
	return "", errNotImplemented
}

// RecordRun records the outcome of the run for the latest unrecorded pick.
func (s *FuzzScheduleSnapshot) RecordRun(seedID string) error {
	return errNotImplemented
}

// Cursor reports the scheduling cursor.
func (s *FuzzScheduleSnapshot) Cursor() int {
	return 0
}

// Generation reports the current scheduling generation.
func (s *FuzzScheduleSnapshot) Generation() int {
	return 0
}

// Freeze stops scheduling changes for the frozen stage.
func (s *FuzzScheduleSnapshot) Freeze() error {
	return errNotImplemented
}

// Snapshot writes the frozen scheduling state.
func (s *FuzzScheduleSnapshot) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the scheduling state with the snapshot contents.
func (s *FuzzScheduleSnapshot) Restore(snap Snapshot) error {
	return errNotImplemented
}

// Validate checks every part of a snapshot against the others.
func (s *FuzzScheduleSnapshot) Validate(snap Snapshot) error {
	return errNotImplemented
}

// Stats summarizes the current scheduling state.
func (s *FuzzScheduleSnapshot) Stats() Stats {
	return Stats{}
}
