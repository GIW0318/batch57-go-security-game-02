package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-vuln-20"
)

func newScheduler(t *testing.T) *impl.FuzzScheduleSnapshot {
	t.Helper()
	s := impl.NewFuzzScheduleSnapshot(impl.Config{})
	if s == nil {
		t.Fatal("NewFuzzScheduleSnapshot returned nil")
	}
	return s
}

func mustAddSeed(t *testing.T, s *impl.FuzzScheduleSnapshot, id string, energy int) {
	t.Helper()
	if err := s.AddSeed(id, energy); err != nil {
		t.Fatalf("AddSeed(%q, %d) failed: %v", id, energy, err)
	}
}

func seedViews(t *testing.T, s *impl.FuzzScheduleSnapshot) map[string]impl.SeedView {
	t.Helper()
	views := s.Seeds()
	out := make(map[string]impl.SeedView, len(views))
	for _, view := range views {
		out[view.ID] = view
	}
	return out
}

func mustPick(t *testing.T, s *impl.FuzzScheduleSnapshot) string {
	t.Helper()
	id, err := s.Pick()
	if err != nil {
		t.Fatalf("Pick failed: %v", err)
	}
	return id
}

func mustFreeze(t *testing.T, s *impl.FuzzScheduleSnapshot) {
	t.Helper()
	if err := s.Freeze(); err != nil {
		t.Fatalf("Freeze failed: %v", err)
	}
}

func mustSnapshot(t *testing.T, s *impl.FuzzScheduleSnapshot) impl.Snapshot {
	t.Helper()
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	return snap
}

func cloneSnapshot(snap impl.Snapshot) impl.Snapshot {
	out := snap
	out.Seeds = append([]impl.SeedEnergy(nil), snap.Seeds...)
	out.Covered = append([]string(nil), snap.Covered...)
	return out
}

func TestAddSeedRegistersAndUpdatesDuplicate(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 3)
	mustAddSeed(t, s, "seed-b", 5)

	views := s.Seeds()
	if len(views) != 2 {
		t.Fatalf("Seeds() returned %d entries, want 2", len(views))
	}
	byID := seedViews(t, s)
	if v := byID["seed-a"]; v.Energy != 3 || v.Covered {
		t.Fatalf("seed-a view = %+v, want energy 3 and not covered", v)
	}
	if v := byID["seed-b"]; v.Energy != 5 || v.Covered {
		t.Fatalf("seed-b view = %+v, want energy 5 and not covered", v)
	}

	mustAddSeed(t, s, "seed-a", 7)
	views = s.Seeds()
	if len(views) != 2 {
		t.Fatalf("Seeds() after a duplicate AddSeed returned %d entries, want 2", len(views))
	}
	if v := seedViews(t, s)["seed-a"]; v.Energy != 7 {
		t.Fatalf("seed-a energy after a duplicate AddSeed = %d, want 7", v.Energy)
	}

	if err := s.AddSeed("", 4); !errors.Is(err, impl.ErrInvalidSeed) {
		t.Fatalf("AddSeed with a blank number error = %v, want ErrInvalidSeed", err)
	}
	if err := s.AddSeed("seed-c", 0); !errors.Is(err, impl.ErrInvalidSeed) {
		t.Fatalf("AddSeed with zero energy error = %v, want ErrInvalidSeed", err)
	}
	if err := s.AddSeed("seed-c", -2); !errors.Is(err, impl.ErrInvalidSeed) {
		t.Fatalf("AddSeed with negative energy error = %v, want ErrInvalidSeed", err)
	}
	if views := s.Seeds(); len(views) != 2 {
		t.Fatalf("Seeds() after rejected AddSeed calls returned %d entries, want 2", len(views))
	}
	if stats := s.Stats(); stats.Seeds != 2 {
		t.Fatalf("Stats().Seeds = %d, want 2", stats.Seeds)
	}

	views = s.Seeds()
	views[0].Energy = 999
	if s.Seeds()[0].Energy == 999 {
		t.Fatal("Seeds() returned a slice that shares storage with the scheduler")
	}
}

