package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-sys-20"
)

func newSlot(t *testing.T) *impl.ExclusiveMountSlot {
	t.Helper()
	s := impl.NewExclusiveMountSlot()
	if s == nil {
		t.Fatal("NewExclusiveMountSlot returned nil")
	}
	return s
}

func openContext(t *testing.T, s *impl.ExclusiveMountSlot, source, fstype string) string {
	t.Helper()
	id, err := s.Open(source, fstype)
	if err != nil {
		t.Fatalf("Open(%q, %q) failed: %v", source, fstype, err)
	}
	if id == "" {
		t.Fatal("Open returned an empty context number")
	}
	return id
}

func setParam(t *testing.T, s *impl.ExclusiveMountSlot, id, key, value string) {
	t.Helper()
	if err := s.SetParam(id, key, value); err != nil {
		t.Fatalf("SetParam(%q, %q, %q) failed: %v", id, key, value, err)
	}
}

func createContext(t *testing.T, s *impl.ExclusiveMountSlot, id string, exclusive bool) {
	t.Helper()
	if err := s.Create(id, exclusive); err != nil {
		t.Fatalf("Create(%q, %v) failed: %v", id, exclusive, err)
	}
}

func TestOpenAllocatesContextsAndRejectsBlankInput(t *testing.T) {
	s := newSlot(t)
	first := openContext(t, s, "sda1", "ext4")
	second := openContext(t, s, "sdb1", "xfs")
	if first == second {
		t.Fatalf("two Open calls returned the same context number %q", first)
	}
	if _, err := s.Open("", "ext4"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Open with a blank source error = %v, want ErrBadPhase", err)
	}
	if _, err := s.Open("sdc1", ""); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Open with a blank filesystem type error = %v, want ErrBadPhase", err)
	}
	if holder, ok := s.Holder("sda1"); ok {
		t.Fatalf("an opened context already occupies sda1 with holder %q", holder)
	}
	if stats := s.Stats(); stats.Contexts != 2 || stats.Occupied != 0 {
		t.Fatalf("Stats after two Open calls = %+v, want 2 contexts and 0 occupied", stats)
	}
}

func TestSetParamAcceptsKnownKeysAndOverwrites(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	setParam(t, s, id, "nodev", "1")
	setParam(t, s, id, "ro", "0")
	params, err := s.Params(id)
	if err != nil {
		t.Fatalf("Params(%q) failed: %v", id, err)
	}
	if len(params) != 2 {
		t.Fatalf("Params(%q) = %+v, want 2 parameters", id, params)
	}
	if params[0] != (impl.Param{Key: "nodev", Value: "1"}) {
		t.Fatalf("first parameter = %+v, want nodev=1", params[0])
	}
	if params[1] != (impl.Param{Key: "ro", Value: "0"}) {
		t.Fatalf("second parameter = %+v, want ro=0 after the overwrite", params[1])
	}
	if err := s.SetParam(id, "rw", "1"); !errors.Is(err, impl.ErrUnknownParam) {
		t.Fatalf("SetParam with an unknown key error = %v, want ErrUnknownParam", err)
	}
	if err := s.SetParam("missing", "ro", "1"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("SetParam on an unknown context error = %v, want ErrContextNotFound", err)
	}
}

func TestParamsReturnsReadOnlyCopy(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	setParam(t, s, id, "noexec", "1")
	params, err := s.Params(id)
	if err != nil {
		t.Fatalf("Params(%q) failed: %v", id, err)
	}
	if len(params) != 2 {
		t.Fatalf("Params(%q) = %+v, want 2 parameters", id, params)
	}
	params[0].Key = "bad"
	params[0].Value = "tampered"
	again, err := s.Params(id)
	if err != nil {
		t.Fatalf("second Params(%q) failed: %v", id, err)
	}
	if len(again) != 2 {
		t.Fatalf("Params after caller mutation = %+v, want 2 parameters", again)
	}
	if again[0] != (impl.Param{Key: "noexec", Value: "1"}) || again[1] != (impl.Param{Key: "ro", Value: "1"}) {
		t.Fatalf("Params after caller mutation = %+v, want noexec=1, ro=1", again)
	}
}

