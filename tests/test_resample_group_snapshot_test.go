package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-av-20"
)

func newGroup(t *testing.T, ratio, initialResidue int) *impl.ResampleGroupSnapshot {
	t.Helper()
	g := impl.NewResampleGroupSnapshot(impl.Config{Ratio: ratio, InitialResidue: initialResidue})
	if g == nil {
		t.Fatal("NewResampleGroupSnapshot returned nil")
	}
	return g
}

func mustJoin(t *testing.T, g *impl.ResampleGroupSnapshot, streamID string) {
	t.Helper()
	if err := g.Join(streamID); err != nil {
		t.Fatalf("Join(%q) failed: %v", streamID, err)
	}
}

func mustAdvance(t *testing.T, g *impl.ResampleGroupSnapshot, frames int) {
	t.Helper()
	if err := g.Advance(frames); err != nil {
		t.Fatalf("Advance(%d) failed: %v", frames, err)
	}
}

func mustPause(t *testing.T, g *impl.ResampleGroupSnapshot) {
	t.Helper()
	if err := g.Pause(); err != nil {
		t.Fatalf("Pause() failed: %v", err)
	}
}

func mustResume(t *testing.T, g *impl.ResampleGroupSnapshot) {
	t.Helper()
	if err := g.Resume(); err != nil {
		t.Fatalf("Resume() failed: %v", err)
	}
}

func mustCapture(t *testing.T, g *impl.ResampleGroupSnapshot) impl.GroupSnapshot {
	t.Helper()
	snap, err := g.Capture()
	if err != nil {
		t.Fatalf("Capture() failed: %v", err)
	}
	return snap
}

func mustResidue(t *testing.T, g *impl.ResampleGroupSnapshot, streamID string, want int) {
	t.Helper()
	got, ok := g.Residue(streamID)
	if !ok {
		t.Fatalf("Residue(%q) reports no such lane", streamID)
	}
	if got != want {
		t.Fatalf("Residue(%q) = %d, want %d", streamID, got, want)
	}
}

func mustStats(t *testing.T, g *impl.ResampleGroupSnapshot, want impl.Stats) {
	t.Helper()
	if got := g.Stats(); got != want {
		t.Fatalf("Stats() = %+v, want %+v", got, want)
	}
}

func cloneSnapshot(s impl.GroupSnapshot) impl.GroupSnapshot {
	out := impl.GroupSnapshot{
		Origin:     s.Origin,
		Ratio:      s.Ratio,
		Generation: s.Generation,
		Lanes:      make([]impl.LaneSnapshot, len(s.Lanes)),
	}
	copy(out.Lanes, s.Lanes)
	return out
}

func laneByID(t *testing.T, snap impl.GroupSnapshot, streamID string) impl.LaneSnapshot {
	t.Helper()
	for _, lane := range snap.Lanes {
		if lane.StreamID == streamID {
			return lane
		}
	}
	t.Fatalf("snapshot has no lane %q: %+v", streamID, snap.Lanes)
	return impl.LaneSnapshot{}
}

func TestNewGroupStartsAtZeroAndJoinsLanes(t *testing.T) {
	g := newGroup(t, 4, 1)
	if got := g.Origin(); got != 0 {
		t.Fatalf("Origin() = %d, want 0", got)
	}
	if residue, ok := g.Residue("ghost"); ok || residue != 0 {
		t.Fatalf("Residue(ghost) = (%d, %v), want (0, false)", residue, ok)
	}
	if got := g.Emitted("ghost"); got != 0 {
		t.Fatalf("Emitted(ghost) = %d, want 0", got)
	}

	if err := g.Join(""); !errors.Is(err, impl.ErrLaneMissing) {
		t.Fatalf("Join with a blank id error = %v, want ErrLaneMissing", err)
	}
	mustJoin(t, g, "lead")
	if err := g.Join("lead"); !errors.Is(err, impl.ErrLaneMissing) {
		t.Fatalf("repeated Join(lead) error = %v, want ErrLaneMissing", err)
	}
	if got, ok := g.Residue("lead"); !ok || got != 1 {
		t.Fatalf("Residue(lead) = (%d, %v), want (1, true)", got, ok)
	}
	if got := g.Emitted("lead"); got != 0 {
		t.Fatalf("Emitted(lead) = %d, want 0", got)
	}

	mustJoin(t, g, "aux")
	mustStats(t, g, impl.Stats{Channels: 2, Origin: 0})
}

