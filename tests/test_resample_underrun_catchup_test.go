package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-av-19"
)

func newGroup(t *testing.T, limit, minLimit, maxLimit int) *impl.ResampleUnderrunCatchup {
	t.Helper()
	r := impl.NewResampleUnderrunCatchup(impl.CatchupConfig{
		Limit:    limit,
		MinLimit: minLimit,
		MaxLimit: maxLimit,
	})
	if r == nil {
		t.Fatal("NewResampleUnderrunCatchup returned nil")
	}
	return r
}

func mustJoin(t *testing.T, r *impl.ResampleUnderrunCatchup, streamID string) {
	t.Helper()
	if err := r.Join(streamID); err != nil {
		t.Fatalf("Join(%q) failed: %v", streamID, err)
	}
}

func mustMark(t *testing.T, r *impl.ResampleUnderrunCatchup, streamID string, missing int) {
	t.Helper()
	if err := r.MarkUnderrun(streamID, missing); err != nil {
		t.Fatalf("MarkUnderrun(%q, %d) failed: %v", streamID, missing, err)
	}
}

func mustAdvance(t *testing.T, r *impl.ResampleUnderrunCatchup, frames int) []impl.LaneTick {
	t.Helper()
	ticks, err := r.Advance(frames)
	if err != nil {
		t.Fatalf("Advance(%d) failed: %v", frames, err)
	}
	return ticks
}

func mustState(t *testing.T, r *impl.ResampleUnderrunCatchup, streamID string) impl.LaneState {
	t.Helper()
	state, err := r.State(streamID)
	if err != nil {
		t.Fatalf("State(%q) failed: %v", streamID, err)
	}
	return state
}

func tickOf(t *testing.T, ticks []impl.LaneTick, streamID string) impl.LaneTick {
	t.Helper()
	for _, tick := range ticks {
		if tick.StreamID == streamID {
			return tick
		}
	}
	t.Fatalf("no tick for stream %q in %+v", streamID, ticks)
	return impl.LaneTick{}
}

func TestJoinRegistersLaneAndRepeatIsIdempotent(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "main")
	mustJoin(t, r, "guest")

	state := mustState(t, r, "main")
	if state.StreamID != "main" || state.Phase != impl.PhaseNormal || state.Debt != 0 ||
		state.Emitted != 0 || state.Caught != 0 || state.Marked {
		t.Fatalf("State(main) = %+v, want a fresh normal lane", state)
	}

	mustMark(t, r, "main", 9)
	if got := r.Debt("main"); got != 9 {
		t.Fatalf("Debt(main) = %d, want 9", got)
	}
	if err := r.Join("main"); err != nil {
		t.Fatalf("repeated Join(main) error = %v, want nil", err)
	}
	state = mustState(t, r, "main")
	if state.Debt != 9 || state.Phase != impl.PhaseUnderrun || !state.Marked {
		t.Fatalf("State(main) after repeated Join = %+v, want the underrun lane with debt 9", state)
	}

	stats := r.Stats()
	if stats.Streams != 2 || stats.Underrun != 1 || stats.Normal != 1 ||
		stats.TotalDebt != 9 || stats.Missing != 9 {
		t.Fatalf("Stats() = %+v, want 2 streams with one underrun lane owing 9", stats)
	}
}

func TestMarkUnderrunAccumulatesDebt(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")

	mustMark(t, r, "cam", 7)
	mustMark(t, r, "cam", 5)
	if got := r.Debt("cam"); got != 12 {
		t.Fatalf("Debt(cam) = %d, want 12 after two marks", got)
	}

	state := mustState(t, r, "cam")
	if state.Debt != 12 || state.Phase != impl.PhaseUnderrun || !state.Marked {
		t.Fatalf("State(cam) = %+v, want an underrun lane with debt 12", state)
	}
	if state.Emitted != 0 || state.Caught != 0 {
		t.Fatalf("State(cam) = %+v, want no emitted or caught samples yet", state)
	}

	stats := r.Stats()
	if stats.Missing != 12 || stats.TotalDebt != 12 || stats.Caught != 0 || stats.Catchups != 0 {
		t.Fatalf("Stats() = %+v, want a single debt of 12 and no catch-up", stats)
	}
}

