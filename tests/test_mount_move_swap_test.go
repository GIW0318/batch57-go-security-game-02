package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-sys-18"
)

func newSwap(t *testing.T) *impl.MountMoveSwap {
	t.Helper()
	m := impl.NewMountMoveSwap()
	if m == nil {
		t.Fatal("NewMountMoveSwap returned nil")
	}
	return m
}

func mustAddMount(t *testing.T, m *impl.MountMoveSwap, id, ns, path string, flags uint64) {
	t.Helper()
	if err := m.AddMount(id, ns, path, flags); err != nil {
		t.Fatalf("AddMount(%q, %q, %q, %#x) failed: %v", id, ns, path, flags, err)
	}
}

func TestAddMountRegistersSlotView(t *testing.T) {
	m := newSwap(t)
	flags := impl.FlagReadOnly | impl.FlagNoDev
	mustAddMount(t, m, "m1", "ns-a", "/srv/data", flags)

	view, ok := m.Slot("/srv/data")
	if !ok {
		t.Fatal("Slot(/srv/data) reports an empty slot right after AddMount")
	}
	if view.ID != "m1" || view.Namespace != "ns-a" || view.Path != "/srv/data" || view.Flags != flags {
		t.Fatalf("Slot(/srv/data) = %+v, want m1/ns-a at /srv/data with flags %#x", view, flags)
	}
	if got, ok := m.Flags("m1"); !ok || got != flags {
		t.Fatalf("Flags(m1) = (%#x, %v), want %#x", got, ok, flags)
	}
	if view, ok := m.Slot("/srv/free"); ok || view.ID != "" {
		t.Fatalf("Slot(/srv/free) = (%+v, %v), want an empty miss", view, ok)
	}

	stats := m.Stats()
	if stats.Mounts != 1 || stats.Slots != 1 || stats.Moves != 0 || stats.Replacements != 0 {
		t.Fatalf("Stats = %+v, want one mount in one slot and no moves", stats)
	}
}

func TestAddMountRejectsDuplicateID(t *testing.T) {
	m := newSwap(t)
	mustAddMount(t, m, "m1", "ns-a", "/srv/data", impl.FlagReadOnly)

	if err := m.AddMount("m1", "ns-b", "/srv/other", impl.FlagNoDev); !errors.Is(err, impl.ErrSlotBusy) {
		t.Fatalf("AddMount with a duplicate identity error = %v, want ErrSlotBusy", err)
	}
	if _, ok := m.Slot("/srv/other"); ok {
		t.Fatal("a rejected duplicate AddMount created the /srv/other slot")
	}
	view, ok := m.Slot("/srv/data")
	if !ok || view.ID != "m1" || view.Namespace != "ns-a" || view.Flags != impl.FlagReadOnly {
		t.Fatalf("slot after a rejected duplicate = %+v/%v, want the original m1 slot", view, ok)
	}
	if stats := m.Stats(); stats.Mounts != 1 || stats.Slots != 1 {
		t.Fatalf("Stats after a rejected duplicate = %+v, want one mount in one slot", stats)
	}
}

func TestAddMountRejectsOccupiedSlot(t *testing.T) {
	m := newSwap(t)
	mustAddMount(t, m, "m1", "ns-a", "/srv/data", impl.FlagReadOnly)

	if err := m.AddMount("m2", "ns-a", "/srv/data", impl.FlagNoDev); !errors.Is(err, impl.ErrSlotBusy) {
		t.Fatalf("AddMount into an occupied slot error = %v, want ErrSlotBusy", err)
	}
	if _, ok := m.Flags("m2"); ok {
		t.Fatal("m2 was registered even though its target slot was occupied")
	}
	view, ok := m.Slot("/srv/data")
	if !ok || view.ID != "m1" || view.Flags != impl.FlagReadOnly {
		t.Fatalf("slot after a rejected second mount = %+v/%v, want the original m1 slot", view, ok)
	}
	if stats := m.Stats(); stats.Mounts != 1 || stats.Slots != 1 {
		t.Fatalf("Stats after a rejected second mount = %+v, want one mount in one slot", stats)
	}
}

