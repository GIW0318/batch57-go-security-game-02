package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrSeedNotFound reports an unknown seed identifier or one whose record
	// was already removed by cleanup.
	ErrSeedNotFound = errors.New("crash seed not found")
	// ErrClusterConflict reports a seed identifier that is already registered
	// under a different crash fingerprint.
	ErrClusterConflict = errors.New("crash seed identifier is bound to another fingerprint")
	// ErrClusterNotFound reports a crash fingerprint without a live cluster.
	ErrClusterNotFound = errors.New("crash fingerprint cluster not found")
	// ErrNotRetained reports a state change that requires the seed to sit in
	// the retention area while it does not.
	ErrNotRetained = errors.New("crash seed is not retained")
	// ErrAlreadyPromoted reports a second promotion or a retention request on
	// an already promoted seed.
	ErrAlreadyPromoted = errors.New("crash seed has already been promoted")
	// ErrReproMissing reports that no reproduction summary was ever kept for
	// the identifier.
	ErrReproMissing = errors.New("crash seed has no reproduction summary")
	// ErrInvalidSnapshot reports snapshot content that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid retention snapshot")
	// ErrParentMissing reports a seed whose recorded parent is unknown.
	ErrParentMissing = errors.New("parent crash seed is missing")
	// ErrClusterMismatch reports a cluster whose members do not agree with the
	// crash fingerprint of the seeds.
	ErrClusterMismatch = errors.New("cluster membership does not match the fingerprint")
	// ErrRetentionRecordMissing reports a retained, promoted or discarded seed
	// without the matching decision or reproduction record.
	ErrRetentionRecordMissing = errors.New("retention state has no matching record")
)

// Seed states. A seed starts normal, may enter the retention area, and leaves
// it through promotion or discard; a removed seed stays as a tombstone so that
// parent links can still be traced.
const (
	SeedNormal    = "normal"
	SeedRetained  = "retained"
	SeedPromoted  = "promoted"
	SeedDiscarded = "discarded"
)

// Reasons reported by Cleanup for identifiers that stay in place.
const (
	SkipRetained = "retained"
	SkipPromoted = "promoted"
	SkipDeleted  = "deleted"
	SkipUnknown  = "unknown"
)

// SeedView is a detached view of one registered crash seed. StackDigest is the
// digest of the call stack recorded for that seed; two seeds that share a crash
// fingerprint keep their own digests and are never folded into one entry.
type SeedView struct {
	ID          string
	Parent      string
	CrashHash   string
	State       string
	StackDigest string
}

// ClusterView is a detached view of one crash-fingerprint cluster. Members
// counts the seeds still present in the cluster, Variations counts how many
// distinct call-stack digests exist beyond the first member, and Closed marks a
// cluster whose members were all removed.
type ClusterView struct {
	CrashHash  string
	Members    int
	Variations int
	Closed     bool
}

// SkipEntry records one identifier that a cleanup pass left in place and why.
type SkipEntry struct {
	ID     string
	Reason string
}

// CleanupReport is the per-identifier outcome of one cleanup pass. Identifiers
// are listed once each, in ascending order.
type CleanupReport struct {
	Deleted []string
	Skipped []SkipEntry
}

// ReproInfo is the minimal reproduction summary kept for a crash seed after it
// entered the retention area.
type ReproInfo struct {
	ID        string
	CrashHash string
	Command   string
	Digest    string
	State     string
}

// RetentionStats summarizes the seed table, the retention area and the
// fingerprint clusters. Clusters counts clusters that still hold a live seed;
// Closed counts clusters whose members were all removed.
type RetentionStats struct {
	Seeds      int
	Normal     int
	Retained   int
	Promoted   int
	Discarded  int
	Deleted    int
	Clusters   int
	Closed     int
	Variations int
	Archived   int
}

// CrashSeedRetention keeps crash seeds, their parent links and crash
// fingerprints, protects the retention area from plain cleanup, groups seeds by
// fingerprint and keeps the minimal reproduction summary of every seed that
// ever entered the retention area.
type CrashSeedRetention struct {
	// no state is held yet
}