func TestMarkUnderrunRejectsNegativeAndUnknown(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")
	mustMark(t, r, "cam", 6)

	if err := r.MarkUnderrun("cam", -1); !errors.Is(err, impl.ErrDebtMismatch) {
		t.Fatalf("MarkUnderrun(cam, -1) error = %v, want ErrDebtMismatch", err)
	}
	if got := r.Debt("cam"); got != 6 {
		t.Fatalf("Debt(cam) after a rejected mark = %d, want 6", got)
	}
	state := mustState(t, r, "cam")
	if state.Debt != 6 || state.Phase != impl.PhaseUnderrun {
		t.Fatalf("State(cam) after a rejected mark = %+v, want the unchanged underrun lane", state)
	}

	if err := r.MarkUnderrun("ghost", 3); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("MarkUnderrun(ghost, 3) error = %v, want ErrStreamNotFound", err)
	}
	if _, err := r.State("ghost"); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("State(ghost) error = %v, want ErrStreamNotFound", err)
	}
	if _, err := r.Catchup("ghost", 1); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("Catchup(ghost, 1) error = %v, want ErrStreamNotFound", err)
	}
	if got := r.Debt("ghost"); got != 0 {
		t.Fatalf("Debt(ghost) = %d, want 0", got)
	}

	stats := r.Stats()
	if stats.Streams != 1 || stats.Missing != 6 || stats.TotalDebt != 6 {
		t.Fatalf("Stats() after rejected operations = %+v, want one lane owing 6", stats)
	}
}

func TestAdvanceKeepsGroupOriginWhileOneLaneIsUnderrun(t *testing.T) {
	r := newGroup(t, 64, 1, 128)
	mustJoin(t, r, "left")
	mustJoin(t, r, "right")

	first := mustAdvance(t, r, 10)
	if got := tickOf(t, first, "left").Emitted; got != 10 {
		t.Fatalf("left emitted at first advance = %d, want 10", got)
	}
	if got := tickOf(t, first, "right").Emitted; got != 10 {
		t.Fatalf("right emitted at first advance = %d, want 10", got)
	}
	if got := tickOf(t, first, "right").Origin; got != 10 {
		t.Fatalf("group origin after first advance = %d, want 10", got)
	}

	mustMark(t, r, "left", 6)
	ticks := mustAdvance(t, r, 8)
	left := tickOf(t, ticks, "left")
	right := tickOf(t, ticks, "right")
	if left.Emitted != 0 || left.Debt != 6 || left.Origin != 18 || left.Phase != impl.PhaseUnderrun {
		t.Fatalf("left tick = %+v, want no output, debt 6 and origin 18 while underrun", left)
	}
	if right.Emitted != 8 || right.Debt != 0 || right.Origin != 18 || right.Phase != impl.PhaseNormal {
		t.Fatalf("right tick = %+v, want a full 8 samples at origin 18", right)
	}

	if got := mustState(t, r, "left").Emitted; got != 10 {
		t.Fatalf("Emitted(left) = %d, want 10", got)
	}
	if got := mustState(t, r, "right").Emitted; got != 18 {
		t.Fatalf("Emitted(right) = %d, want 18", got)
	}

	stats := r.Stats()
	if stats.Origin != 18 || stats.TotalDebt != 6 || stats.Streams != 2 {
		t.Fatalf("Stats() = %+v, want origin 18 with one lane owing 6", stats)
	}
}

func TestAdvanceRejectsNegativeFrames(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")
	mustAdvance(t, r, 5)

	if _, err := r.Advance(-1); !errors.Is(err, impl.ErrInvalidAdvance) {
		t.Fatalf("Advance(-1) error = %v, want ErrInvalidAdvance", err)
	}
	if _, err := r.Advance(-100); !errors.Is(err, impl.ErrInvalidAdvance) {
		t.Fatalf("Advance(-100) error = %v, want ErrInvalidAdvance", err)
	}
	if got := r.Stats().Origin; got != 5 {
		t.Fatalf("group origin after rejected advances = %d, want 5", got)
	}
	if got := mustState(t, r, "cam").Emitted; got != 5 {
		t.Fatalf("Emitted(cam) after rejected advances = %d, want 5", got)
	}

	ticks := mustAdvance(t, r, 3)
	if got := tickOf(t, ticks, "cam").Origin; got != 8 {
		t.Fatalf("group origin after a valid advance = %d, want 8", got)
	}
}