func TestUnknownMountQueries(t *testing.T) {
	m := newSwap(t)

	if _, err := m.Move("ghost", "/srv/x"); !errors.Is(err, impl.ErrMountNotFound) {
		t.Fatalf("Move of an unknown mount error = %v, want ErrMountNotFound", err)
	}
	if err := m.Detach("ghost"); !errors.Is(err, impl.ErrMountNotFound) {
		t.Fatalf("Detach of an unknown mount error = %v, want ErrMountNotFound", err)
	}
	if err := m.CheckTarget("ghost", "/srv/x"); !errors.Is(err, impl.ErrMountNotFound) {
		t.Fatalf("CheckTarget of an unknown mount error = %v, want ErrMountNotFound", err)
	}
	if flags, ok := m.Flags("ghost"); ok || flags != 0 {
		t.Fatalf("Flags(ghost) = (%#x, %v), want a zero miss", flags, ok)
	}
	if digest := m.Digest("ghost"); digest != "" {
		t.Fatalf("Digest(ghost) = %q, want an empty string", digest)
	}
	if view, ok := m.Slot("/srv/x"); ok || view.ID != "" {
		t.Fatalf("Slot(/srv/x) = (%+v, %v), want an empty miss", view, ok)
	}
	if stats := m.Stats(); stats != (impl.MountStats{}) {
		t.Fatalf("Stats = %+v, want the zero value", stats)
	}
}

func TestMoveToEmptySlot(t *testing.T) {
	m := newSwap(t)
	flags := impl.FlagReadOnly | impl.FlagNoExec
	mustAddMount(t, m, "m1", "ns-a", "/srv/old", flags)

	report, err := m.Move("m1", "/srv/new")
	if err != nil {
		t.Fatalf("Move to an empty slot failed: %v", err)
	}
	if report.ID != "m1" || report.From != "/srv/old" || report.To != "/srv/new" || report.Replaced != "" || report.Flags != flags {
		t.Fatalf("report = %+v, want m1 from /srv/old to /srv/new with flags %#x and no replacement", report, flags)
	}
	if _, ok := m.Slot("/srv/old"); ok {
		t.Fatal("the source slot is still occupied after a successful move")
	}
	view, ok := m.Slot("/srv/new")
	if !ok || view.ID != "m1" || view.Namespace != "ns-a" || view.Path != "/srv/new" || view.Flags != flags {
		t.Fatalf("Slot(/srv/new) = %+v/%v, want m1/ns-a with flags %#x", view, ok, flags)
	}
	if got, ok := m.Flags("m1"); !ok || got != flags {
		t.Fatalf("Flags(m1) after the move = (%#x, %v), want %#x", got, ok, flags)
	}
	if m.Digest("m1") == "" {
		t.Fatal("Digest(m1) is empty after the move")
	}

	stats := m.Stats()
	if stats.Mounts != 1 || stats.Slots != 1 || stats.Moves != 1 || stats.Replacements != 0 {
		t.Fatalf("Stats after a plain move = %+v, want one mount, one slot and one move", stats)
	}
}

func TestMoveReplacesOccupiedTarget(t *testing.T) {
	m := newSwap(t)
	sourceFlags := impl.FlagReadOnly
	targetFlags := impl.FlagReadOnly | impl.FlagNoDev | impl.FlagNoExec
	mustAddMount(t, m, "src", "ns-a", "/srv/src", sourceFlags)
	mustAddMount(t, m, "old", "ns-a", "/srv/dst", targetFlags)

	report, err := m.Move("src", "/srv/dst")
	if err != nil {
		t.Fatalf("Move onto an occupied same-namespace slot failed: %v", err)
	}
	if report.ID != "src" || report.From != "/srv/src" || report.To != "/srv/dst" || report.Replaced != "old" || report.Flags != sourceFlags {
		t.Fatalf("report = %+v, want src from /srv/src to /srv/dst replacing old with flags %#x", report, sourceFlags)
	}
	if _, ok := m.Slot("/srv/src"); ok {
		t.Fatal("the source slot is still occupied after the replacement move")
	}
	view, ok := m.Slot("/srv/dst")
	if !ok || view.ID != "src" || view.Namespace != "ns-a" || view.Path != "/srv/dst" {
		t.Fatalf("Slot(/srv/dst) = %+v/%v, want only the moved src mount", view, ok)
	}
	if view.Flags != sourceFlags {
		t.Fatalf("moved mount flags = %#x, want only its own %#x without any inherited device bit", view.Flags, sourceFlags)
	}
	if got, ok := m.Flags("src"); !ok || got != sourceFlags {
		t.Fatalf("Flags(src) after the replacement = (%#x, %v), want %#x", got, ok, sourceFlags)
	}
	if m.Digest("src") == "" {
		t.Fatal("Digest(src) is empty after the replacement move")
	}
	stats := m.Stats()
	if stats.Moves != 1 || stats.Replacements != 1 {
		t.Fatalf("Stats after a replacement move = %+v, want one move and one replacement", stats)
	}
}