func TestPickOrdersByEnergyThenID(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-c", 2)
	mustAddSeed(t, s, "seed-a", 2)
	mustAddSeed(t, s, "seed-b", 5)
	mustAddSeed(t, s, "seed-d", 5)

	want := []string{"seed-b", "seed-d", "seed-a", "seed-c"}
	for i, id := range want {
		if got := mustPick(t, s); got != id {
			t.Fatalf("Pick #%d = %q, want %q", i+1, got, id)
		}
		if cur := s.Cursor(); cur != i+1 {
			t.Fatalf("Cursor after Pick #%d = %d, want %d", i+1, cur, i+1)
		}
	}
}

func TestPickOnEmptySetReportsSeedNotFound(t *testing.T) {
	s := newScheduler(t)
	if id, err := s.Pick(); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("Pick on an empty set = (%q, %v), want ErrSeedNotFound", id, err)
	}
	if cur := s.Cursor(); cur != 0 {
		t.Fatalf("Cursor after a rejected Pick = %d, want 0", cur)
	}
	if stats := s.Stats(); stats.Seeds != 0 || stats.Covered != 0 {
		t.Fatalf("Stats after a rejected Pick = %+v, want an empty scheduler", stats)
	}
}

func TestPickRepeatsTheSameOrderAcrossRounds(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 1)
	mustAddSeed(t, s, "seed-b", 2)
	mustAddSeed(t, s, "seed-c", 3)

	want := []string{"seed-c", "seed-b", "seed-a", "seed-c", "seed-b", "seed-a"}
	for i, id := range want {
		if got := mustPick(t, s); got != id {
			t.Fatalf("Pick #%d = %q, want %q", i+1, got, id)
		}
	}
	if cur := s.Cursor(); cur != 3 {
		t.Fatalf("Cursor after two full rounds = %d, want 3", cur)
	}
	if views := s.Seeds(); len(views) != 3 {
		t.Fatalf("Seeds() returned %d entries, want 3", len(views))
	}
}

func TestRecordRunOnlyAcceptsLatestUnrecordedPick(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	mustAddSeed(t, s, "seed-b", 2)

	first := mustPick(t, s)
	if first != "seed-a" {
		t.Fatalf("first Pick = %q, want seed-a", first)
	}
	second := mustPick(t, s)
	if second != "seed-b" {
		t.Fatalf("second Pick = %q, want seed-b", second)
	}

	if err := s.RecordRun(first); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("RecordRun for an older pick error = %v, want ErrSeedNotFound", err)
	}
	if err := s.RecordRun("seed-zzz"); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("RecordRun for an unknown seed error = %v, want ErrSeedNotFound", err)
	}
	if err := s.RecordRun(second); err != nil {
		t.Fatalf("RecordRun for the latest pick failed: %v", err)
	}
	if err := s.RecordRun(second); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("repeated RecordRun error = %v, want ErrSeedNotFound", err)
	}
	if stats := s.Stats(); stats.Covered != 1 {
		t.Fatalf("Stats().Covered = %d, want 1", stats.Covered)
	}
	views := seedViews(t, s)
	if !views[second].Covered {
		t.Fatalf("%s view = %+v, want it covered after RecordRun", second, views[second])
	}
	if views[first].Covered {
		t.Fatalf("%s view = %+v, want it uncovered because its RecordRun was rejected", first, views[first])
	}
}

func TestRecordRunBeforeAnyPickIsRejected(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	if err := s.RecordRun("seed-a"); !errors.Is(err, impl.ErrSeedNotFound) {
		t.Fatalf("RecordRun without a pick error = %v, want ErrSeedNotFound", err)
	}
	if stats := s.Stats(); stats.Covered != 0 {
		t.Fatalf("Stats().Covered = %d, want 0", stats.Covered)
	}
}