func TestJoinOffsetFollowsGroupOrigin(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "lead")
	mustAdvance(t, g, 3)
	mustJoin(t, g, "aux")
	mustAdvance(t, g, 1)
	mustPause(t, g)

	snap := mustCapture(t, g)
	if snap.Origin != 4 || snap.Ratio != 4 {
		t.Fatalf("snapshot origin/ratio = %d/%d, want 4/4", snap.Origin, snap.Ratio)
	}
	lead := laneByID(t, snap, "lead")
	if lead.JoinOffset != 0 || lead.Residue != 0 || lead.Emitted != 1 {
		t.Fatalf("lead snapshot = %+v, want join offset 0, residue 0 and one output", lead)
	}
	aux := laneByID(t, snap, "aux")
	if aux.JoinOffset != 3 || aux.Residue != 1 || aux.Emitted != 0 {
		t.Fatalf("aux snapshot = %+v, want join offset 3, residue 1 and no output", aux)
	}
}

func TestAdvanceAccumulatesResidueAndProducesOutputs(t *testing.T) {
	g := newGroup(t, 3, 2)
	mustJoin(t, g, "a")
	mustJoin(t, g, "b")

	mustAdvance(t, g, 1)
	mustResidue(t, g, "a", 0)
	mustResidue(t, g, "b", 0)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) = %d, want 1", got)
	}
	if got := g.Emitted("b"); got != 1 {
		t.Fatalf("Emitted(b) = %d, want 1", got)
	}

	mustAdvance(t, g, 4)
	mustResidue(t, g, "a", 1)
	mustResidue(t, g, "b", 1)
	if got := g.Emitted("a"); got != 2 {
		t.Fatalf("Emitted(a) = %d, want 2", got)
	}
	if got := g.Origin(); got != 5 {
		t.Fatalf("Origin() = %d, want 5", got)
	}
	mustStats(t, g, impl.Stats{Channels: 2, Origin: 5})
}

func TestAdvanceRejectsNonPositiveFrames(t *testing.T) {
	g := newGroup(t, 4, 1)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 2)
	mustResidue(t, g, "a", 3)

	if err := g.Advance(0); err == nil {
		t.Fatal("Advance(0) returned nil, want an error")
	}
	if err := g.Advance(-3); err == nil {
		t.Fatal("Advance(-3) returned nil, want an error")
	}
	mustResidue(t, g, "a", 3)
	if got := g.Emitted("a"); got != 0 {
		t.Fatalf("Emitted(a) after rejected advances = %d, want 0", got)
	}
	if got := g.Origin(); got != 2 {
		t.Fatalf("Origin() after rejected advances = %d, want 2", got)
	}

	mustAdvance(t, g, 2)
	mustResidue(t, g, "a", 1)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) after a valid advance = %d, want 1", got)
	}
}

func TestPauseFreezesGroupAndIsIdempotent(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 2)

	mustPause(t, g)
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 2, Paused: true})
	mustPause(t, g)
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 2, Paused: true})

	if err := g.Advance(1); err == nil {
		t.Fatal("Advance while paused returned nil, want an error")
	}
	mustResidue(t, g, "a", 2)
	if got := g.Origin(); got != 2 {
		t.Fatalf("Origin() after rejected advance = %d, want 2", got)
	}
	if got := g.Emitted("a"); got != 0 {
		t.Fatalf("Emitted(a) after rejected advance = %d, want 0", got)
	}
}