func TestMoveRejectsNamespaceMismatch(t *testing.T) {
	m := newSwap(t)
	sourceFlags := impl.FlagReadOnly
	targetFlags := impl.FlagNoDev
	mustAddMount(t, m, "src", "ns-a", "/srv/src", sourceFlags)
	mustAddMount(t, m, "foreign", "ns-b", "/srv/dst", targetFlags)

	if _, err := m.Move("src", "/srv/dst"); !errors.Is(err, impl.ErrNamespaceMismatch) {
		t.Fatalf("Move across mount namespaces error = %v, want ErrNamespaceMismatch", err)
	}
	sourceView, ok := m.Slot("/srv/src")
	if !ok || sourceView.ID != "src" || sourceView.Namespace != "ns-a" || sourceView.Flags != sourceFlags {
		t.Fatalf("source slot after a rejected move = %+v/%v, want the untouched src mount", sourceView, ok)
	}
	targetView, ok := m.Slot("/srv/dst")
	if !ok || targetView.ID != "foreign" || targetView.Namespace != "ns-b" || targetView.Flags != targetFlags {
		t.Fatalf("target slot after a rejected move = %+v/%v, want the untouched foreign mount", targetView, ok)
	}
	if got, ok := m.Flags("foreign"); !ok || got != targetFlags {
		t.Fatalf("Flags(foreign) after a rejected move = (%#x, %v), want %#x", got, ok, targetFlags)
	}
	stats := m.Stats()
	if stats.Mounts != 2 || stats.Slots != 2 || stats.Moves != 0 || stats.Replacements != 0 {
		t.Fatalf("Stats after a rejected move = %+v, want both mounts unchanged and no move recorded", stats)
	}
}

func TestMoveToSamePathIsRejected(t *testing.T) {
	m := newSwap(t)
	flags := impl.FlagReadOnly | impl.FlagNoDev
	mustAddMount(t, m, "m1", "ns-a", "/srv/data", flags)

	if _, err := m.Move("m1", "/srv/data"); !errors.Is(err, impl.ErrMoveFailed) {
		t.Fatalf("Move onto its own path error = %v, want ErrMoveFailed", err)
	}
	view, ok := m.Slot("/srv/data")
	if !ok || view.ID != "m1" || view.Namespace != "ns-a" || view.Path != "/srv/data" || view.Flags != flags {
		t.Fatalf("slot after a rejected self move = %+v/%v, want the untouched m1 mount", view, ok)
	}
	if got, ok := m.Flags("m1"); !ok || got != flags {
		t.Fatalf("Flags(m1) after a rejected self move = (%#x, %v), want %#x", got, ok, flags)
	}
	if stats := m.Stats(); stats.Mounts != 1 || stats.Slots != 1 || stats.Moves != 0 || stats.Replacements != 0 {
		t.Fatalf("Stats after a rejected self move = %+v, want the mount and counters unchanged", stats)
	}
}

func TestCheckTargetIsReadOnly(t *testing.T) {
	m := newSwap(t)
	mustAddMount(t, m, "m1", "ns-a", "/srv/src", impl.FlagReadOnly)
	mustAddMount(t, m, "m2", "ns-a", "/srv/dst", impl.FlagNoDev)
	mustAddMount(t, m, "m3", "ns-b", "/srv/foreign", impl.FlagNoExec)
	before := m.Stats()

	if err := m.CheckTarget("m1", "/srv/free"); err != nil {
		t.Fatalf("CheckTarget to an empty slot failed: %v", err)
	}
	if err := m.CheckTarget("m1", "/srv/dst"); err != nil {
		t.Fatalf("CheckTarget to a same-namespace occupied slot failed: %v", err)
	}
	if err := m.CheckTarget("m1", "/srv/foreign"); !errors.Is(err, impl.ErrNamespaceMismatch) {
		t.Fatalf("CheckTarget across mount namespaces error = %v, want ErrNamespaceMismatch", err)
	}

	if _, ok := m.Slot("/srv/free"); ok {
		t.Fatal("CheckTarget created the /srv/free slot")
	}
	sourceView, ok := m.Slot("/srv/src")
	if !ok || sourceView.ID != "m1" || sourceView.Flags != impl.FlagReadOnly {
		t.Fatalf("source slot after CheckTarget = %+v/%v, want the untouched m1 mount", sourceView, ok)
	}
	targetView, ok := m.Slot("/srv/dst")
	if !ok || targetView.ID != "m2" || targetView.Flags != impl.FlagNoDev {
		t.Fatalf("target slot after CheckTarget = %+v/%v, want the untouched m2 mount", targetView, ok)
	}
	foreignView, ok := m.Slot("/srv/foreign")
	if !ok || foreignView.ID != "m3" || foreignView.Flags != impl.FlagNoExec {
		t.Fatalf("foreign slot after CheckTarget = %+v/%v, want the untouched m3 mount", foreignView, ok)
	}
	if after := m.Stats(); after != before {
		t.Fatalf("Stats after CheckTarget = %+v, want the unchanged %+v", after, before)
	}
}