func TestRecordRunWritesCoverageAndSpendsEnergy(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	if got := mustPick(t, s); got != "seed-a" {
		t.Fatalf("Pick = %q, want seed-a", got)
	}
	if err := s.RecordRun("seed-a"); err != nil {
		t.Fatalf("RecordRun failed: %v", err)
	}
	view := seedViews(t, s)["seed-a"]
	if !view.Covered {
		t.Fatalf("seed-a view = %+v, want it covered", view)
	}
	if view.Energy != 1 {
		t.Fatalf("seed-a energy after one run = %d, want 1", view.Energy)
	}

	if got := mustPick(t, s); got != "seed-a" {
		t.Fatalf("Pick after the record = %q, want seed-a", got)
	}
	if err := s.RecordRun("seed-a"); err != nil {
		t.Fatalf("second RecordRun failed: %v", err)
	}
	if view := seedViews(t, s)["seed-a"]; view.Energy != 1 {
		t.Fatalf("seed-a energy after a second run = %d, want it to stay at 1", view.Energy)
	}
	if stats := s.Stats(); stats.Covered != 1 {
		t.Fatalf("Stats().Covered = %d, want the covered set to keep one entry", stats.Covered)
	}
}

func TestFreezeBlocksSchedulingChanges(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	if got := mustPick(t, s); got != "seed-a" {
		t.Fatalf("Pick = %q, want seed-a", got)
	}
	mustFreeze(t, s)
	if _, err := s.Pick(); !errors.Is(err, impl.ErrFrozen) {
		t.Fatalf("Pick while frozen error = %v, want ErrFrozen", err)
	}
	if err := s.AddSeed("seed-b", 1); !errors.Is(err, impl.ErrFrozen) {
		t.Fatalf("AddSeed while frozen error = %v, want ErrFrozen", err)
	}
	if err := s.RecordRun("seed-a"); !errors.Is(err, impl.ErrFrozen) {
		t.Fatalf("RecordRun while frozen error = %v, want ErrFrozen", err)
	}
	if stats := s.Stats(); stats.Seeds != 1 {
		t.Fatalf("Stats().Seeds = %d, want the rejected AddSeed to leave one seed", stats.Seeds)
	}
}

func TestSnapshotOnlyWhileFrozen(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-b", 2)
	mustAddSeed(t, s, "seed-a", 3)

	if _, err := s.Snapshot(); !errors.Is(err, impl.ErrRestoreBusy) {
		t.Fatalf("Snapshot before Freeze error = %v, want ErrRestoreBusy", err)
	}
	mustFreeze(t, s)
	snap := mustSnapshot(t, s)
	if snap.Version != impl.SnapshotVersion {
		t.Fatalf("snapshot version = %d, want %d", snap.Version, impl.SnapshotVersion)
	}
	if len(snap.Seeds) != 2 {
		t.Fatalf("snapshot holds %d energies, want 2", len(snap.Seeds))
	}
	energies := map[string]int{}
	for _, seed := range snap.Seeds {
		energies[seed.ID] = seed.Energy
	}
	if energies["seed-a"] != 3 || energies["seed-b"] != 2 {
		t.Fatalf("snapshot energies = %v, want seed-a 3 and seed-b 2", energies)
	}
	if snap.Cursor != 0 {
		t.Fatalf("snapshot cursor = %d, want 0", snap.Cursor)
	}
	if snap.CursorEpoch != snap.Generation {
		t.Fatalf("snapshot cursor epoch = %d, want the generation %d", snap.CursorEpoch, snap.Generation)
	}
	if snap.Pending != "" {
		t.Fatalf("snapshot pending = %q, want an empty marker before any pick", snap.Pending)
	}
	if len(snap.Covered) != 0 {
		t.Fatalf("snapshot covered = %v, want none", snap.Covered)
	}
}

func TestValidateAcceptsWellFormedSnapshot(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	mustAddSeed(t, s, "seed-b", 3)
	if got := mustPick(t, s); got != "seed-b" {
		t.Fatalf("Pick = %q, want seed-b", got)
	}
	if err := s.RecordRun("seed-b"); err != nil {
		t.Fatalf("RecordRun failed: %v", err)
	}
	mustFreeze(t, s)
	snap := mustSnapshot(t, s)
	if err := s.Validate(snap); err != nil {
		t.Fatalf("Validate rejected a snapshot written by Snapshot: %v", err)
	}
	if len(snap.Covered) != 1 || snap.Covered[0] != "seed-b" {
		t.Fatalf("snapshot covered = %v, want [seed-b]", snap.Covered)
	}
	if snap.Cursor != 1 {
		t.Fatalf("snapshot cursor = %d, want 1", snap.Cursor)
	}
	if snap.EnergyEpoch != snap.Generation || snap.CoverEpoch != snap.Generation || snap.CursorEpoch != snap.Generation {
		t.Fatalf("snapshot epochs = %d/%d/%d, want the generation %d on all three",
			snap.EnergyEpoch, snap.CoverEpoch, snap.CursorEpoch, snap.Generation)
	}
}