func TestCatchupRejectsRequestAboveLimit(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")
	mustMark(t, r, "cam", 20)
	mustMark(t, r, "cam", 20)
	if got := r.Debt("cam"); got != 40 {
		t.Fatalf("Debt(cam) = %d, want 40", got)
	}

	n, err := r.Catchup("cam", 33)
	if !errors.Is(err, impl.ErrCatchupOverLimit) {
		t.Fatalf("Catchup(cam, 33) error = %v, want ErrCatchupOverLimit", err)
	}
	if n != 0 {
		t.Fatalf("Catchup(cam, 33) = %d, want no samples", n)
	}
	if got := r.Debt("cam"); got != 40 {
		t.Fatalf("Debt(cam) after an over-limit request = %d, want 40", got)
	}

	state := mustState(t, r, "cam")
	if state.Emitted != 0 || state.Caught != 0 || state.Debt != 40 || state.Phase != impl.PhaseUnderrun {
		t.Fatalf("State(cam) after an over-limit request = %+v, want the untouched underrun lane", state)
	}
	stats := r.Stats()
	if stats.Caught != 0 || stats.Catchups != 0 || stats.TotalDebt != 40 {
		t.Fatalf("Stats() after an over-limit request = %+v, want no catch-up recorded", stats)
	}
}

func TestCatchupAtLimitClearsDebt(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")
	mustMark(t, r, "cam", 32)

	n, err := r.Catchup("cam", 32)
	if err != nil {
		t.Fatalf("Catchup(cam, 32) failed: %v", err)
	}
	if n != 32 {
		t.Fatalf("Catchup(cam, 32) = %d, want 32", n)
	}

	state := mustState(t, r, "cam")
	if state.Debt != 0 || state.Phase != impl.PhaseNormal || state.Marked ||
		state.Emitted != 32 || state.Caught != 32 {
		t.Fatalf("State(cam) after a limit-sized catch-up = %+v, want a normal lane with 32 caught samples", state)
	}
	if got := r.Debt("cam"); got != 0 {
		t.Fatalf("Debt(cam) = %d, want 0", got)
	}

	stats := r.Stats()
	if stats.TotalDebt != 0 || stats.Caught != 32 || stats.Catchups != 1 ||
		stats.Normal != 1 || stats.Underrun != 0 {
		t.Fatalf("Stats() = %+v, want a cleared debt and one catch-up call", stats)
	}
}

func TestCatchupConsumesOnlyTheLaneOwnDebt(t *testing.T) {
	r := newGroup(t, 64, 1, 128)
	mustJoin(t, r, "low")
	mustJoin(t, r, "high")
	mustAdvance(t, r, 12)
	mustMark(t, r, "low", 20)
	mustAdvance(t, r, 5)

	before := r.Stats()
	if before.Origin != 17 || before.TotalDebt != 20 {
		t.Fatalf("Stats() before catch-up = %+v, want origin 17 and debt 20", before)
	}
	highBefore := mustState(t, r, "high")

	n, err := r.Catchup("low", 20)
	if err != nil {
		t.Fatalf("Catchup(low, 20) failed: %v", err)
	}
	if n != 20 {
		t.Fatalf("Catchup(low, 20) = %d, want 20", n)
	}

	after := r.Stats()
	if after.Origin != before.Origin {
		t.Fatalf("group origin changed from %d to %d during catch-up", before.Origin, after.Origin)
	}
	if got := mustState(t, r, "high"); got != highBefore {
		t.Fatalf("State(high) changed from %+v to %+v during another lane's catch-up", highBefore, got)
	}

	low := mustState(t, r, "low")
	if low.Debt != 0 || low.Phase != impl.PhaseNormal || low.Emitted != 32 || low.Caught != 20 {
		t.Fatalf("State(low) = %+v, want a normal lane with 20 caught samples", low)
	}
	if after.TotalDebt != 0 || after.Caught != 20 || after.Catchups != 1 || after.Normal != 2 {
		t.Fatalf("Stats() after catch-up = %+v, want a cleared debt and one catch-up call", after)
	}
}