func TestDetachClearsSlotAndHandle(t *testing.T) {
	m := newSwap(t)
	mustAddMount(t, m, "m1", "ns-a", "/srv/data", impl.FlagReadOnly)
	mustAddMount(t, m, "m2", "ns-a", "/srv/keep", impl.FlagNoDev)

	if err := m.Detach("m1"); err != nil {
		t.Fatalf("Detach failed: %v", err)
	}
	if _, ok := m.Slot("/srv/data"); ok {
		t.Fatal("the detached mount still occupies its slot")
	}
	if _, ok := m.Flags("m1"); ok {
		t.Fatal("Flags(m1) still answers after Detach")
	}
	if digest := m.Digest("m1"); digest != "" {
		t.Fatalf("Digest(m1) after Detach = %q, want an empty string", digest)
	}
	keep, ok := m.Slot("/srv/keep")
	if !ok || keep.ID != "m2" || keep.Flags != impl.FlagNoDev {
		t.Fatalf("untouched slot after Detach = %+v/%v, want m2 with flags %#x", keep, ok, impl.FlagNoDev)
	}
	if err := m.Detach("m1"); !errors.Is(err, impl.ErrMountNotFound) {
		t.Fatalf("second Detach error = %v, want ErrMountNotFound", err)
	}
	if stats := m.Stats(); stats.Mounts != 1 || stats.Slots != 1 {
		t.Fatalf("Stats after Detach = %+v, want one mount in one slot", stats)
	}
}

func TestDigestTracksHandleFields(t *testing.T) {
	m := newSwap(t)
	mustAddMount(t, m, "a", "ns-a", "/srv/a", impl.FlagReadOnly)
	mustAddMount(t, m, "b", "ns-a", "/srv/b", impl.FlagReadOnly)

	first := m.Digest("a")
	if first == "" {
		t.Fatal("Digest(a) is empty")
	}
	if other := m.Digest("b"); other == first {
		t.Fatalf("two distinct mount handles share the digest %q", first)
	}
	if again := m.Digest("a"); again != first {
		t.Fatalf("Digest(a) changed between two calls: %q then %q", first, again)
	}
	if _, err := m.Move("a", "/srv/a2"); err != nil {
		t.Fatalf("Move failed: %v", err)
	}
	moved := m.Digest("a")
	if moved == "" {
		t.Fatal("Digest(a) is empty after the move")
	}
	if moved == first {
		t.Fatalf("Digest(a) still %q after the path changed, want a new digest", first)
	}
	if other := m.Digest("b"); other == moved {
		t.Fatalf("the moved handle and b share the digest %q", other)
	}
}

func TestSnapshotRestoreRoundTrip(t *testing.T) {
	m := newSwap(t)
	firstFlags := impl.FlagReadOnly | impl.FlagNoDev
	secondFlags := impl.FlagNoExec
	mustAddMount(t, m, "m1", "ns-a", "/srv/a", firstFlags)
	mustAddMount(t, m, "m2", "ns-b", "/srv/b", secondFlags)
	if _, err := m.Move("m1", "/srv/a2"); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	data, err := m.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}

	restored := newSwap(t)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	first, ok := restored.Slot("/srv/a2")
	if !ok || first.ID != "m1" || first.Namespace != "ns-a" || first.Path != "/srv/a2" || first.Flags != firstFlags {
		t.Fatalf("restored slot /srv/a2 = %+v/%v, want m1/ns-a with flags %#x", first, ok, firstFlags)
	}
	second, ok := restored.Slot("/srv/b")
	if !ok || second.ID != "m2" || second.Namespace != "ns-b" || second.Path != "/srv/b" || second.Flags != secondFlags {
		t.Fatalf("restored slot /srv/b = %+v/%v, want m2/ns-b with flags %#x", second, ok, secondFlags)
	}
	if got, ok := restored.Flags("m1"); !ok || got != firstFlags {
		t.Fatalf("restored Flags(m1) = (%#x, %v), want %#x", got, ok, firstFlags)
	}
	if got, ok := restored.Flags("m2"); !ok || got != secondFlags {
		t.Fatalf("restored Flags(m2) = (%#x, %v), want %#x", got, ok, secondFlags)
	}
	if restored.Digest("m1") != m.Digest("m1") || restored.Digest("m2") != m.Digest("m2") {
		t.Fatal("restored digests differ from the exported state")
	}
	if got, want := restored.Stats(), m.Stats(); got != want {
		t.Fatalf("restored Stats = %+v, want %+v", got, want)
	}
	if err := restored.Restore(data); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	if got, want := restored.Stats(), m.Stats(); got != want {
		t.Fatalf("Stats after a repeated Restore = %+v, want %+v", got, want)
	}
}