func TestValidateRejectsCorruptSnapshots(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	mustAddSeed(t, s, "seed-b", 3)
	mustFreeze(t, s)
	good := mustSnapshot(t, s)

	if err := s.Validate(impl.Snapshot{}); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Validate of the zero snapshot error = %v, want ErrInvalidSnapshot", err)
	}

	cases := []struct {
		label  string
		mutate func(*impl.Snapshot)
		wants  []error
	}{
		{
			label:  "version",
			mutate: func(sn *impl.Snapshot) { sn.Version++ },
			wants:  []error{impl.ErrInvalidSnapshot},
		},
		{
			label:  "missing energy table",
			mutate: func(sn *impl.Snapshot) { sn.Seeds = nil },
			wants:  []error{impl.ErrInvalidSnapshot},
		},
		{
			label:  "zero energy",
			mutate: func(sn *impl.Snapshot) { sn.Seeds[0].Energy = 0 },
			wants:  []error{impl.ErrSnapshotCorrupt},
		},
		{
			label:  "blank seed",
			mutate: func(sn *impl.Snapshot) { sn.Seeds[0].ID = "" },
			wants:  []error{impl.ErrSnapshotCorrupt},
		},
		{
			label:  "duplicate seed",
			mutate: func(sn *impl.Snapshot) { sn.Seeds = append(sn.Seeds, sn.Seeds[0]) },
			wants:  []error{impl.ErrSnapshotCorrupt},
		},
		{
			label:  "unknown covered seed",
			mutate: func(sn *impl.Snapshot) { sn.Covered = []string{"seed-zzz"} },
			wants:  []error{impl.ErrSnapshotCorrupt},
		},
		{
			label:  "epoch drift",
			mutate: func(sn *impl.Snapshot) { sn.CoverEpoch = sn.Generation + 1 },
			wants:  []error{impl.ErrSnapshotCorrupt},
		},
		{
			label:  "unknown pending seed",
			mutate: func(sn *impl.Snapshot) { sn.Pending = "seed-zzz" },
			wants:  []error{impl.ErrSnapshotCorrupt},
		},
		{
			label:  "negative cursor",
			mutate: func(sn *impl.Snapshot) { sn.Cursor = -1 },
			wants:  []error{impl.ErrCursorOutOfRange, impl.ErrSnapshotCorrupt},
		},
		{
			label:  "cursor past the energy table",
			mutate: func(sn *impl.Snapshot) { sn.Cursor = len(sn.Seeds) + 1 },
			wants:  []error{impl.ErrCursorOutOfRange},
		},
	}
	for _, tc := range cases {
		snap := cloneSnapshot(good)
		tc.mutate(&snap)
		err := s.Validate(snap)
		for _, want := range tc.wants {
			if !errors.Is(err, want) {
				t.Fatalf("Validate with a %s snapshot error = %v, want %v", tc.label, err, want)
			}
		}
	}
}

func TestRestoreRejectsCursorOutOfRange(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	mustAddSeed(t, s, "seed-b", 3)
	mustFreeze(t, s)
	snap := mustSnapshot(t, s)

	bad := cloneSnapshot(snap)
	bad.Cursor = len(snap.Seeds) + 1

	target := newScheduler(t)
	if err := target.Restore(bad); !errors.Is(err, impl.ErrCursorOutOfRange) {
		t.Fatalf("Restore with an out-of-range cursor error = %v, want ErrCursorOutOfRange", err)
	}
	if views := target.Seeds(); len(views) != 0 {
		t.Fatalf("Seeds() after a rejected Restore = %v, want none", views)
	}
	if gen := target.Generation(); gen != 1 {
		t.Fatalf("Generation() after a rejected Restore = %d, want 1", gen)
	}
	if stats := target.Stats(); stats.Restores != 0 {
		t.Fatalf("Stats().Restores after a rejected Restore = %d, want 0", stats.Restores)
	}
}