func TestCatchupAfterDebtClearedReportsNotUnderrun(t *testing.T) {
	r := newGroup(t, 16, 1, 32)
	mustJoin(t, r, "cam")
	mustMark(t, r, "cam", 8)
	if n, err := r.Catchup("cam", 8); err != nil || n != 8 {
		t.Fatalf("Catchup(cam, 8) = (%d, %v), want (8, nil)", n, err)
	}

	if n, err := r.Catchup("cam", 1); !errors.Is(err, impl.ErrNotUnderrun) || n != 0 {
		t.Fatalf("Catchup(cam, 1) after debt cleared = (%d, %v), want (0, ErrNotUnderrun)", n, err)
	}
	if n, err := r.Catchup("cam", 0); !errors.Is(err, impl.ErrNotUnderrun) || n != 0 {
		t.Fatalf("Catchup(cam, 0) after debt cleared = (%d, %v), want (0, ErrNotUnderrun)", n, err)
	}

	state := mustState(t, r, "cam")
	if state.Debt != 0 || state.Phase != impl.PhaseNormal || state.Emitted != 8 {
		t.Fatalf("State(cam) = %+v, want a normal lane with 8 emitted samples", state)
	}
	if stats := r.Stats(); stats.Catchups != 1 || stats.Caught != 8 {
		t.Fatalf("Stats() = %+v, want exactly one catch-up call", stats)
	}
}

func TestCatchupRejectsRequestBeyondDebt(t *testing.T) {
	r := newGroup(t, 64, 1, 128)
	mustJoin(t, r, "cam")
	mustMark(t, r, "cam", 40)

	if n, err := r.Catchup("cam", 41); !errors.Is(err, impl.ErrDebtMismatch) || n != 0 {
		t.Fatalf("Catchup(cam, 41) = (%d, %v), want (0, ErrDebtMismatch)", n, err)
	}
	if n, err := r.Catchup("cam", -1); !errors.Is(err, impl.ErrDebtMismatch) || n != 0 {
		t.Fatalf("Catchup(cam, -1) = (%d, %v), want (0, ErrDebtMismatch)", n, err)
	}
	if got := r.Debt("cam"); got != 40 {
		t.Fatalf("Debt(cam) after rejected requests = %d, want 40", got)
	}

	state := mustState(t, r, "cam")
	if state.Emitted != 0 || state.Caught != 0 || state.Debt != 40 || state.Phase != impl.PhaseUnderrun {
		t.Fatalf("State(cam) after rejected requests = %+v, want the untouched underrun lane", state)
	}
	if stats := r.Stats(); stats.Catchups != 0 || stats.Caught != 0 || stats.TotalDebt != 40 {
		t.Fatalf("Stats() after rejected requests = %+v, want no catch-up recorded", stats)
	}
}

func TestCatchupOnLaneWithoutDebtReportsNotUnderrun(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")
	mustAdvance(t, r, 3)

	if n, err := r.Catchup("cam", 1); !errors.Is(err, impl.ErrNotUnderrun) || n != 0 {
		t.Fatalf("Catchup(cam, 1) on a normal lane = (%d, %v), want (0, ErrNotUnderrun)", n, err)
	}

	mustMark(t, r, "cam", 0)
	if got := r.Debt("cam"); got != 0 {
		t.Fatalf("Debt(cam) after a zero mark = %d, want 0", got)
	}
	state := mustState(t, r, "cam")
	if state.Debt != 0 || state.Phase != impl.PhaseNormal {
		t.Fatalf("State(cam) after a zero mark = %+v, want a normal lane", state)
	}
	if n, err := r.Catchup("cam", 1); !errors.Is(err, impl.ErrNotUnderrun) || n != 0 {
		t.Fatalf("Catchup(cam, 1) after a zero mark = (%d, %v), want (0, ErrNotUnderrun)", n, err)
	}

	if stats := r.Stats(); stats.Catchups != 0 || stats.Caught != 0 || stats.Missing != 0 {
		t.Fatalf("Stats() = %+v, want no catch-up and no missing samples", stats)
	}
}

