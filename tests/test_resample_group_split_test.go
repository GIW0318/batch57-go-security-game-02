package task

import (
	"errors"
	"reflect"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-av-18"
)

func newSplit(t *testing.T, maxGroups int) *impl.ResampleGroupSplit {
	t.Helper()
	r := impl.NewResampleGroupSplit(impl.Config{MaxGroups: maxGroups})
	if r == nil {
		t.Fatal("NewResampleGroupSplit returned nil")
	}
	return r
}

func mustLock(t *testing.T, r *impl.ResampleGroupSplit, inRate, outRate int) int {
	t.Helper()
	id, err := r.Lock(inRate, outRate)
	if err != nil {
		t.Fatalf("Lock(%d, %d) failed: %v", inRate, outRate, err)
	}
	return id
}

func mustJoin(t *testing.T, r *impl.ResampleGroupSplit, groupID int, streamID string) {
	t.Helper()
	if err := r.Join(groupID, streamID); err != nil {
		t.Fatalf("Join(%d, %q) failed: %v", groupID, streamID, err)
	}
}

func mustSplit(t *testing.T, r *impl.ResampleGroupSplit, streamID string, newInRate int) int {
	t.Helper()
	id, err := r.Split(streamID, newInRate)
	if err != nil {
		t.Fatalf("Split(%q, %d) failed: %v", streamID, newInRate, err)
	}
	return id
}

func groupStat(t *testing.T, r *impl.ResampleGroupSplit, groupID int) impl.GroupGeneration {
	t.Helper()
	for _, g := range r.Stats().Generations {
		if g.ID == groupID {
			return g
		}
	}
	t.Fatalf("group %d is missing from Stats().Generations", groupID)
	return impl.GroupGeneration{}
}

func TestLockCreatesGroupAndReusesEquivalentRatio(t *testing.T) {
	r := newSplit(t, 4)
	first := mustLock(t, r, 44100, 48000)
	if first <= 0 {
		t.Fatalf("Lock(44100, 48000) returned group %d, want a positive number", first)
	}
	again := mustLock(t, r, 88200, 96000)
	if again != first {
		t.Fatalf("Lock(88200, 96000) returned group %d, want the reused group %d", again, first)
	}
	st := r.Stats()
	if st.Groups != 1 {
		t.Fatalf("Stats().Groups = %d after two equivalent locks, want 1", st.Groups)
	}
	if _, err := r.Lock(0, 48000); !errors.Is(err, impl.ErrInvalidRate) {
		t.Fatalf("Lock(0, 48000) error = %v, want ErrInvalidRate", err)
	}
	if _, err := r.Lock(44100, -1); !errors.Is(err, impl.ErrInvalidRate) {
		t.Fatalf("Lock(44100, -1) error = %v, want ErrInvalidRate", err)
	}
	if got := r.Stats().Groups; got != 1 {
		t.Fatalf("Stats().Groups = %d after rejected locks, want 1", got)
	}
}

func TestJoinAndLeaveOwnership(t *testing.T) {
	r := newSplit(t, 4)
	g := mustLock(t, r, 44100, 48000)
	mustJoin(t, r, g, "s1")
	mustJoin(t, r, g, "s2")
	if got, ok := r.GroupOf("s1"); !ok || got != g {
		t.Fatalf("GroupOf(s1) = (%d, %v), want (%d, true)", got, ok, g)
	}
	mustJoin(t, r, g, "s1")
	if got := groupStat(t, r, g).Members; got != 2 {
		t.Fatalf("group %d members = %d after joining s1 twice, want 2", g, got)
	}
	if err := r.Leave(g, "s1"); err != nil {
		t.Fatalf("Leave(%d, s1) failed: %v", g, err)
	}
	if _, ok := r.GroupOf("s1"); ok {
		t.Fatal("GroupOf(s1) still reports an owner after Leave")
	}
	if err := r.Leave(g, "s1"); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("Leaving s1 twice error = %v, want ErrStreamNotFound", err)
	}
	if err := r.Leave(999, "s2"); !errors.Is(err, impl.ErrGroupNotFound) {
		t.Fatalf("Leave on unknown group error = %v, want ErrGroupNotFound", err)
	}
	if got := groupStat(t, r, g).Members; got != 1 {
		t.Fatalf("group %d members = %d after leaving s1, want 1", got, g)
	}
}