func TestRestoreRequiresMatchingGeneration(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 2)
	mustFreeze(t, s)
	snap := mustSnapshot(t, s)

	target := newScheduler(t)
	if err := target.Restore(snap); err != nil {
		t.Fatalf("first Restore failed: %v", err)
	}
	if gen := target.Generation(); gen != snap.Generation+1 {
		t.Fatalf("Generation() after Restore = %d, want %d", gen, snap.Generation+1)
	}
	if stats := target.Stats(); stats.Restores != 1 {
		t.Fatalf("Stats().Restores = %d, want 1", stats.Restores)
	}
	if err := target.Restore(snap); !errors.Is(err, impl.ErrGenerationMismatch) {
		t.Fatalf("second Restore of the same snapshot error = %v, want ErrGenerationMismatch", err)
	}
	if gen := target.Generation(); gen != snap.Generation+1 {
		t.Fatalf("Generation() after a rejected Restore = %d, want %d", gen, snap.Generation+1)
	}
	if stats := target.Stats(); stats.Restores != 1 {
		t.Fatalf("Stats().Restores after a rejected Restore = %d, want 1", stats.Restores)
	}
	if views := target.Seeds(); len(views) != 1 {
		t.Fatalf("Seeds() after a rejected Restore returned %d entries, want 1", len(views))
	}
}

func TestRestoreContinuesFromCursor(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 3)
	mustAddSeed(t, s, "seed-b", 2)
	mustAddSeed(t, s, "seed-c", 1)

	if got := mustPick(t, s); got != "seed-a" {
		t.Fatalf("first Pick = %q, want seed-a", got)
	}
	if err := s.RecordRun("seed-a"); err != nil {
		t.Fatalf("RecordRun failed: %v", err)
	}
	mustFreeze(t, s)
	snap := mustSnapshot(t, s)
	if snap.Cursor != 1 {
		t.Fatalf("snapshot cursor = %d, want 1", snap.Cursor)
	}

	target := newScheduler(t)
	if err := target.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if cur := target.Cursor(); cur != 1 {
		t.Fatalf("Cursor() after Restore = %d, want 1", cur)
	}
	if got := mustPick(t, target); got != "seed-b" {
		t.Fatalf("Pick after Restore = %q, want seed-b from the snapshot cursor", got)
	}
	if cur := target.Cursor(); cur != 2 {
		t.Fatalf("Cursor() after the resumed Pick = %d, want 2", cur)
	}
	if got := mustPick(t, target); got != "seed-c" {
		t.Fatalf("second Pick after Restore = %q, want seed-c", got)
	}
	if v := seedViews(t, target)["seed-a"]; !v.Covered || v.Energy != 2 {
		t.Fatalf("seed-a view after Restore = %+v, want covered with energy 2", v)
	}
}

func TestConcurrentPicksKeepOneCursor(t *testing.T) {
	s := newScheduler(t)
	mustAddSeed(t, s, "seed-a", 1)
	mustAddSeed(t, s, "seed-b", 2)
	mustAddSeed(t, s, "seed-c", 3)

	const workers = 8
	const perWorker = 25
	start := make(chan struct{})
	ids := make(chan string, workers*perWorker)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < perWorker; j++ {
				id, err := s.Pick()
				if err != nil {
					errs <- err
					return
				}
				ids <- id
			}
		}()
	}
	close(start)
	wg.Wait()
	close(ids)
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent Pick failed: %v", err)
	}
	seen := map[string]int{}
	total := 0
	for id := range ids {
		if id != "seed-a" && id != "seed-b" && id != "seed-c" {
			t.Fatalf("concurrent Pick returned an unknown seed %q", id)
		}
		seen[id]++
		total++
	}
	if total != workers*perWorker {
		t.Fatalf("collected %d picks, want %d", total, workers*perWorker)
	}
	for _, id := range []string{"seed-a", "seed-b", "seed-c"} {
		if seen[id] == 0 {
			t.Fatalf("seed %s was never picked under concurrency: %v", id, seen)
		}
	}
	if cur := s.Cursor(); cur != (workers*perWorker)%3 {
		t.Fatalf("Cursor() after %d picks = %d, want %d", total, cur, (workers*perWorker)%3)
	}
}