func TestSetLimitValidatesIntervalAndKeepsDebt(t *testing.T) {
	r := newGroup(t, 32, 4, 64)
	mustJoin(t, r, "cam")
	mustMark(t, r, "cam", 40)

	for _, n := range []int{3, 65, 0, -1} {
		if err := r.SetLimit(n); !errors.Is(err, impl.ErrInvalidLimit) {
			t.Fatalf("SetLimit(%d) error = %v, want ErrInvalidLimit", n, err)
		}
	}
	if got := r.Limit(); got != 32 {
		t.Fatalf("Limit() after rejected values = %d, want 32", got)
	}
	if got := r.Debt("cam"); got != 40 {
		t.Fatalf("Debt(cam) after rejected values = %d, want 40", got)
	}

	if err := r.SetLimit(16); err != nil {
		t.Fatalf("SetLimit(16) failed: %v", err)
	}
	if got := r.Limit(); got != 16 {
		t.Fatalf("Limit() = %d, want 16", got)
	}
	if got := r.Debt("cam"); got != 40 {
		t.Fatalf("Debt(cam) after lowering the limit = %d, want 40", got)
	}

	if n, err := r.Catchup("cam", 17); !errors.Is(err, impl.ErrCatchupOverLimit) || n != 0 {
		t.Fatalf("Catchup(cam, 17) under the lowered limit = (%d, %v), want (0, ErrCatchupOverLimit)", n, err)
	}
	if got := r.Debt("cam"); got != 40 {
		t.Fatalf("Debt(cam) after the over-limit request = %d, want 40", got)
	}
}

func TestLeaveRemovesLaneAndRejoinStartsFresh(t *testing.T) {
	r := newGroup(t, 32, 1, 64)
	mustJoin(t, r, "cam")
	mustJoin(t, r, "aux")
	mustAdvance(t, r, 4)
	mustMark(t, r, "cam", 9)
	mustAdvance(t, r, 2)

	if err := r.Leave("cam"); err != nil {
		t.Fatalf("Leave(cam) failed: %v", err)
	}
	if _, err := r.State("cam"); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("State(cam) after Leave error = %v, want ErrStreamNotFound", err)
	}
	if got := r.Debt("cam"); got != 0 {
		t.Fatalf("Debt(cam) after Leave = %d, want 0", got)
	}
	if err := r.Leave("cam"); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("second Leave(cam) error = %v, want ErrStreamNotFound", err)
	}

	stats := r.Stats()
	if stats.Streams != 1 || stats.TotalDebt != 0 || stats.Missing != 9 {
		t.Fatalf("Stats() after Leave = %+v, want one remaining lane and the recorded 9 missing samples", stats)
	}
	if got := mustState(t, r, "aux").Emitted; got != 6 {
		t.Fatalf("Emitted(aux) after Leave(cam) = %d, want 6", got)
	}

	mustJoin(t, r, "cam")
	fresh := mustState(t, r, "cam")
	if fresh.Phase != impl.PhaseNormal || fresh.Debt != 0 || fresh.Emitted != 0 ||
		fresh.Caught != 0 || fresh.Marked {
		t.Fatalf("State(cam) after rejoining = %+v, want a fresh normal lane", fresh)
	}
	mustAdvance(t, r, 3)
	if got := mustState(t, r, "cam").Emitted; got != 3 {
		t.Fatalf("Emitted(cam) after rejoining = %d, want 3", got)
	}
	if got := mustState(t, r, "aux").Emitted; got != 9 {
		t.Fatalf("Emitted(aux) = %d, want 9", got)
	}
}