func TestResumeOnlyAppliesWhilePausedAndIsIdempotent(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")

	if err := g.Resume(); err != nil {
		t.Fatalf("Resume while advancing error = %v, want nil", err)
	}
	mustStats(t, g, impl.Stats{Channels: 1})
	mustAdvance(t, g, 1)

	mustPause(t, g)
	mustResume(t, g)
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 1})
	mustResume(t, g)
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 1})

	mustAdvance(t, g, 3)
	mustResidue(t, g, "a", 0)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) = %d, want 1", got)
	}
	if got := g.Origin(); got != 4 {
		t.Fatalf("Origin() = %d, want 4", got)
	}
}

func TestCaptureRequiresPausedPhaseAndBumpsGeneration(t *testing.T) {
	g := newGroup(t, 4, 1)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 2)

	if _, err := g.Capture(); !errors.Is(err, impl.ErrRestoreConflict) {
		t.Fatalf("Capture while advancing error = %v, want ErrRestoreConflict", err)
	}
	if got := g.Origin(); got != 2 {
		t.Fatalf("Origin() after rejected Capture = %d, want 2", got)
	}

	mustPause(t, g)
	first := mustCapture(t, g)
	if first.Generation != 1 {
		t.Fatalf("first snapshot generation = %d, want 1", first.Generation)
	}
	if first.Origin != 2 || first.Ratio != 4 || len(first.Lanes) != 1 {
		t.Fatalf("first snapshot = %+v, want origin 2, ratio 4 and one lane", first)
	}
	lane := laneByID(t, first, "a")
	if lane.Residue != 3 || lane.Emitted != 0 || lane.JoinOffset != 0 {
		t.Fatalf("first snapshot lane = %+v, want residue 3, no output and join offset 0", lane)
	}

	second := mustCapture(t, g)
	if second.Generation != 2 {
		t.Fatalf("second snapshot generation = %d, want 2", second.Generation)
	}
	if second.Origin != 2 {
		t.Fatalf("second snapshot origin = %d, want 2", second.Origin)
	}
	lane = laneByID(t, second, "a")
	if lane.Residue != 3 || lane.Emitted != 0 {
		t.Fatalf("second snapshot lane = %+v, want the unchanged pause point", lane)
	}
}

func TestCaptureReturnsDetachedSnapshot(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 6)
	mustPause(t, g)

	snap := mustCapture(t, g)
	snap.Origin = 99
	snap.Ratio = 7
	snap.Generation = 9
	snap.Lanes[0].Residue = 3
	snap.Lanes[0].Emitted = 8
	snap.Lanes[0].JoinOffset = 5

	mustResidue(t, g, "a", 2)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) = %d, want 1", got)
	}
	if got := g.Origin(); got != 6 {
		t.Fatalf("Origin() = %d, want 6", got)
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 6, Paused: true})

	fresh := mustCapture(t, g)
	if fresh.Origin != 6 || fresh.Ratio != 4 || fresh.Generation != 2 {
		t.Fatalf("fresh snapshot = %+v, want origin 6, ratio 4 and generation 2", fresh)
	}
	lane := laneByID(t, fresh, "a")
	if lane.Residue != 2 || lane.Emitted != 1 || lane.JoinOffset != 0 {
		t.Fatalf("fresh snapshot lane = %+v, want residue 2, one output and join offset 0", lane)
	}
}