func TestCreateOccupiesSourceAndRejectsSecondExclusive(t *testing.T) {
	s := newSlot(t)
	first := openContext(t, s, "sda1", "ext4")
	setParam(t, s, first, "ro", "1")
	createContext(t, s, first, true)
	if holder, ok := s.Holder("sda1"); !ok || holder != first {
		t.Fatalf("Holder(sda1) = %q/%v, want %q", holder, ok, first)
	}
	second := openContext(t, s, "sda1", "ext4")
	setParam(t, s, second, "ro", "1")
	if err := s.Create(second, true); !errors.Is(err, impl.ErrSlotBusy) {
		t.Fatalf("second exclusive Create error = %v, want ErrSlotBusy", err)
	}
	if err := s.SetParam(second, "nodev", "1"); err != nil {
		t.Fatalf("rejected context is no longer writable: %v", err)
	}
	if err := s.Release(first); err != nil {
		t.Fatalf("Release(%q) failed: %v", first, err)
	}
	createContext(t, s, second, true)
	if holder, ok := s.Holder("sda1"); !ok || holder != second {
		t.Fatalf("Holder(sda1) after the release = %q/%v, want %q", holder, ok, second)
	}
	stats := s.Stats()
	if stats.Occupied != 1 || stats.Rejected != 1 || stats.Contexts != 1 {
		t.Fatalf("Stats = %+v, want 1 occupied, 1 rejected and 1 live context", stats)
	}
}

func TestCreateFreezesParamsAndDigest(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	before, err := s.Digest(id)
	if err != nil {
		t.Fatalf("Digest(%q) before Create failed: %v", id, err)
	}
	if before == "" {
		t.Fatal("Digest returned an empty value before Create")
	}
	createContext(t, s, id, true)
	if err := s.SetParam(id, "nodev", "1"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("SetParam after Create error = %v, want ErrBadPhase", err)
	}
	params, err := s.Params(id)
	if err != nil {
		t.Fatalf("Params(%q) failed: %v", id, err)
	}
	if len(params) != 1 || params[0] != (impl.Param{Key: "ro", Value: "1"}) {
		t.Fatalf("Params after Create = %+v, want only ro=1", params)
	}
	after, err := s.Digest(id)
	if err != nil {
		t.Fatalf("Digest(%q) after Create failed: %v", id, err)
	}
	if after != before {
		t.Fatalf("Digest changed after Create: before %q, after %q", before, after)
	}
}

func TestAttachRequiresCreatedContext(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	if err := s.Attach(id, "/mnt/data"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Attach on an opened context error = %v, want ErrBadPhase", err)
	}
	if err := s.Attach("missing", "/mnt/data"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("Attach on an unknown context error = %v, want ErrContextNotFound", err)
	}
	setParam(t, s, id, "ro", "1")
	createContext(t, s, id, true)
	if err := s.Attach(id, "/mnt/data"); err != nil {
		t.Fatalf("Attach(%q) failed: %v", id, err)
	}
	if err := s.Attach(id, "/mnt/other"); !errors.Is(err, impl.ErrAlreadyAttached) {
		t.Fatalf("second Attach error = %v, want ErrAlreadyAttached", err)
	}
	if stats := s.Stats(); stats.Attached != 1 {
		t.Fatalf("Stats after Attach = %+v, want 1 attached", stats)
	}
}