func TestSplitMovesMemberToFreshGroup(t *testing.T) {
	r := newSplit(t, 6)
	old := mustLock(t, r, 44100, 48000)
	for _, s := range []string{"s1", "s2", "s3"} {
		mustJoin(t, r, old, s)
	}
	fresh := mustSplit(t, r, "s1", 48000)
	if fresh == old {
		t.Fatalf("Split reused group %d for the changed rate, want a fresh group", old)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != fresh {
		t.Fatalf("GroupOf(s1) = (%d, %v), want (%d, true)", got, ok, fresh)
	}
	if got, ok := r.GroupOf("s2"); !ok || got != old {
		t.Fatalf("GroupOf(s2) = (%d, %v), want (%d, true)", got, ok, old)
	}
	if got := groupStat(t, r, old).Members; got != 2 {
		t.Fatalf("old group members = %d after split, want 2", got)
	}
	fg := groupStat(t, r, fresh)
	if fg.InRate != 48000 || fg.OutRate != 48000 {
		t.Fatalf("fresh group rates = %d/%d, want 48000/48000", fg.InRate, fg.OutRate)
	}
	if og := groupStat(t, r, old); fg.Generation != og.Generation+1 {
		t.Fatalf("fresh generation = %d, want %d", fg.Generation, og.Generation+1)
	}
	st := r.Stats()
	if st.Groups != 2 || st.Splits != 1 || st.Members != 3 {
		t.Fatalf("Stats() = {Groups:%d Splits:%d Members:%d}, want {2 1 3}", st.Groups, st.Splits, st.Members)
	}
	if _, err := r.Split("s2", 0); !errors.Is(err, impl.ErrInvalidRate) {
		t.Fatalf("Split with zero rate error = %v, want ErrInvalidRate", err)
	}
}

func TestSplitKeepsOldGroupServingWithOwnOrigin(t *testing.T) {
	r := newSplit(t, 6)
	old := mustLock(t, r, 44100, 48000)
	for _, s := range []string{"s1", "s2", "s3"} {
		mustJoin(t, r, old, s)
	}
	oldOrigin := r.Origin(old)
	fresh := mustSplit(t, r, "s1", 48000)
	freshOrigin := r.Origin(fresh)
	if freshOrigin == oldOrigin {
		t.Fatalf("fresh group origin = %d, want an origin independent from the old group %d", freshOrigin, oldOrigin)
	}
	if err := r.Advance(old, 64); err != nil {
		t.Fatalf("Advance on the surviving old group failed: %v", err)
	}
	if err := r.Advance(fresh, 16); err != nil {
		t.Fatalf("Advance on the fresh group failed: %v", err)
	}
	if got := r.Origin(old); got != oldOrigin {
		t.Fatalf("old group origin moved to %d after advancing, want %d", got, oldOrigin)
	}
	if got := r.Origin(fresh); got != freshOrigin {
		t.Fatalf("fresh group origin moved to %d after advancing, want %d", got, freshOrigin)
	}
	if got := groupStat(t, r, old).Frames; got != 64 {
		t.Fatalf("old group frames = %d, want 64", got)
	}
	if got := groupStat(t, r, fresh).Frames; got != 16 {
		t.Fatalf("fresh group frames = %d, want 16", got)
	}
	if got := groupStat(t, r, old).Members; got != 2 {
		t.Fatalf("old group members = %d, want 2", got)
	}
}

func TestSplitRejectsUnchangedRateAndUnknownStream(t *testing.T) {
	r := newSplit(t, 4)
	g := mustLock(t, r, 44100, 48000)
	mustJoin(t, r, g, "s1")
	if _, err := r.Split("s1", 44100); !errors.Is(err, impl.ErrRateUnchanged) {
		t.Fatalf("Split without a rate change error = %v, want ErrRateUnchanged", err)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != g {
		t.Fatalf("GroupOf(s1) = (%d, %v) after rejected split, want (%d, true)", got, ok, g)
	}
	st := r.Stats()
	if st.Groups != 1 || st.Splits != 0 || st.Members != 1 {
		t.Fatalf("Stats() = {Groups:%d Splits:%d Members:%d} after rejected split, want {1 0 1}", st.Groups, st.Splits, st.Members)
	}
	if _, err := r.Split("ghost", 48000); !errors.Is(err, impl.ErrStreamNotFound) {
		t.Fatalf("Split on an unknown stream error = %v, want ErrStreamNotFound", err)
	}
}

func TestRepeatedSplitRejected(t *testing.T) {
	r := newSplit(t, 6)
	old := mustLock(t, r, 44100, 48000)
	for _, s := range []string{"s1", "s2", "s3"} {
		mustJoin(t, r, old, s)
	}
	fresh := mustSplit(t, r, "s1", 48000)
	if _, err := r.Split("s1", 96000); !errors.Is(err, impl.ErrAlreadySplit) {
		t.Fatalf("second Split of s1 error = %v, want ErrAlreadySplit", err)
	}
	st := r.Stats()
	if st.Groups != 2 || st.Splits != 1 {
		t.Fatalf("Stats() = {Groups:%d Splits:%d} after rejected split, want {2 1}", st.Groups, st.Splits)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != fresh {
		t.Fatalf("GroupOf(s1) = (%d, %v) after rejected split, want (%d, true)", got, ok, fresh)
	}
	if got := groupStat(t, r, old).Members; got != 2 {
		t.Fatalf("old group members = %d, want 2", got)
	}
	if got := groupStat(t, r, fresh).Members; got != 1 {
		t.Fatalf("fresh group members = %d, want 1", got)
	}
}

func TestCrossGroupWritesRejected(t *testing.T) {
	r := newSplit(t, 6)
	old := mustLock(t, r, 44100, 48000)
	for _, s := range []string{"s1", "s2", "s3"} {
		mustJoin(t, r, old, s)
	}
	fresh := mustSplit(t, r, "s1", 48000)
	if err := r.Join(old, "s1"); !errors.Is(err, impl.ErrCrossGroupWrite) {
		t.Fatalf("joining the already moved s1 back into the old group error = %v, want ErrCrossGroupWrite", err)
	}
	if err := r.Join(fresh, "s2"); !errors.Is(err, impl.ErrCrossGroupWrite) {
		t.Fatalf("joining s2 into the fresh group error = %v, want ErrCrossGroupWrite", err)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != fresh {
		t.Fatalf("GroupOf(s1) = (%d, %v), want (%d, true)", got, ok, fresh)
	}
	if got, ok := r.GroupOf("s2"); !ok || got != old {
		t.Fatalf("GroupOf(s2) = (%d, %v), want (%d, true)", got, ok, old)
	}
	if got := groupStat(t, r, old).Members; got != 2 {
		t.Fatalf("old group members = %d after rejected writes, want 2", got)
	}
	if got := groupStat(t, r, fresh).Members; got != 1 {
		t.Fatalf("fresh group members = %d after rejected writes, want 1", got)
	}
}

func TestLastMemberLeaveClosesGroup(t *testing.T) {
	r := newSplit(t, 4)
	g := mustLock(t, r, 44100, 48000)
	mustJoin(t, r, g, "s1")
	origin := r.Origin(g)
	if err := r.Leave(g, "s1"); err != nil {
		t.Fatalf("Leave(%d, s1) failed: %v", g, err)
	}
	if _, ok := r.GroupOf("s1"); ok {
		t.Fatal("GroupOf(s1) still reports an owner after the group was emptied")
	}
	if err := r.Advance(g, 8); !errors.Is(err, impl.ErrGroupClosed) {
		t.Fatalf("Advance on the closed group error = %v, want ErrGroupClosed", err)
	}
	if err := r.Join(g, "s9"); !errors.Is(err, impl.ErrGroupClosed) {
		t.Fatalf("Join on the closed group error = %v, want ErrGroupClosed", err)
	}
	if err := r.Leave(g, "s9"); !errors.Is(err, impl.ErrGroupClosed) {
		t.Fatalf("Leave on the closed group error = %v, want ErrGroupClosed", err)
	}
	if got := r.Origin(g); got != origin {
		t.Fatalf("closed group origin = %d, want %d", got, origin)
	}
	if got := groupStat(t, r, g).State; got != impl.GroupClosed {
		t.Fatalf("closed group state = %q, want %q", got, impl.GroupClosed)
	}
	st := r.Stats()
	if st.Groups != 0 || st.Closed != 1 {
		t.Fatalf("Stats() = {Groups:%d Closed:%d}, want {0 1}", st.Groups, st.Closed)
	}
}

func TestAdvanceIsMonotonicAndIdempotent(t *testing.T) {
	r := newSplit(t, 4)
	g := mustLock(t, r, 44100, 48000)
	mustJoin(t, r, g, "s1")
	origin := r.Origin(g)
	if err := r.Advance(g, 128); err != nil {
		t.Fatalf("Advance(%d, 128) failed: %v", g, err)
	}
	if got := groupStat(t, r, g).Frames; got != 128 {
		t.Fatalf("group frames = %d, want 128", got)
	}
	before := r.Stats()
	if err := r.Advance(g, 128); err != nil {
		t.Fatalf("repeated Advance(%d, 128) failed: %v", g, err)
	}
	after := r.Stats()
	if after.Advances != before.Advances {
		t.Fatalf("advance counter moved from %d to %d on a repeated advance", before.Advances, after.Advances)
	}
	if got := groupStat(t, r, g).Frames; got != 128 {
		t.Fatalf("group frames = %d after repeated advance, want 128", got)
	}
	if err := r.Advance(g, 320); err != nil {
		t.Fatalf("Advance(%d, 320) failed: %v", g, err)
	}
	if got := groupStat(t, r, g).Frames; got != 320 {
		t.Fatalf("group frames = %d after advancing to 320, want 320", got)
	}
	if got := r.Origin(g); got != origin {
		t.Fatalf("group origin = %d after advancing, want %d", got, origin)
	}
	if err := r.Advance(g, -1); !errors.Is(err, impl.ErrInvalidFrames) {
		t.Fatalf("negative advance error = %v, want ErrInvalidFrames", err)
	}
	if err := r.Advance(4242, 1); !errors.Is(err, impl.ErrGroupNotFound) {
		t.Fatalf("advance on an unknown group error = %v, want ErrGroupNotFound", err)
	}
}

func TestGroupAdvanceIndependent(t *testing.T) {
	r := newSplit(t, 4)
	a := mustLock(t, r, 44100, 48000)
	b := mustLock(t, r, 32000, 48000)
	if a == b {
		t.Fatalf("two different ratios share group %d", a)
	}
	mustJoin(t, r, a, "s1")
	mustJoin(t, r, b, "s2")
	for _, step := range []struct {
		id     int
		frames int
	}{{a, 128}, {b, 64}, {a, 256}} {
		if err := r.Advance(step.id, step.frames); err != nil {
			t.Fatalf("Advance(%d, %d) failed: %v", step.id, step.frames, err)
		}
	}
	if got := groupStat(t, r, a).Frames; got != 256 {
		t.Fatalf("group a frames = %d, want 256", got)
	}
	if got := groupStat(t, r, b).Frames; got != 64 {
		t.Fatalf("group b frames = %d, want 64", got)
	}
	if r.Origin(a) == r.Origin(b) {
		t.Fatalf("groups a and b share origin %d", r.Origin(a))
	}
	st := r.Stats()
	if st.Frames != 320 || st.Advances != 3 {
		t.Fatalf("Stats() = {Frames:%d Advances:%d}, want {320 3}", st.Frames, st.Advances)
	}
	for i := 1; i < len(st.Generations); i++ {
		if st.Generations[i-1].ID >= st.Generations[i].ID {
			t.Fatalf("Generations order = %d before %d, want ascending group numbers", st.Generations[i-1].ID, st.Generations[i].ID)
		}
	}
	for i := 1; i < len(st.Owners); i++ {
		if st.Owners[i-1].StreamID >= st.Owners[i].StreamID {
			t.Fatalf("Owners order = %q before %q, want ascending stream numbers", st.Owners[i-1].StreamID, st.Owners[i].StreamID)
		}
	}
}

func TestGroupLimitRejectsNewGroup(t *testing.T) {
	r := newSplit(t, 2)
	a := mustLock(t, r, 44100, 48000)
	b := mustLock(t, r, 32000, 48000)
	mustJoin(t, r, a, "s1")
	mustJoin(t, r, b, "s2")
	if _, err := r.Lock(48000, 48000); !errors.Is(err, impl.ErrGroupLimit) {
		t.Fatalf("Lock beyond the group limit error = %v, want ErrGroupLimit", err)
	}
	if got := r.Stats().Groups; got != 2 {
		t.Fatalf("Stats().Groups = %d after a rejected lock, want 2", got)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != a {
		t.Fatalf("GroupOf(s1) = (%d, %v), want (%d, true)", got, ok, a)
	}
	if got, ok := r.GroupOf("s2"); !ok || got != b {
		t.Fatalf("GroupOf(s2) = (%d, %v), want (%d, true)", got, ok, b)
	}
	if err := r.SetMaxGroups(3); err != nil {
		t.Fatalf("SetMaxGroups(3) failed: %v", err)
	}
	c := mustLock(t, r, 48000, 48000)
	if c == a || c == b {
		t.Fatalf("group after raising the limit = %d, want a number other than %d and %d", c, a, b)
	}
	if got := r.Stats().Groups; got != 3 {
		t.Fatalf("Stats().Groups = %d after raising the limit, want 3", got)
	}
}

func TestSetMaxGroupsAffectsOnlyFutureGroups(t *testing.T) {
	r := newSplit(t, 2)
	a := mustLock(t, r, 44100, 48000)
	b := mustLock(t, r, 32000, 48000)
	mustJoin(t, r, a, "s1")
	mustJoin(t, r, b, "s2")
	if err := r.SetMaxGroups(1); err != nil {
		t.Fatalf("SetMaxGroups(1) failed: %v", err)
	}
	if err := r.Advance(a, 32); err != nil {
		t.Fatalf("existing group a rejected an advance after lowering the limit: %v", err)
	}
	if err := r.Advance(b, 16); err != nil {
		t.Fatalf("existing group b rejected an advance after lowering the limit: %v", err)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != a {
		t.Fatalf("GroupOf(s1) = (%d, %v) after lowering the limit, want (%d, true)", got, ok, a)
	}
	if _, err := r.Lock(48000, 48000); !errors.Is(err, impl.ErrGroupLimit) {
		t.Fatalf("Lock after lowering the limit error = %v, want ErrGroupLimit", err)
	}
	if got := groupStat(t, r, a).State; got != impl.GroupLocked {
		t.Fatalf("group a state = %q after lowering the limit, want %q", got, impl.GroupLocked)
	}
	if got := groupStat(t, r, b).State; got != impl.GroupLocked {
		t.Fatalf("group b state = %q after lowering the limit, want %q", got, impl.GroupLocked)
	}
}

func TestSnapshotRestorePreservesGroups(t *testing.T) {
	r := newSplit(t, 8)
	a := mustLock(t, r, 44100, 48000)
	b := mustLock(t, r, 32000, 48000)
	for _, s := range []string{"s1", "s2", "s3"} {
		mustJoin(t, r, a, s)
	}
	mustJoin(t, r, b, "s4")
	fresh := mustSplit(t, r, "s1", 48000)
	if err := r.Advance(a, 200); err != nil {
		t.Fatalf("Advance(a, 200) failed: %v", err)
	}
	if err := r.Advance(b, 50); err != nil {
		t.Fatalf("Advance(b, 50) failed: %v", err)
	}
	if err := r.Advance(fresh, 10); err != nil {
		t.Fatalf("Advance(fresh, 10) failed: %v", err)
	}
	want := r.Stats()
	data, err := r.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned no bytes")
	}
	extra := mustLock(t, r, 96000, 48000)
	mustJoin(t, r, extra, "s9")
	if err := r.Advance(a, 900); err != nil {
		t.Fatalf("Advance during mutation failed: %v", err)
	}
	if err := r.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if got := r.Stats(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Stats() after restore = %+v, want %+v", got, want)
	}
	if got, ok := r.GroupOf("s1"); !ok || got != fresh {
		t.Fatalf("GroupOf(s1) = (%d, %v) after restore, want (%d, true)", got, ok, fresh)
	}
	if got, ok := r.GroupOf("s2"); !ok || got != a {
		t.Fatalf("GroupOf(s2) = (%d, %v) after restore, want (%d, true)", got, ok, a)
	}
	if _, err := r.Split("s1", 96000); !errors.Is(err, impl.ErrAlreadySplit) {
		t.Fatalf("Split after restore error = %v, want ErrAlreadySplit", err)
	}
	if got := r.Stats(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Stats() after a rejected split = %+v, want %+v", got, want)
	}
}

func TestInvalidSnapshotLeavesStateUnchanged(t *testing.T) {
	r := newSplit(t, 4)
	g := mustLock(t, r, 44100, 48000)
	mustJoin(t, r, g, "s1")
	if err := r.Advance(g, 64); err != nil {
		t.Fatalf("Advance(%d, 64) failed: %v", g, err)
	}
	before := r.Stats()
	bad := [][]byte{
		nil,
		{},
		[]byte("{"),
		[]byte(`{"version":1,"next_group_id":1,"groups":[{"id":1,"generation":1,"in_rate":0,"out_rate":48000}]}`),
	}
	for _, data := range bad {
		if err := r.Restore(data); !errors.Is(err, impl.ErrInvalidSnapshot) {
			t.Fatalf("Restore(%q) error = %v, want ErrInvalidSnapshot", data, err)
		}
		if got := r.Stats(); !reflect.DeepEqual(got, before) {
			t.Fatalf("state changed after Restore(%q): %+v, want %+v", data, got, before)
		}
	}
}

func TestConcurrentSplitHasSingleWinner(t *testing.T) {
	r := newSplit(t, 6)
	g := mustLock(t, r, 44100, 48000)
	for _, s := range []string{"s1", "s2", "s3"} {
		mustJoin(t, r, g, s)
	}
	const racers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	ids := make([]int, racers)
	errs := make([]error, racers)
	wg.Add(racers)
	for i := 0; i < racers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			ids[i], errs[i] = r.Split("s1", 48000)
		}(i)
	}
	close(start)
	wg.Wait()
	winner := -1
	for i := 0; i < racers; i++ {
		if errs[i] == nil {
			if winner >= 0 {
				t.Fatalf("both racer %d and racer %d split s1", winner, i)
			}
			winner = i
			continue
		}
		if !errors.Is(errs[i], impl.ErrAlreadySplit) {
			t.Fatalf("racer %d error = %v, want ErrAlreadySplit", i, errs[i])
		}
	}
	if winner < 0 {
		t.Fatal("no racer produced a new group")
	}
	if got, ok := r.GroupOf("s1"); !ok || got != ids[winner] {
		t.Fatalf("GroupOf(s1) = (%d, %v), want (%d, true)", got, ok, ids[winner])
	}
	st := r.Stats()
	if st.Groups != 2 || st.Splits != 1 {
		t.Fatalf("Stats() = {Groups:%d Splits:%d}, want {2 1}", st.Groups, st.Splits)
	}
	if got := groupStat(t, r, g).Members; got != 2 {
		t.Fatalf("old group members = %d, want 2", got)
	}
	if got := groupStat(t, r, ids[winner]).Members; got != 1 {
		t.Fatalf("winner group members = %d, want 1", got)
	}
}
