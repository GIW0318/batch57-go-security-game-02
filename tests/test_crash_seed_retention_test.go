package task

import (
	"errors"
	"testing"

	impl "gsb/batch57-go-safety-vuln-18"
)

func mustAdd(t *testing.T, c *impl.CrashSeedRetention, id, parent, crashHash string) {
	t.Helper()
	if err := c.AddSeed(id, parent, crashHash); err != nil {
		t.Fatalf("AddSeed(%q, %q, %q) failed: %v", id, parent, crashHash, err)
	}
}

func mustRetain(t *testing.T, c *impl.CrashSeedRetention, id string) {
	t.Helper()
	if err := c.Retain(id); err != nil {
		t.Fatalf("Retain(%q) failed: %v", id, err)
	}
}

func findSeed(seeds []impl.SeedView, id string) (impl.SeedView, bool) {
	for _, seed := range seeds {
		if seed.ID == id {
			return seed, true
		}
	}
	return impl.SeedView{}, false
}

func seedIDs(seeds []impl.SeedView) []string {
	ids := make([]string, 0, len(seeds))
	for _, seed := range seeds {
		ids = append(ids, seed.ID)
	}
	return ids
}

func TestNewRetentionStartsEmpty(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	if c == nil {
		t.Fatal("NewCrashSeedRetention returned nil")
	}
	if seeds := c.Seeds(); len(seeds) != 0 {
		t.Fatalf("initial Seeds = %v, want none", seeds)
	}
	if buckets := c.Buckets(); len(buckets) != 0 {
		t.Fatalf("initial Buckets = %v, want none", buckets)
	}
	stats := c.Stats()
	if stats.Seeds != 0 || stats.Normal != 0 || stats.Retained != 0 || stats.Promoted != 0 ||
		stats.Discarded != 0 || stats.Deleted != 0 || stats.Clusters != 0 || stats.Closed != 0 ||
		stats.Variations != 0 || stats.Archived != 0 {
		t.Fatalf("initial Stats = %+v, want every counter at zero", stats)
	}
	if _, err := c.Cluster("fp-none"); !errors.Is(err, impl.ErrClusterNotFound) {
		t.Fatalf("Cluster on an empty table returned %v, want ErrClusterNotFound", err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate on a fresh table failed: %v", err)
	}
}

func TestAddSeedRecordsSeed(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")

	seeds := c.Seeds()
	if len(seeds) != 1 {
		t.Fatalf("Seeds after one registration = %v, want exactly one seed", seeds)
	}
	seed := seeds[0]
	if seed.ID != "seed-1" || seed.Parent != "" || seed.CrashHash != "fp-a" || seed.State != impl.SeedNormal {
		t.Fatalf("stored seed = %+v, want seed-1 / root parent / fp-a / normal", seed)
	}

	buckets := c.Buckets()
	if len(buckets) != 1 {
		t.Fatalf("Buckets after one registration = %v, want one cluster", buckets)
	}
	if buckets[0].CrashHash != "fp-a" || buckets[0].Members != 1 || buckets[0].Closed {
		t.Fatalf("cluster = %+v, want fp-a with one open member", buckets[0])
	}

	stats := c.Stats()
	if stats.Seeds != 1 || stats.Normal != 1 || stats.Retained != 0 || stats.Clusters != 1 || stats.Archived != 0 {
		t.Fatalf("Stats = %+v, want one normal seed in one cluster and no archive", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after one registration failed: %v", err)
	}
}

func TestAddSeedRepeatIsIdempotent(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustAdd(t, c, "seed-1", "", "fp-a")

	seeds := c.Seeds()
	if len(seeds) != 1 {
		t.Fatalf("Seeds after three registrations of the same fingerprint = %v, want one", seedIDs(seeds))
	}
	if seeds[0].CrashHash != "fp-a" || seeds[0].State != impl.SeedNormal {
		t.Fatalf("stored seed after repeated registration = %+v, want fp-a and normal", seeds[0])
	}
	buckets := c.Buckets()
	if len(buckets) != 1 || buckets[0].Members != 1 {
		t.Fatalf("Buckets after repeated registration = %+v, want one cluster with one member", buckets)
	}
	if stats := c.Stats(); stats.Seeds != 1 || stats.Normal != 1 {
		t.Fatalf("Stats after repeated registration = %+v, want one normal seed", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after repeated registration failed: %v", err)
	}
}

func TestClusterReturnsMembersInRegistrationOrder(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustAdd(t, c, "seed-2", "seed-1", "fp-a")
	mustAdd(t, c, "seed-3", "seed-2", "fp-a")

	members, err := c.Cluster("fp-a")
	if err != nil {
		t.Fatalf("Cluster(fp-a) failed: %v", err)
	}
	ids := seedIDs(members)
	if len(ids) != 3 || ids[0] != "seed-1" || ids[1] != "seed-2" || ids[2] != "seed-3" {
		t.Fatalf("Cluster(fp-a) = %v, want seed-1, seed-2, seed-3 in registration order", ids)
	}
	if members[1].Parent != "seed-1" || members[2].Parent != "seed-2" {
		t.Fatalf("cluster members lost their parent links: %+v", members)
	}
	for _, member := range members {
		if member.CrashHash != "fp-a" || member.State != impl.SeedNormal {
			t.Fatalf("cluster member = %+v, want fp-a and normal", member)
		}
	}
	buckets := c.Buckets()
	if len(buckets) != 1 || buckets[0].CrashHash != "fp-a" || buckets[0].Members != 3 || buckets[0].Closed {
		t.Fatalf("Buckets = %+v, want one open fp-a cluster with three members", buckets)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after three registrations failed: %v", err)
	}
}

func TestAddSeedConflictingFingerprintRejected(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")

	if err := c.AddSeed("seed-1", "", "fp-b"); !errors.Is(err, impl.ErrClusterConflict) {
		t.Fatalf("AddSeed with a conflicting fingerprint returned %v, want ErrClusterConflict", err)
	}

	seeds := c.Seeds()
	if len(seeds) != 1 || seeds[0].CrashHash != "fp-a" {
		t.Fatalf("Seeds after the rejected registration = %+v, want the original fp-a seed only", seeds)
	}
	if _, err := c.Cluster("fp-b"); !errors.Is(err, impl.ErrClusterNotFound) {
		t.Fatalf("Cluster(fp-b) after the rejected registration returned %v, want ErrClusterNotFound", err)
	}
	members, err := c.Cluster("fp-a")
	if err != nil || len(members) != 1 {
		t.Fatalf("Cluster(fp-a) = (%v, %v), want the original member", members, err)
	}
	if stats := c.Stats(); stats.Seeds != 1 || stats.Clusters != 1 {
		t.Fatalf("Stats after the rejected registration = %+v, want the original seed and cluster", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the rejected registration failed: %v", err)
	}
}

func TestRetainMovesSeedIntoRetention(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustRetain(t, c, "seed-1")

	seeds := c.Seeds()
	if len(seeds) != 1 || seeds[0].State != impl.SeedRetained {
		t.Fatalf("Seeds after Retain = %+v, want one retained seed", seeds)
	}
	stats := c.Stats()
	if stats.Retained != 1 || stats.Normal != 0 || stats.Archived != 1 {
		t.Fatalf("Stats after Retain = %+v, want one retained seed and one kept summary", stats)
	}
	if buckets := c.Buckets(); len(buckets) != 1 || buckets[0].Members != 1 {
		t.Fatalf("Buckets after Retain = %+v, want the seed still in its cluster", buckets)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after Retain failed: %v", err)
	}
}

func TestRetainRejectsUnknownAndDeletedSeed(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	if err := c.Retain("ghost"); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("Retain on an unknown identifier returned %v, want ErrSeedNotFound", err)
	}

	mustAdd(t, c, "seed-1", "", "fp-a")
	report, err := c.Cleanup([]string{"seed-1"})
	if err != nil {
		t.Fatalf("Cleanup(seed-1) failed: %v", err)
	}
	if len(report.Deleted) != 1 || report.Deleted[0] != "seed-1" {
		t.Fatalf("Cleanup report = %+v, want seed-1 removed", report)
	}
	if err := c.Retain("seed-1"); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("Retain on a removed seed returned %v, want ErrSeedNotFound", err)
	}
	if seeds := c.Seeds(); len(seeds) != 0 {
		t.Fatalf("Seeds after the rejected Retain = %v, want no ghost record", seedIDs(seeds))
	}
	stats := c.Stats()
	if stats.Seeds != 0 || stats.Retained != 0 || stats.Deleted != 1 || stats.Archived != 0 {
		t.Fatalf("Stats after the rejected Retain = %+v, want nothing retained", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the rejected Retain failed: %v", err)
	}
}

func TestCleanupDeletesNormalSeedsAndKeepsParentLinks(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "root", "", "fp-a")
	mustAdd(t, c, "child", "root", "fp-a")
	mustAdd(t, c, "other", "", "fp-b")

	report, err := c.Cleanup([]string{"root"})
	if err != nil {
		t.Fatalf("Cleanup(root) failed: %v", err)
	}
	if len(report.Deleted) != 1 || report.Deleted[0] != "root" {
		t.Fatalf("Cleanup report = %+v, want root removed", report)
	}
	if len(report.Skipped) != 0 {
		t.Fatalf("Cleanup skipped entries = %+v, want none for an ordinary seed", report.Skipped)
	}

	seeds := c.Seeds()
	if len(seeds) != 2 {
		t.Fatalf("Seeds after cleanup = %v, want child and other", seedIDs(seeds))
	}
	child, ok := findSeed(seeds, "child")
	if !ok {
		t.Fatal("the child seed disappeared with its parent")
	}
	if child.Parent != "root" {
		t.Fatalf("child parent after the parent was removed = %q, want root kept for tracing", child.Parent)
	}
	members, err := c.Cluster("fp-a")
	if err != nil || len(members) != 1 || members[0].ID != "child" {
		t.Fatalf("Cluster(fp-a) after cleanup = (%v, %v), want only child", members, err)
	}
	buckets := c.Buckets()
	for _, bucket := range buckets {
		if bucket.CrashHash == "fp-a" && bucket.Members != 1 {
			t.Fatalf("fp-a cluster after cleanup = %+v, want one member", bucket)
		}
	}
	if stats := c.Stats(); stats.Seeds != 2 || stats.Normal != 2 || stats.Deleted != 1 {
		t.Fatalf("Stats after cleanup = %+v, want two normal seeds and one removed", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after cleanup failed: %v", err)
	}
}

func TestCleanupSkipsRetainedSeed(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustRetain(t, c, "seed-1")

	report, err := c.Cleanup([]string{"seed-1"})
	if err != nil {
		t.Fatalf("Cleanup(seed-1) failed: %v", err)
	}
	if len(report.Deleted) != 0 {
		t.Fatalf("Cleanup deleted %v, want a retained seed left in place", report.Deleted)
	}
	if len(report.Skipped) != 1 || report.Skipped[0].ID != "seed-1" || report.Skipped[0].Reason != impl.SkipRetained {
		t.Fatalf("Cleanup skipped entries = %+v, want seed-1 reported as retained", report.Skipped)
	}
	seeds := c.Seeds()
	if len(seeds) != 1 || seeds[0].State != impl.SeedRetained {
		t.Fatalf("Seeds after the protected cleanup = %+v, want seed-1 still retained", seeds)
	}
	if stats := c.Stats(); stats.Retained != 1 || stats.Deleted != 0 {
		t.Fatalf("Stats after the protected cleanup = %+v, want the seed untouched", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the protected cleanup failed: %v", err)
	}
}

func TestCleanupDeduplicatesIdentifiers(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-a", "", "fp-a")
	mustAdd(t, c, "seed-b", "", "fp-b")

	report, err := c.Cleanup([]string{"seed-b", "seed-a", "seed-a", "seed-b", "seed-a"})
	if err != nil {
		t.Fatalf("Cleanup on repeated identifiers failed: %v", err)
	}
	if len(report.Deleted) != 2 || report.Deleted[0] != "seed-a" || report.Deleted[1] != "seed-b" {
		t.Fatalf("Cleanup report = %+v, want each identifier removed once in ascending order", report)
	}
	if len(report.Skipped) != 0 {
		t.Fatalf("Cleanup skipped entries = %+v, want none", report.Skipped)
	}
	if stats := c.Stats(); stats.Seeds != 0 || stats.Deleted != 2 {
		t.Fatalf("Stats after the deduplicated cleanup = %+v, want two removed seeds", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the deduplicated cleanup failed: %v", err)
	}
}

func TestPromoteRequiresRetention(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")

	if err := c.Promote("seed-1"); !errors.Is(err, impl.ErrNotRetained) {
		t.Fatalf("Promote on a normal seed returned %v, want ErrNotRetained", err)
	}
	seeds := c.Seeds()
	if len(seeds) != 1 || seeds[0].State != impl.SeedNormal {
		t.Fatalf("Seeds after the rejected promotion = %+v, want the seed still normal", seeds)
	}
	if stats := c.Stats(); stats.Promoted != 0 || stats.Normal != 1 || stats.Retained != 0 {
		t.Fatalf("Stats after the rejected promotion = %+v, want one normal seed", stats)
	}
	if err := c.Promote("ghost"); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("Promote on an unknown identifier returned %v, want ErrSeedNotFound", err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the rejected promotion failed: %v", err)
	}
}

func TestPromoteIsFinalState(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustRetain(t, c, "seed-1")
	if err := c.Promote("seed-1"); err != nil {
		t.Fatalf("Promote on a retained seed failed: %v", err)
	}

	if err := c.Promote("seed-1"); !errors.Is(err, impl.ErrAlreadyPromoted) {
		t.Fatalf("second Promote returned %v, want ErrAlreadyPromoted", err)
	}
	if err := c.Retain("seed-1"); !errors.Is(err, impl.ErrAlreadyPromoted) {
		t.Fatalf("Retain on a promoted seed returned %v, want ErrAlreadyPromoted", err)
	}
	seeds := c.Seeds()
	if len(seeds) != 1 || seeds[0].State != impl.SeedPromoted {
		t.Fatalf("Seeds after the final promotion = %+v, want one promoted seed", seeds)
	}
	stats := c.Stats()
	if stats.Promoted != 1 || stats.Retained != 0 || stats.Normal != 0 {
		t.Fatalf("Stats after the final promotion = %+v, want exactly one promoted seed", stats)
	}
	if report, err := c.Cleanup([]string{"seed-1"}); err != nil || len(report.Deleted) != 0 {
		t.Fatalf("Cleanup on the promoted seed = (%+v, %v), want it left in place", report, err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the final promotion failed: %v", err)
	}
}

func TestReproRequiresArchive(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")

	if _, err := c.Repro("seed-1"); !errors.Is(err, impl.ErrReproMissing) {
		t.Fatalf("Repro on a seed that never entered retention returned %v, want ErrReproMissing", err)
	}

	mustRetain(t, c, "seed-1")
	info, err := c.Repro("seed-1")
	if err != nil {
		t.Fatalf("Repro on a retained seed failed: %v", err)
	}
	if info.ID != "seed-1" || info.CrashHash != "fp-a" {
		t.Fatalf("reproduction summary = %+v, want seed-1 bound to fp-a", info)
	}
	if info.Command == "" || info.Digest == "" {
		t.Fatalf("reproduction summary = %+v, want a command and its digest", info)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after the retention failed: %v", err)
	}
}

func TestDiscardKeepsRepro(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustAdd(t, c, "seed-2", "", "fp-a")
	mustRetain(t, c, "seed-1")
	mustRetain(t, c, "seed-2")

	before, err := c.Repro("seed-1")
	if err != nil {
		t.Fatalf("Repro before Discard failed: %v", err)
	}
	if err := c.Discard("seed-1"); err != nil {
		t.Fatalf("Discard(seed-1) failed: %v", err)
	}
	after, err := c.Repro("seed-1")
	if err != nil {
		t.Fatalf("Repro after Discard failed: %v", err)
	}
	if after.Digest != before.Digest || after.Command != before.Command || after.CrashHash != "fp-a" {
		t.Fatalf("reproduction summary after Discard = %+v, want the same command and digest as %+v", after, before)
	}

	seeds := c.Seeds()
	discarded, ok := findSeed(seeds, "seed-1")
	if !ok || discarded.State != impl.SeedDiscarded {
		t.Fatalf("seed-1 after Discard = %+v (present=%v), want a discarded record", discarded, ok)
	}
	stats := c.Stats()
	if stats.Retained != 1 || stats.Discarded != 1 || stats.Archived != 2 {
		t.Fatalf("Stats after Discard = %+v, want one retained seed, one discarded seed and two kept summaries", stats)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after Discard failed: %v", err)
	}
}

func TestSnapshotRestoreRoundTrip(t *testing.T) {
	c := impl.NewCrashSeedRetention()
	mustAdd(t, c, "seed-1", "", "fp-a")
	mustAdd(t, c, "seed-2", "seed-1", "fp-a")
	mustAdd(t, c, "seed-3", "", "fp-b")
	mustAdd(t, c, "seed-4", "seed-1", "fp-a")
	mustRetain(t, c, "seed-1")
	mustRetain(t, c, "seed-3")
	mustRetain(t, c, "seed-4")
	if err := c.Promote("seed-3"); err != nil {
		t.Fatalf("Promote(seed-3) failed: %v", err)
	}
	if err := c.Discard("seed-1"); err != nil {
		t.Fatalf("Discard(seed-1) failed: %v", err)
	}

	snapshot, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snapshot) == 0 {
		t.Fatal("Snapshot returned no bytes")
	}
	beforeMembers, err := c.Cluster("fp-a")
	if err != nil {
		t.Fatalf("Cluster(fp-a) before the snapshot failed: %v", err)
	}
	beforeStats := c.Stats()
	beforeRepro, err := c.Repro("seed-1")
	if err != nil {
		t.Fatalf("Repro before the snapshot failed: %v", err)
	}

	restored := impl.NewCrashSeedRetention()
	if err := restored.Restore(snapshot); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	afterMembers, err := restored.Cluster("fp-a")
	if err != nil {
		t.Fatalf("Cluster(fp-a) after Restore failed: %v", err)
	}
	if len(afterMembers) != len(beforeMembers) {
		t.Fatalf("Cluster(fp-a) after Restore = %v, want the same members as %v", seedIDs(afterMembers), seedIDs(beforeMembers))
	}
	for i := range beforeMembers {
		if afterMembers[i].ID != beforeMembers[i].ID || afterMembers[i].State != beforeMembers[i].State {
			t.Fatalf("Cluster(fp-a) after Restore = %+v, want %+v", afterMembers, beforeMembers)
		}
	}
	if after := restored.Stats(); after != beforeStats {
		t.Fatalf("Stats after Restore = %+v, want %+v", after, beforeStats)
	}
	afterRepro, err := restored.Repro("seed-1")
	if err != nil || afterRepro.Digest != beforeRepro.Digest {
		t.Fatalf("Repro after Restore = (%+v, %v), want the original summary %+v", afterRepro, err, beforeRepro)
	}
	if seeds := restored.Seeds(); len(seeds) != 4 {
		t.Fatalf("Seeds after Restore = %v, want the four registered seeds", seedIDs(seeds))
	}
	if err := restored.Validate(); err != nil {
		t.Fatalf("Validate after Restore failed: %v", err)
	}

	statsBeforeBad := restored.Stats()
	if err := restored.Restore([]byte("{not-a-retention-snapshot")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore on malformed content returned %v, want ErrInvalidSnapshot", err)
	}
	if after := restored.Stats(); after != statsBeforeBad {
		t.Fatalf("Stats after the rejected Restore = %+v, want %+v unchanged", after, statsBeforeBad)
	}
	if seeds := restored.Seeds(); len(seeds) != 4 {
		t.Fatalf("Seeds after the rejected Restore = %v, want the four seeds untouched", seedIDs(seeds))
	}
	if err := restored.Validate(); err != nil {
		t.Fatalf("Validate after the rejected Restore failed: %v", err)
	}
}