func TestReleaseClearsOccupancyAndIsIdempotent(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	createContext(t, s, id, true)
	if err := s.Attach(id, "/mnt/data"); err != nil {
		t.Fatalf("Attach(%q) failed: %v", id, err)
	}
	if err := s.Release(id); err != nil {
		t.Fatalf("Release(%q) failed: %v", id, err)
	}
	if holder, ok := s.Holder("sda1"); ok {
		t.Fatalf("source still held by %q after Release", holder)
	}
	if err := s.Release(id); err != nil {
		t.Fatalf("second Release error = %v, want nil", err)
	}
	if err := s.Attach(id, "/mnt/data"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Attach after Release error = %v, want ErrBadPhase", err)
	}
	stats := s.Stats()
	if stats.Occupied != 0 || stats.Attached != 0 || stats.Contexts != 0 {
		t.Fatalf("Stats after Release = %+v, want no live contexts or occupancies", stats)
	}
}

func TestReleaseBeforeCreateIsIdempotentAndKeepsParams(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	setParam(t, s, id, "nodev", "1")
	if err := s.Release(id); err != nil {
		t.Fatalf("Release of an uncreated context failed: %v", err)
	}
	if err := s.Release(id); err != nil {
		t.Fatalf("repeated Release of an uncreated context failed: %v", err)
	}
	params, err := s.Params(id)
	if err != nil {
		t.Fatalf("Params(%q) after Release failed: %v", id, err)
	}
	if len(params) != 2 {
		t.Fatalf("Params after Release = %+v, want the original two parameters", params)
	}
	if params[0] != (impl.Param{Key: "nodev", Value: "1"}) || params[1] != (impl.Param{Key: "ro", Value: "1"}) {
		t.Fatalf("Params after Release = %+v, want nodev=1, ro=1", params)
	}
	if err := s.Create(id, true); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Create after Release error = %v, want ErrBadPhase", err)
	}
	if holder, ok := s.Holder("sda1"); ok {
		t.Fatalf("released context occupies sda1 with holder %q", holder)
	}
}

func TestHolderReportsOccupantPerSource(t *testing.T) {
	s := newSlot(t)
	if holder, ok := s.Holder("unknown"); ok || holder != "" {
		t.Fatalf("Holder(unknown) = %q/%v, want an empty holder and false", holder, ok)
	}
	first := openContext(t, s, "sda1", "ext4")
	setParam(t, s, first, "ro", "1")
	createContext(t, s, first, true)
	second := openContext(t, s, "sdb1", "xfs")
	setParam(t, s, second, "noexec", "1")
	createContext(t, s, second, true)
	if holder, ok := s.Holder("sda1"); !ok || holder != first {
		t.Fatalf("Holder(sda1) = %q/%v, want %q", holder, ok, first)
	}
	if holder, ok := s.Holder("sdb1"); !ok || holder != second {
		t.Fatalf("Holder(sdb1) = %q/%v, want %q", holder, ok, second)
	}
	if err := s.Release(first); err != nil {
		t.Fatalf("Release(%q) failed: %v", first, err)
	}
	if holder, ok := s.Holder("sda1"); ok {
		t.Fatalf("sda1 still held by %q after Release", holder)
	}
	if holder, ok := s.Holder("sdb1"); !ok || holder != second {
		t.Fatalf("Holder(sdb1) after releasing another source = %q/%v, want %q", holder, ok, second)
	}
}

func TestDigestTracksParamsAndRejectsUnknownContext(t *testing.T) {
	s := newSlot(t)
	if _, err := s.Digest("missing"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("Digest on an unknown context error = %v, want ErrContextNotFound", err)
	}
	id := openContext(t, s, "sda1", "ext4")
	empty, err := s.Digest(id)
	if err != nil {
		t.Fatalf("Digest(%q) failed: %v", id, err)
	}
	if empty == "" {
		t.Fatal("Digest of an empty parameter set is empty")
	}
	setParam(t, s, id, "ro", "1")
	one, err := s.Digest(id)
	if err != nil {
		t.Fatalf("Digest(%q) after the first parameter failed: %v", id, err)
	}
	if one == empty {
		t.Fatal("Digest did not change after the first parameter")
	}
	setParam(t, s, id, "nodev", "1")
	two, err := s.Digest(id)
	if err != nil {
		t.Fatalf("Digest(%q) after the second parameter failed: %v", id, err)
	}
	if two == one {
		t.Fatal("Digest did not change after the second parameter")
	}
	createContext(t, s, id, true)
	frozen, err := s.Digest(id)
	if err != nil {
		t.Fatalf("Digest(%q) after Create failed: %v", id, err)
	}
	if frozen != two {
		t.Fatalf("Digest after Create = %q, want the frozen %q", frozen, two)
	}
}