func TestValidateChecksSnapshotConsistency(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustJoin(t, g, "b")
	mustAdvance(t, g, 3)
	mustPause(t, g)
	snap := mustCapture(t, g)

	if err := g.Validate(snap); err != nil {
		t.Fatalf("Validate on a captured snapshot error = %v, want nil", err)
	}

	bad := cloneSnapshot(snap)
	bad.Ratio = 0
	if err := g.Validate(bad); !errors.Is(err, impl.ErrSnapshotInvalid) {
		t.Fatalf("Validate with a zero ratio error = %v, want ErrSnapshotInvalid", err)
	}

	bad = cloneSnapshot(snap)
	bad.Lanes[0].Emitted = -1
	if err := g.Validate(bad); !errors.Is(err, impl.ErrSnapshotInvalid) {
		t.Fatalf("Validate with a negative emitted count error = %v, want ErrSnapshotInvalid", err)
	}

	bad = cloneSnapshot(snap)
	bad.Lanes[0].StreamID = ""
	if err := g.Validate(bad); !errors.Is(err, impl.ErrSnapshotInvalid) {
		t.Fatalf("Validate with a blank lane error = %v, want ErrSnapshotInvalid", err)
	}

	bad = cloneSnapshot(snap)
	bad.Lanes[1].StreamID = bad.Lanes[0].StreamID
	if err := g.Validate(bad); !errors.Is(err, impl.ErrSnapshotInvalid) {
		t.Fatalf("Validate with a repeated lane error = %v, want ErrSnapshotInvalid", err)
	}

	bad = cloneSnapshot(snap)
	bad.Lanes[0].JoinOffset = -1
	if err := g.Validate(bad); !errors.Is(err, impl.ErrSnapshotInvalid) {
		t.Fatalf("Validate with a negative join offset error = %v, want ErrSnapshotInvalid", err)
	}

	bad = cloneSnapshot(snap)
	bad.Lanes[0].Residue = -1
	if err := g.Validate(bad); !errors.Is(err, impl.ErrResidueMismatch) {
		t.Fatalf("Validate with a negative residue error = %v, want ErrResidueMismatch", err)
	}

	bad = cloneSnapshot(snap)
	bad.Lanes[0].Residue = snap.Ratio + 1
	if err := g.Validate(bad); !errors.Is(err, impl.ErrResidueMismatch) {
		t.Fatalf("Validate with a residue above the ratio error = %v, want ErrResidueMismatch", err)
	}
}

func TestRestoreRequiresPausedPhase(t *testing.T) {
	g := newGroup(t, 4, 1)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 3)
	mustPause(t, g)
	snap := mustCapture(t, g)
	mustResume(t, g)

	if err := g.Restore(snap); !errors.Is(err, impl.ErrRestoreConflict) {
		t.Fatalf("Restore while advancing error = %v, want ErrRestoreConflict", err)
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 3})
	mustResidue(t, g, "a", 0)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) after rejected Restore = %d, want 1", got)
	}

	mustPause(t, g)
	if err := g.Restore(snap); err != nil {
		t.Fatalf("Restore while paused failed: %v", err)
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 3, Paused: true, Restores: 1})
	mustResidue(t, g, "a", 0)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) after Restore = %d, want 1", got)
	}
}

func TestRestoreRejectsLaneSetMismatch(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 2)
	mustPause(t, g)
	snap := mustCapture(t, g)
	mustResume(t, g)
	mustJoin(t, g, "b")
	mustPause(t, g)

	if err := g.Restore(snap); !errors.Is(err, impl.ErrLaneMissing) {
		t.Fatalf("Restore with an extra current lane error = %v, want ErrLaneMissing", err)
	}
	mustStats(t, g, impl.Stats{Channels: 2, Origin: 2, Paused: true})
	mustResidue(t, g, "a", 2)
	if got := g.Emitted("a"); got != 0 {
		t.Fatalf("Emitted(a) after rejected Restore = %d, want 0", got)
	}

	other := cloneSnapshot(snap)
	other.Lanes[0].StreamID = "ghost"
	if err := g.Restore(other); !errors.Is(err, impl.ErrLaneMissing) {
		t.Fatalf("Restore with an unknown snapshot lane error = %v, want ErrLaneMissing", err)
	}
	mustStats(t, g, impl.Stats{Channels: 2, Origin: 2, Paused: true})
}

func TestRestoreRejectsEmittedRegression(t *testing.T) {
	g := newGroup(t, 2, 0)
	mustJoin(t, g, "a")
	mustJoin(t, g, "b")
	mustAdvance(t, g, 4)
	mustPause(t, g)
	snap := mustCapture(t, g)

	bad := cloneSnapshot(snap)
	bad.Lanes[0].Emitted = 1
	if err := g.Restore(bad); !errors.Is(err, impl.ErrEmittedRegression) {
		t.Fatalf("Restore with a lower emitted count error = %v, want ErrEmittedRegression", err)
	}
	mustStats(t, g, impl.Stats{Channels: 2, Origin: 4, Paused: true})
	mustResidue(t, g, "a", 0)
	if got := g.Emitted("a"); got != 2 {
		t.Fatalf("Emitted(a) after rejected Restore = %d, want 2", got)
	}

	if err := g.Restore(snap); err != nil {
		t.Fatalf("Restore of the captured snapshot failed: %v", err)
	}
	mustStats(t, g, impl.Stats{Channels: 2, Origin: 4, Paused: true, Restores: 1})
}