func TestRestoreRejectsMalformedSnapshot(t *testing.T) {
	m := newSwap(t)
	mustAddMount(t, m, "m1", "ns-a", "/srv/data", impl.FlagReadOnly)
	before := m.Stats()

	if err := m.Restore([]byte("{not-json")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	if err := m.Restore(nil); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an empty payload error = %v, want ErrInvalidSnapshot", err)
	}
	view, ok := m.Slot("/srv/data")
	if !ok || view.ID != "m1" || view.Flags != impl.FlagReadOnly {
		t.Fatalf("slot after rejected restores = %+v/%v, want the untouched m1 mount", view, ok)
	}
	if after := m.Stats(); after != before {
		t.Fatalf("Stats after rejected restores = %+v, want the unchanged %+v", after, before)
	}
}

func TestConcurrentMoveSingleWinner(t *testing.T) {
	m := newSwap(t)
	flags := impl.FlagReadOnly
	mustAddMount(t, m, "m1", "ns-a", "/srv/src", flags)

	const attempts = 8
	start := make(chan struct{})
	results := make([]error, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, results[i] = m.Move("m1", "/srv/dst")
		}(i)
	}
	close(start)
	wg.Wait()

	winners := 0
	for i, err := range results {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, impl.ErrMoveFailed):
		default:
			t.Fatalf("move attempt %d error = %v, want nil or ErrMoveFailed", i, err)
		}
	}
	if winners != 1 {
		t.Fatalf("%d concurrent moves of the same mount succeeded, want exactly 1", winners)
	}
	if _, ok := m.Slot("/srv/src"); ok {
		t.Fatal("the source slot is still occupied after the concurrent moves")
	}
	view, ok := m.Slot("/srv/dst")
	if !ok || view.ID != "m1" || view.Flags != flags || view.Path != "/srv/dst" {
		t.Fatalf("Slot(/srv/dst) = %+v/%v, want the moved m1 mount", view, ok)
	}
	if got, ok := m.Flags("m1"); !ok || got != flags {
		t.Fatalf("Flags(m1) after the concurrent moves = (%#x, %v), want %#x", got, ok, flags)
	}
	stats := m.Stats()
	if stats.Mounts != 1 || stats.Slots != 1 || stats.Moves != 1 || stats.Replacements != 0 {
		t.Fatalf("Stats after the concurrent moves = %+v, want one mount, one slot and one move", stats)
	}
}

func TestSequentialMovesKeepSinglePlacement(t *testing.T) {
	m := newSwap(t)
	flags := impl.FlagReadOnly | impl.FlagNoExec
	mustAddMount(t, m, "m1", "ns-a", "/srv/a", flags)

	targets := []string{"/srv/b", "/srv/c"}
	digests := make([]string, 0, len(targets))
	for _, target := range targets {
		if _, err := m.Move("m1", target); err != nil {
			t.Fatalf("Move to %q failed: %v", target, err)
		}
		for _, stale := range []string{"/srv/a", "/srv/b", "/srv/c"} {
			if stale == target {
				continue
			}
			if _, ok := m.Slot(stale); ok {
				t.Fatalf("the mount is visible at both %q and %q", stale, target)
			}
		}
		digest := m.Digest("m1")
		if digest == "" {
			t.Fatalf("Digest(m1) is empty after moving to %q", target)
		}
		digests = append(digests, digest)
	}
	if digests[0] == digests[1] {
		t.Fatalf("Digest(m1) did not change between /srv/b and /srv/c: %q", digests[0])
	}
	view, ok := m.Slot("/srv/c")
	if !ok || view.ID != "m1" || view.Namespace != "ns-a" || view.Path != "/srv/c" || view.Flags != flags {
		t.Fatalf("final slot = %+v/%v, want m1/ns-a at /srv/c with flags %#x", view, ok, flags)
	}
	stats := m.Stats()
	if stats.Mounts != 1 || stats.Slots != 1 || stats.Moves != 2 || stats.Replacements != 0 {
		t.Fatalf("Stats after two moves = %+v, want one mount, one slot and two moves", stats)
	}
}