func TestCreateRejectsUnknownContextAndRepeatedCreate(t *testing.T) {
	s := newSlot(t)
	if err := s.Create("missing", true); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("Create on an unknown context error = %v, want ErrContextNotFound", err)
	}
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	createContext(t, s, id, true)
	if err := s.Create(id, true); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("repeated Create error = %v, want ErrBadPhase", err)
	}
	if err := s.Create(id, false); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("non-exclusive repeated Create error = %v, want ErrBadPhase", err)
	}
}

func TestNonExclusiveCreateSharesSameSourceAndDigest(t *testing.T) {
	s := newSlot(t)
	first := openContext(t, s, "sda1", "ext4")
	setParam(t, s, first, "ro", "1")
	setParam(t, s, first, "nodev", "1")
	if err := s.Create(first, false); err != nil {
		t.Fatalf("first non-exclusive Create failed: %v", err)
	}
	second := openContext(t, s, "sda1", "ext4")
	setParam(t, s, second, "nodev", "1")
	setParam(t, s, second, "ro", "1")
	if err := s.Create(second, false); err != nil {
		t.Fatalf("second non-exclusive Create with the same digest failed: %v", err)
	}
	third := openContext(t, s, "sda1", "ext4")
	setParam(t, s, third, "ro", "1")
	setParam(t, s, third, "nodev", "1")
	if err := s.Create(third, false); err != nil {
		t.Fatalf("third non-exclusive Create with the same digest failed: %v", err)
	}
	if holder, ok := s.Holder("sda1"); !ok || holder != first {
		t.Fatalf("Holder(sda1) = %q/%v, want the first holder %q", holder, ok, first)
	}
	stats := s.Stats()
	if stats.Occupied != 1 || stats.Contexts != 3 {
		t.Fatalf("Stats = %+v, want 1 occupied source and 3 live contexts", stats)
	}
}

func TestSnapshotRestoreKeepsOccupancyAndAttachment(t *testing.T) {
	s := newSlot(t)
	first := openContext(t, s, "sda1", "ext4")
	setParam(t, s, first, "ro", "1")
	createContext(t, s, first, true)
	if err := s.Attach(first, "/mnt/alpha"); err != nil {
		t.Fatalf("Attach(%q) failed: %v", first, err)
	}
	second := openContext(t, s, "sdb1", "xfs")
	setParam(t, s, second, "noexec", "1")
	createContext(t, s, second, true)

	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if snap.Version != impl.SnapshotVersion {
		t.Fatalf("snapshot version = %d, want %d", snap.Version, impl.SnapshotVersion)
	}
	if len(snap.Contexts) != 2 || len(snap.Occupied) != 2 {
		t.Fatalf("snapshot = %d contexts and %d occupancies, want 2 and 2", len(snap.Contexts), len(snap.Occupied))
	}

	restored := newSlot(t)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if holder, ok := restored.Holder("sda1"); !ok || holder != first {
		t.Fatalf("restored Holder(sda1) = %q/%v, want %q", holder, ok, first)
	}
	if holder, ok := restored.Holder("sdb1"); !ok || holder != second {
		t.Fatalf("restored Holder(sdb1) = %q/%v, want %q", holder, ok, second)
	}
	digest, err := restored.Digest(first)
	if err != nil {
		t.Fatalf("restored Digest(%q) failed: %v", first, err)
	}
	if digest == "" {
		t.Fatal("restored digest of the first context is empty")
	}
	if err := restored.Attach(first, "/mnt/second"); !errors.Is(err, impl.ErrAlreadyAttached) {
		t.Fatalf("restored attachment state error = %v, want ErrAlreadyAttached", err)
	}
	if err := restored.Attach(second, "/mnt/bravo"); err != nil {
		t.Fatalf("Attach on the restored created context failed: %v", err)
	}
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	if holder, ok := restored.Holder("sda1"); !ok || holder != first {
		t.Fatalf("Holder after repeated Restore = %q/%v, want %q", holder, ok, first)
	}
	if stats := restored.Stats(); stats.Occupied != 2 || stats.Attached != 1 || stats.Contexts != 2 {
		t.Fatalf("restored Stats = %+v, want 2 contexts, 2 occupied and 1 attached", stats)
	}
}