// NewCrashSeedRetention creates an empty retention table.
func NewCrashSeedRetention() *CrashSeedRetention {
	return &CrashSeedRetention{}
}

// AddSeed registers a seed with its parent and crash fingerprint. Registering
// the same identifier with the same fingerprint is idempotent and changes
// nothing; a different fingerprint for an existing identifier is rejected with
// ErrClusterConflict and neither registration enters a cluster.
func (c *CrashSeedRetention) AddSeed(id, parent, crashHash string) error {
	return errNotImplemented
}

// Retain moves a normal seed into the retention area and records its minimal
// reproduction summary. Retaining a retained seed is idempotent; a promoted
// seed returns ErrAlreadyPromoted, a discarded seed and an unknown or removed
// seed return ErrNotRetained or ErrSeedNotFound respectively.
func (c *CrashSeedRetention) Retain(id string) error {
	return errNotImplemented
}

// Promote turns a retained seed into a permanent record and appends a promotion
// record. Promotion is final: a second promotion or a retention request on a
// promoted seed returns ErrAlreadyPromoted, and seeds outside the retention
// area return ErrNotRetained.
func (c *CrashSeedRetention) Promote(id string) error {
	return errNotImplemented
}

// Discard drops a retained seed out of the retention area while keeping its
// fingerprint and reproduction summary; a second Discard is idempotent. A
// promoted seed returns ErrAlreadyPromoted and a normal seed returns
// ErrNotRetained.
func (c *CrashSeedRetention) Discard(id string) error {
	return errNotImplemented
}

// Cluster returns the live members of one fingerprint cluster in registration
// order. An unknown fingerprint, or a cluster whose members were all removed,
// returns ErrClusterNotFound.
func (c *CrashSeedRetention) Cluster(crashHash string) ([]SeedView, error) {
	return nil, errNotImplemented
}

// Cleanup removes the listed seeds that are not protected and reports, per
// identifier, whether it was removed or left in place with the reason
// (SkipRetained, SkipPromoted, SkipDeleted or SkipUnknown). Repeated
// identifiers inside one call are handled once, and both lists are returned in
// ascending identifier order.
func (c *CrashSeedRetention) Cleanup(ids []string) (CleanupReport, error) {
	return CleanupReport{}, errNotImplemented
}

// Repro returns the minimal reproduction summary kept for a seed that entered
// the retention area at least once. The summary survives discard and later
// removal of the seed record; a seed that never entered the retention area
// returns ErrReproMissing and an unknown identifier returns ErrSeedNotFound.
func (c *CrashSeedRetention) Repro(id string) (ReproInfo, error) {
	return ReproInfo{}, errNotImplemented
}

// Validate checks parent links, cluster membership and the consistency between
// seed states and their retention, promotion and discard records without
// changing anything. It reports ErrParentMissing, ErrClusterMismatch or
// ErrRetentionRecordMissing for the first inconsistency it finds.
func (c *CrashSeedRetention) Validate() error {
	return errNotImplemented
}

// Seeds returns every registered seed that is still present, in registration
// order. Removed seeds stay only as tombstones for parent tracing.
func (c *CrashSeedRetention) Seeds() []SeedView {
	return nil
}

// Buckets returns every fingerprint cluster, ordered by fingerprint, including
// clusters that are already closed.
func (c *CrashSeedRetention) Buckets() []ClusterView {
	return nil
}

// Snapshot serializes seeds, parent links, fingerprints, cluster membership,
// reproduction summaries and the promotion and discard records.
func (c *CrashSeedRetention) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces the state with the snapshot content. A snapshot that cannot
// be restored returns ErrInvalidSnapshot and leaves the current state
// untouched.
func (c *CrashSeedRetention) Restore(data []byte) error {
	return errNotImplemented
}

// Stats summarizes live seeds by state, removed seeds in Deleted, open and
// closed clusters in Clusters and Closed, the call-stack variations across open
// clusters in Variations, and kept reproduction summaries in Archived.
func (c *CrashSeedRetention) Stats() RetentionStats {
	return RetentionStats{}
}