func TestRestoreAppliesSnapshotAndOutputsContinue(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 5)
	mustResidue(t, g, "a", 1)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) before capture = %d, want 1", got)
	}

	mustPause(t, g)
	snap := mustCapture(t, g)
	if err := g.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 5, Paused: true, Restores: 1})
	mustResidue(t, g, "a", 1)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) after Restore = %d, want 1", got)
	}

	if err := g.Advance(2); err == nil {
		t.Fatal("Advance right after Restore returned nil, want an error")
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 5, Paused: true, Restores: 1})

	mustResume(t, g)
	mustAdvance(t, g, 3)
	mustResidue(t, g, "a", 0)
	if got := g.Emitted("a"); got != 2 {
		t.Fatalf("Emitted(a) after continuing = %d, want 2", got)
	}
	if got := g.Origin(); got != 8 {
		t.Fatalf("Origin() after continuing = %d, want 8", got)
	}
}

func TestRestoreCorrectsResidueAndRejectsDifferentSnapshot(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustAdvance(t, g, 5)
	mustPause(t, g)
	snap := mustCapture(t, g)
	snap.Lanes[0].Residue = 3

	if err := g.Restore(snap); err != nil {
		t.Fatalf("Restore with a corrected residue failed: %v", err)
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 5, Paused: true, Restores: 1, Corrections: 1})
	mustResidue(t, g, "a", 3)
	if got := g.Emitted("a"); got != 1 {
		t.Fatalf("Emitted(a) after Restore = %d, want 1", got)
	}

	other := cloneSnapshot(snap)
	other.Lanes[0].Residue = 2
	if err := g.Restore(other); !errors.Is(err, impl.ErrRestoreConflict) {
		t.Fatalf("Restore of a different snapshot error = %v, want ErrRestoreConflict", err)
	}
	mustStats(t, g, impl.Stats{Channels: 1, Origin: 5, Paused: true, Restores: 1, Corrections: 1})
	mustResidue(t, g, "a", 3)
}

func TestConcurrentAdvanceKeepsOriginAndEmittedConsistent(t *testing.T) {
	g := newGroup(t, 4, 0)
	mustJoin(t, g, "a")
	mustJoin(t, g, "b")

	const advances = 8
	const frames = 5
	const readers = 4
	const loops = 50

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < advances; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := g.Advance(frames); err != nil {
				t.Errorf("concurrent Advance(%d) failed: %v", frames, err)
			}
		}()
	}
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				before := g.Origin()
				residue, ok := g.Residue("a")
				emitted := g.Emitted("a")
				after := g.Origin()
				if !ok {
					t.Errorf("Residue(a) reports no such lane")
					return
				}
				if before != after {
					continue
				}
				if residue < 0 || residue >= 4 {
					t.Errorf("observed residue %d outside [0, 4)", residue)
				}
				if emitted*4+residue != before {
					t.Errorf("observed emitted %d with residue %d at origin %d", emitted, residue, before)
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	wantOrigin := advances * frames
	mustStats(t, g, impl.Stats{Channels: 2, Origin: wantOrigin})
	if got := g.Origin(); got != wantOrigin {
		t.Fatalf("Origin() = %d, want %d", got, wantOrigin)
	}
	mustResidue(t, g, "a", 0)
	mustResidue(t, g, "b", 0)
	if got := g.Emitted("a"); got != wantOrigin/4 {
		t.Fatalf("Emitted(a) = %d, want %d", got, wantOrigin/4)
	}
	if got := g.Emitted("b"); got != wantOrigin/4 {
		t.Fatalf("Emitted(b) = %d, want %d", got, wantOrigin/4)
	}
}