func TestRestoreRejectsInconsistentSnapshots(t *testing.T) {
	s := newSlot(t)
	id := openContext(t, s, "sda1", "ext4")
	setParam(t, s, id, "ro", "1")
	createContext(t, s, id, true)
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}

	wrongVersion := snap
	wrongVersion.Version = snap.Version + 1
	if err := s.Restore(wrongVersion); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore with a wrong version error = %v, want ErrInvalidSnapshot", err)
	}

	missingSlot := snap
	missingSlot.Contexts = append([]impl.ContextView(nil), snap.Contexts...)
	missingSlot.Contexts[0].SlotKey = ""
	if err := s.Restore(missingSlot); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore without an exclusive key error = %v, want ErrInvalidSnapshot", err)
	}

	digestMismatch := snap
	digestMismatch.Contexts = append([]impl.ContextView(nil), snap.Contexts...)
	digestMismatch.Contexts[0].Digest = "0000000000000000"
	if err := s.Restore(digestMismatch); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore with a digest that does not match the parameters error = %v, want ErrInvalidSnapshot", err)
	}

	unknownHolder := snap
	unknownHolder.Occupied = append([]impl.Occupancy(nil), snap.Occupied...)
	unknownHolder.Occupied[0].Holder = "ctx-99"
	if err := s.Restore(unknownHolder); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore with an unknown holder error = %v, want ErrInvalidSnapshot", err)
	}

	if holder, ok := s.Holder("sda1"); !ok || holder != id {
		t.Fatalf("Holder after rejected restores = %q/%v, want %q", holder, ok, id)
	}
	if err := s.SetParam(id, "nodev", "1"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("context phase changed by a rejected Restore: %v", err)
	}
	if err := s.Attach(id, "/mnt/data"); err != nil {
		t.Fatalf("Attach after rejected restores failed: %v", err)
	}
}

func TestConcurrentCreateOnSameSourceAllowsSingleOwner(t *testing.T) {
	s := newSlot(t)
	const workers = 8
	ids := make([]string, workers)
	for i := 0; i < workers; i++ {
		ids[i] = openContext(t, s, "sda1", "ext4")
		setParam(t, s, ids[i], "ro", "1")
	}
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			results <- s.Create(id, true)
		}(ids[i])
	}
	close(start)
	wg.Wait()
	close(results)

	success := 0
	busy := 0
	for err := range results {
		switch {
		case err == nil:
			success++
		case errors.Is(err, impl.ErrSlotBusy):
			busy++
		default:
			t.Fatalf("unexpected Create error: %v", err)
		}
	}
	if success != 1 || busy != workers-1 {
		t.Fatalf("concurrent Create results = %d success and %d busy, want 1 and %d", success, busy, workers-1)
	}
	holder, ok := s.Holder("sda1")
	if !ok {
		t.Fatal("Holder(sda1) reports no occupant after concurrent Create")
	}
	found := false
	for _, id := range ids {
		if id == holder {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("holder %q is not one of the opened contexts", holder)
	}
	stats := s.Stats()
	if stats.Occupied != 1 || stats.Rejected != workers-1 {
		t.Fatalf("Stats after concurrent Create = %+v, want 1 occupied and %d rejected", stats, workers-1)
	}
}