func TestSnapshotRestoreKeepsMarksDebtAndOrigin(t *testing.T) {
	r := newGroup(t, 32, 4, 64)
	mustJoin(t, r, "a")
	mustJoin(t, r, "b")
	mustAdvance(t, r, 10)
	mustMark(t, r, "a", 12)
	mustAdvance(t, r, 6)
	mustMark(t, r, "b", 4)

	wantStats := r.Stats()
	wantA := mustState(t, r, "a")
	wantB := mustState(t, r, "b")
	data, err := r.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot() failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot() returned an empty payload")
	}

	other := newGroup(t, 8, 1, 16)
	mustJoin(t, other, "x")
	mustAdvance(t, other, 99)
	mustMark(t, other, "x", 50)
	if err := other.SetLimit(16); err != nil {
		t.Fatalf("SetLimit(16) failed: %v", err)
	}

	if err := other.Restore([]byte("{not-json")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	if err := other.Restore(nil); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore(nil) error = %v, want ErrInvalidSnapshot", err)
	}
	if err := other.Restore([]byte("null")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore(null) error = %v, want ErrInvalidSnapshot", err)
	}
	if got := other.Stats().Origin; got != 99 {
		t.Fatalf("group origin after rejected restores = %d, want 99", got)
	}
	if got := other.Debt("x"); got != 50 {
		t.Fatalf("Debt(x) after rejected restores = %d, want 50", got)
	}

	if err := other.Restore(data); err != nil {
		t.Fatalf("Restore() failed: %v", err)
	}
	if got := other.Stats(); got != wantStats {
		t.Fatalf("Stats() after Restore = %+v, want %+v", got, wantStats)
	}
	if got := mustState(t, other, "a"); got != wantA {
		t.Fatalf("State(a) after Restore = %+v, want %+v", got, wantA)
	}
	if got := mustState(t, other, "b"); got != wantB {
		t.Fatalf("State(b) after Restore = %+v, want %+v", got, wantB)
	}
	if got := other.Limit(); got != 32 {
		t.Fatalf("Limit() after Restore = %d, want 32", got)
	}

	if n, err := r.Catchup("a", 12); err != nil || n != 12 {
		t.Fatalf("Catchup(a, 12) on the source = (%d, %v), want (12, nil)", n, err)
	}
	if n, err := other.Catchup("a", 12); err != nil || n != 12 {
		t.Fatalf("Catchup(a, 12) on the restored group = (%d, %v), want (12, nil)", n, err)
	}
	mustAdvance(t, r, 5)
	mustAdvance(t, other, 5)
	if n, err := r.Catchup("b", 4); err != nil || n != 4 {
		t.Fatalf("Catchup(b, 4) on the source = (%d, %v), want (4, nil)", n, err)
	}
	if n, err := other.Catchup("b", 4); err != nil || n != 4 {
		t.Fatalf("Catchup(b, 4) on the restored group = (%d, %v), want (4, nil)", n, err)
	}
	if got := other.Stats(); got != r.Stats() {
		t.Fatalf("Stats() after continuing = %+v, want %+v", got, r.Stats())
	}
	if got := mustState(t, other, "a"); got != mustState(t, r, "a") {
		t.Fatalf("State(a) after continuing = %+v, want %+v", got, mustState(t, r, "a"))
	}
	if got := mustState(t, other, "b"); got != mustState(t, r, "b") {
		t.Fatalf("State(b) after continuing = %+v, want %+v", got, mustState(t, r, "b"))
	}
}

func TestConcurrentAdvanceKeepsOriginAndLaneCounts(t *testing.T) {
	r := newGroup(t, 64, 1, 128)
	ids := []string{"a", "b", "c", "d"}
	for _, id := range ids {
		mustJoin(t, r, id)
	}

	const advances = 4
	const frames = 10
	const readers = 4
	const loops = 50

	type observation struct {
		phase   string
		debt    int
		emitted int
	}
	start := make(chan struct{})
	observations := make(chan observation, readers*loops)
	var wg sync.WaitGroup

	for i := 0; i < advances; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, err := r.Advance(frames); err != nil {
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
				state, err := r.State(ids[j%len(ids)])
				if err != nil {
					t.Errorf("concurrent State failed: %v", err)
					return
				}
				observations <- observation{phase: state.Phase, debt: state.Debt, emitted: state.Emitted}
			}
		}()
	}

	close(start)
	wg.Wait()
	close(observations)

	for obs := range observations {
		if obs.phase != impl.PhaseNormal || obs.debt != 0 {
			t.Fatalf("observed lane mid-advance = %+v, want a normal lane with no debt", obs)
		}
		if obs.emitted < 0 || obs.emitted > advances*frames {
			t.Fatalf("observed emitted %d outside [0, %d]", obs.emitted, advances*frames)
		}
	}

	stats := r.Stats()
	if stats.Origin != advances*frames || stats.Streams != len(ids) || stats.Normal != len(ids) {
		t.Fatalf("Stats() = %+v, want origin %d and %d normal lanes", stats, advances*frames, len(ids))
	}
	for _, id := range ids {
		if got := mustState(t, r, id).Emitted; got != advances*frames {
			t.Fatalf("Emitted(%s) = %d, want %d", id, got, advances*frames)
		}
	}
}
