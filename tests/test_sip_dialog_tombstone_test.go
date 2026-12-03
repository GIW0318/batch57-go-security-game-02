package task

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-net-20"
)

func newTable(t *testing.T, maxDialogs, tombstoneTicks int64) *impl.SipDialogTombstone {
	t.Helper()
	tbl, err := impl.NewSipDialogTombstone(maxDialogs, tombstoneTicks)
	if err != nil {
		t.Fatalf("NewSipDialogTombstone(%d, %d) failed: %v", maxDialogs, tombstoneTicks, err)
	}
	if tbl == nil {
		t.Fatal("NewSipDialogTombstone returned nil")
	}
	return tbl
}

func mustAdmit(t *testing.T, tbl *impl.SipDialogTombstone, dialogID, method string) {
	t.Helper()
	if err := tbl.Admit(dialogID, method); err != nil {
		t.Fatalf("Admit(%q, %q) failed: %v", dialogID, method, err)
	}
}

func mustTerminate(t *testing.T, tbl *impl.SipDialogTombstone, dialogID string, tick int64) {
	t.Helper()
	if err := tbl.Terminate(dialogID, tick); err != nil {
		t.Fatalf("Terminate(%q, %d) failed: %v", dialogID, tick, err)
	}
}

func TestConstructorValidatesLimitAndWindow(t *testing.T) {
	if tbl, err := impl.NewSipDialogTombstone(0, 5); !errors.Is(err, impl.ErrDialogLimit) || tbl != nil {
		t.Fatalf("NewSipDialogTombstone(0, 5) = (%v, %v), want nil and ErrDialogLimit", tbl, err)
	}
	if tbl, err := impl.NewSipDialogTombstone(-2, 5); !errors.Is(err, impl.ErrDialogLimit) || tbl != nil {
		t.Fatalf("NewSipDialogTombstone(-2, 5) = (%v, %v), want nil and ErrDialogLimit", tbl, err)
	}
	if tbl, err := impl.NewSipDialogTombstone(3, 0); !errors.Is(err, impl.ErrTombstoneExpired) || tbl != nil {
		t.Fatalf("NewSipDialogTombstone(3, 0) = (%v, %v), want nil and ErrTombstoneExpired", tbl, err)
	}
	if tbl, err := impl.NewSipDialogTombstone(3, -4); !errors.Is(err, impl.ErrTombstoneExpired) || tbl != nil {
		t.Fatalf("NewSipDialogTombstone(3, -4) = (%v, %v), want nil and ErrTombstoneExpired", tbl, err)
	}

	tbl := newTable(t, 3, 5)
	if active, limit := tbl.Usage(); active != 0 || limit != 3 {
		t.Fatalf("Usage of a fresh table = (%d, %d), want (0, 3)", active, limit)
	}
	if got := tbl.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount of a fresh table = %d, want 0", got)
	}
	if got := tbl.TombstoneCount(); got != 0 {
		t.Fatalf("TombstoneCount of a fresh table = %d, want 0", got)
	}
}

func TestAdmitRegistersAndRepeatsIdempotently(t *testing.T) {
	tbl := newTable(t, 2, 5)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	if got := tbl.ActiveCount(); got != 1 {
		t.Fatalf("ActiveCount after the first Admit = %d, want 1", got)
	}
	if active, limit := tbl.Usage(); active != 1 || limit != 2 {
		t.Fatalf("Usage after the first Admit = (%d, %d), want (1, 2)", active, limit)
	}

	mustAdmit(t, tbl, "dialog-a", impl.MethodBye)
	if got := tbl.ActiveCount(); got != 1 {
		t.Fatalf("ActiveCount after a repeated Admit = %d, want 1", got)
	}
	if got := tbl.TombstoneCount(); got != 0 {
		t.Fatalf("TombstoneCount after a repeated Admit = %d, want 0", got)
	}
	list := tbl.List()
	if len(list) != 1 || list[0] != "dialog-a" {
		t.Fatalf("List after a repeated Admit = %v, want [dialog-a]", list)
	}
}

func TestAdmitAtLimitRejectsWithoutEviction(t *testing.T) {
	tbl := newTable(t, 2, 5)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustAdmit(t, tbl, "dialog-b", impl.MethodInvite)

	if err := tbl.Admit("dialog-c", impl.MethodInvite); !errors.Is(err, impl.ErrDialogLimit) {
		t.Fatalf("Admit past the dialog limit error = %v, want ErrDialogLimit", err)
	}
	if got := tbl.ActiveCount(); got != 2 {
		t.Fatalf("ActiveCount after a rejected Admit = %d, want 2", got)
	}
	stats := tbl.Stats()
	if stats.Active != 2 || stats.Rejected != 1 {
		t.Fatalf("Stats after a rejected Admit = %+v, want 2 active and 1 rejection", stats)
	}

	mustAdmit(t, tbl, "dialog-a", impl.MethodBye)
	if got := tbl.ActiveCount(); got != 2 {
		t.Fatalf("ActiveCount after an idempotent Admit at the limit = %d, want 2", got)
	}
	list := tbl.List()
	if len(list) != 2 || list[0] != "dialog-a" || list[1] != "dialog-b" {
		t.Fatalf("List after a rejected Admit = %v, want [dialog-a dialog-b]", list)
	}
}

func TestTerminateBlocksFurtherRequests(t *testing.T) {
	tbl := newTable(t, 3, 10)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-a", 20)

	if !tbl.IsTombstone("dialog-a") {
		t.Fatal("IsTombstone(dialog-a) is false right after Terminate")
	}
	if got := tbl.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount after Terminate = %d, want 0", got)
	}
	if got := tbl.TombstoneCount(); got != 1 {
		t.Fatalf("TombstoneCount after Terminate = %d, want 1", got)
	}

	if err := tbl.Admit("dialog-a", impl.MethodBye); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("Admit of a terminated dialog error = %v, want ErrDialogTerminated", err)
	}
	if err := tbl.Terminate("dialog-a", 21); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("second Terminate error = %v, want ErrDialogTerminated", err)
	}
	if err := tbl.Terminate("dialog-missing", 21); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("Terminate of an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	stats := tbl.Stats()
	if stats.Active != 0 || stats.Tombstones != 1 || stats.Rejected != 3 {
		t.Fatalf("Stats after three refusals = %+v, want 0 active, 1 tombstone and 3 rejections", stats)
	}
}

func TestTombstonesDoNotConsumeActiveQuota(t *testing.T) {
	tbl := newTable(t, 3, 100)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustAdmit(t, tbl, "dialog-b", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-b", 10)

	mustAdmit(t, tbl, "dialog-c", impl.MethodInvite)
	mustAdmit(t, tbl, "dialog-d", impl.MethodInvite)
	if active, limit := tbl.Usage(); active != 3 || limit != 3 {
		t.Fatalf("Usage with one tombstone held = (%d, %d), want (3, 3)", active, limit)
	}
	if tbl.ActiveCount() != 3 || tbl.TombstoneCount() != 1 {
		t.Fatalf("counts with one tombstone held = %d active and %d tombstones, want 3 and 1",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}

	if err := tbl.Admit("dialog-e", impl.MethodInvite); !errors.Is(err, impl.ErrDialogLimit) {
		t.Fatalf("Admit with the active quota full error = %v, want ErrDialogLimit", err)
	}
	if tbl.ActiveCount() != 3 || tbl.TombstoneCount() != 1 {
		t.Fatalf("counts after the quota rejection = %d active and %d tombstones, want 3 and 1",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
}

func TestExpireBoundaryAtLogicalTick(t *testing.T) {
	tbl := newTable(t, 4, 5)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-a", 10)
	if !tbl.IsTombstone("dialog-a") {
		t.Fatal("IsTombstone(dialog-a) is false inside the retention window")
	}
	if removed := tbl.Expire(14); removed != 0 {
		t.Fatalf("Expire one tick before the window end = %d, want 0", removed)
	}
	if !tbl.IsTombstone("dialog-a") {
		t.Fatal("IsTombstone(dialog-a) turned false before the window end")
	}

	if removed := tbl.Expire(15); removed != 1 {
		t.Fatalf("Expire at the exact window end = %d, want 1", removed)
	}
	if tbl.IsTombstone("dialog-a") {
		t.Fatal("IsTombstone(dialog-a) is still true after the exact window end")
	}
	if got := tbl.TombstoneCount(); got != 0 {
		t.Fatalf("TombstoneCount after the exact window end = %d, want 0", got)
	}
	stats := tbl.Stats()
	if stats.Expired != 1 || stats.Tombstones != 0 {
		t.Fatalf("Stats after the exact window end = %+v, want 1 expired and 0 tombstones", stats)
	}
}

func TestExpireReleasesOnlyDueTombstones(t *testing.T) {
	tbl := newTable(t, 3, 4)
	mustAdmit(t, tbl, "dialog-live", impl.MethodInvite)
	mustAdmit(t, tbl, "dialog-gone", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-gone", 50)
	mustAdmit(t, tbl, "dialog-late", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-late", 60)

	if tbl.ActiveCount() != 1 || tbl.TombstoneCount() != 2 {
		t.Fatalf("counts before Expire = %d active and %d tombstones, want 1 and 2",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
	if removed := tbl.Expire(54); removed != 1 {
		t.Fatalf("Expire at the first window end = %d, want 1", removed)
	}
	if tbl.IsTombstone("dialog-gone") {
		t.Fatal("IsTombstone(dialog-gone) is true after its window ended")
	}
	if !tbl.IsTombstone("dialog-late") {
		t.Fatal("IsTombstone(dialog-late) turned false before its window ended")
	}
	if tbl.ActiveCount() != 1 || tbl.TombstoneCount() != 1 {
		t.Fatalf("counts after Expire = %d active and %d tombstones, want 1 and 1",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
	list := tbl.List()
	if len(list) != 2 || list[0] != "dialog-late" || list[1] != "dialog-live" {
		t.Fatalf("List after Expire = %v, want [dialog-late dialog-live]", list)
	}
}

func TestBranchesOfOneCallIDIndependent(t *testing.T) {
	tbl := newTable(t, 3, 20)
	mustAdmit(t, tbl, "call-7;branch-a", impl.MethodInvite)
	mustAdmit(t, tbl, "call-7;branch-b", impl.MethodInvite)
	if got := tbl.ActiveCount(); got != 2 {
		t.Fatalf("ActiveCount of two branches = %d, want 2", got)
	}

	mustTerminate(t, tbl, "call-7;branch-b", 5)
	if tbl.ActiveCount() != 1 || tbl.TombstoneCount() != 1 {
		t.Fatalf("counts after terminating one branch = %d active and %d tombstones, want 1 and 1",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
	mustAdmit(t, tbl, "call-7;branch-a", impl.MethodBye)
	if err := tbl.Admit("call-7;branch-b", impl.MethodBye); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("Admit of the terminated branch error = %v, want ErrDialogTerminated", err)
	}
	mustAdmit(t, tbl, "call-7;branch-c", impl.MethodInvite)
	if tbl.ActiveCount() != 2 || tbl.TombstoneCount() != 1 {
		t.Fatalf("counts after opening a third branch = %d active and %d tombstones, want 2 and 1",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
}

func TestUsageMatchesActiveAndTombstoneCounts(t *testing.T) {
	tbl := newTable(t, 5, 6)
	for _, id := range []string{"dialog-1", "dialog-2", "dialog-3"} {
		mustAdmit(t, tbl, id, impl.MethodInvite)
	}
	mustTerminate(t, tbl, "dialog-2", 1)
	mustTerminate(t, tbl, "dialog-3", 2)

	active, limit := tbl.Usage()
	if limit != 5 {
		t.Fatalf("Usage limit = %d, want 5", limit)
	}
	if active != tbl.ActiveCount() {
		t.Fatalf("Usage active = %d but ActiveCount = %d", active, tbl.ActiveCount())
	}
	if active != 1 {
		t.Fatalf("Usage active = %d, want 1", active)
	}
	if got := tbl.TombstoneCount(); got != 2 {
		t.Fatalf("TombstoneCount = %d, want 2", got)
	}
	stats := tbl.Stats()
	if stats.Active != 1 || stats.Tombstones != 2 {
		t.Fatalf("Stats = %+v, want 1 active and 2 tombstones", stats)
	}
}

func TestSnapshotRestoreKeepsTombstoneExpiry(t *testing.T) {
	tbl := newTable(t, 4, 5)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustAdmit(t, tbl, "dialog-b", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-b", 10)

	snap, err := tbl.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Active) != 1 || snap.Active[0] != "dialog-a" {
		t.Fatalf("snapshot active set = %v, want [dialog-a]", snap.Active)
	}
	if len(snap.Tombstones) != 1 || snap.Tombstones[0] != "dialog-b" {
		t.Fatalf("snapshot tombstone set = %v, want [dialog-b]", snap.Tombstones)
	}
	if expiry, ok := snap.Expires["dialog-b"]; !ok || expiry != 15 {
		t.Fatalf("snapshot expiry of dialog-b = (%d, %v), want (15, true)", expiry, ok)
	}
	if snap.Limit != 4 {
		t.Fatalf("snapshot limit = %d, want 4", snap.Limit)
	}

	restored := newTable(t, 1, 1)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if restored.ActiveCount() != 1 || restored.TombstoneCount() != 1 {
		t.Fatalf("restored counts = %d active and %d tombstones, want 1 and 1",
			restored.ActiveCount(), restored.TombstoneCount())
	}
	if !restored.IsTombstone("dialog-b") {
		t.Fatal("restored table lost the retained tombstone")
	}
	if active, limit := restored.Usage(); active != 1 || limit != 4 {
		t.Fatalf("restored Usage = (%d, %d), want (1, 4)", active, limit)
	}
	mustAdmit(t, restored, "dialog-a", impl.MethodAck)

	if removed := restored.Expire(14); removed != 0 {
		t.Fatalf("restored Expire one tick early = %d, want 0", removed)
	}
	if !restored.IsTombstone("dialog-b") {
		t.Fatal("restored tombstone expired before its original expiry tick")
	}
	if removed := restored.Expire(15); removed != 1 {
		t.Fatalf("restored Expire at the original expiry tick = %d, want 1", removed)
	}
	if restored.IsTombstone("dialog-b") {
		t.Fatal("restored tombstone survived its original expiry tick")
	}
	if got := restored.ActiveCount(); got != 1 {
		t.Fatalf("restored ActiveCount after Expire = %d, want 1", got)
	}
}

func TestRestoreRejectsMalformedSnapshotAndIsIdempotent(t *testing.T) {
	tbl := newTable(t, 3, 4)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)

	bad := []impl.Snapshot{
		{Active: nil, Tombstones: nil, Expires: nil, Limit: 0},
		{Active: []string{"x", "y"}, Tombstones: nil, Expires: nil, Limit: 1},
		{Active: []string{"x", "x"}, Tombstones: nil, Expires: nil, Limit: 2},
		{Active: []string{"x"}, Tombstones: []string{"x"}, Expires: map[string]int64{"x": 5}, Limit: 2},
		{Active: nil, Tombstones: []string{"y"}, Expires: nil, Limit: 2},
		{Active: nil, Tombstones: []string{"y"}, Expires: map[string]int64{"y": 5, "z": 6}, Limit: 2},
		{Active: nil, Tombstones: []string{"y", "y"}, Expires: map[string]int64{"y": 5}, Limit: 2},
		{Active: nil, Tombstones: []string{""}, Expires: map[string]int64{"": 5}, Limit: 2},
	}
	for i, snap := range bad {
		if err := tbl.Restore(snap); !errors.Is(err, impl.ErrInvalidSnapshot) {
			t.Fatalf("Restore of malformed snapshot %d error = %v, want ErrInvalidSnapshot", i, err)
		}
	}
	if tbl.ActiveCount() != 1 || tbl.TombstoneCount() != 0 {
		t.Fatalf("state after rejected Restores = %d active and %d tombstones, want 1 and 0",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
	mustAdmit(t, tbl, "dialog-a", impl.MethodAck)

	good := impl.Snapshot{
		Active:     []string{"dialog-a", "dialog-c"},
		Tombstones: []string{"dialog-b"},
		Expires:    map[string]int64{"dialog-b": 9},
		Limit:      2,
	}
	if err := tbl.Restore(good); err != nil {
		t.Fatalf("Restore of a valid snapshot failed: %v", err)
	}
	if tbl.ActiveCount() != 2 || tbl.TombstoneCount() != 1 {
		t.Fatalf("counts after Restore = %d active and %d tombstones, want 2 and 1",
			tbl.ActiveCount(), tbl.TombstoneCount())
	}
	if !tbl.IsTombstone("dialog-b") {
		t.Fatal("Restore lost the tombstone dialog-b")
	}
	if err := tbl.Restore(good); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	stats := tbl.Stats()
	if stats.Active != 2 || stats.Tombstones != 1 {
		t.Fatalf("counts after repeated Restore = %+v, want 2 active and 1 tombstone", stats)
	}
}

func TestConcurrentAdmitsRespectLimit(t *testing.T) {
	tbl := newTable(t, 4, 10)
	const workers = 16

	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs <- tbl.Admit("dialog-"+strconv.Itoa(i), impl.MethodInvite)
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)

	granted := 0
	for err := range errs {
		switch {
		case err == nil:
			granted++
		case errors.Is(err, impl.ErrDialogLimit):
		default:
			t.Fatalf("concurrent Admit error = %v, want nil or ErrDialogLimit", err)
		}
	}
	if granted != 4 {
		t.Fatalf("concurrent Admits granted = %d, want 4", granted)
	}
	if got := tbl.ActiveCount(); got != 4 {
		t.Fatalf("ActiveCount after concurrent Admits = %d, want 4", got)
	}
	if got := tbl.TombstoneCount(); got != 0 {
		t.Fatalf("TombstoneCount after concurrent Admits = %d, want 0", got)
	}
}

func TestConcurrentTerminateAndAdmitAtomic(t *testing.T) {
	tbl := newTable(t, 4, 10)
	mustAdmit(t, tbl, "dialog-race", impl.MethodInvite)
	const callers = 8

	start := make(chan struct{})
	results := make(chan error, callers+1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		results <- tbl.Terminate("dialog-race", 7)
	}()
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- tbl.Admit("dialog-race", impl.MethodBye)
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	for err := range results {
		if err == nil || errors.Is(err, impl.ErrDialogTerminated) {
			continue
		}
		t.Fatalf("concurrent request error = %v, want nil or ErrDialogTerminated", err)
	}
	if !tbl.IsTombstone("dialog-race") {
		t.Fatal("the dialog is not a tombstone after the concurrent Terminate")
	}
	if got := tbl.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount after the concurrent Terminate = %d, want 0", got)
	}
	if got := tbl.TombstoneCount(); got != 1 {
		t.Fatalf("TombstoneCount after the concurrent Terminate = %d, want 1", got)
	}
}

func TestRepeatedTerminateKeepsOriginalExpiry(t *testing.T) {
	tbl := newTable(t, 2, 8)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-a", 3)

	if err := tbl.Terminate("dialog-a", 4); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("second Terminate error = %v, want ErrDialogTerminated", err)
	}
	if err := tbl.Terminate("dialog-missing", 4); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("Terminate of an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	stats := tbl.Stats()
	if stats.Active != 0 || stats.Tombstones != 1 || stats.Expired != 0 || stats.Rejected != 2 {
		t.Fatalf("Stats after the refused requests = %+v, want 1 tombstone and 2 rejections", stats)
	}
	if removed := tbl.Expire(11); removed != 1 {
		t.Fatalf("Expire at the first termination expiry = %d, want 1", removed)
	}
	if got := tbl.TombstoneCount(); got != 0 {
		t.Fatalf("TombstoneCount after the first termination expiry = %d, want 0", got)
	}
	if got := tbl.Stats().Expired; got != 1 {
		t.Fatalf("Expired count = %d, want 1", got)
	}
}

func TestExpireIsIdempotent(t *testing.T) {
	tbl := newTable(t, 3, 5)
	mustAdmit(t, tbl, "dialog-a", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-a", 10)
	mustAdmit(t, tbl, "dialog-b", impl.MethodInvite)
	mustTerminate(t, tbl, "dialog-b", 12)

	if removed := tbl.Expire(15); removed != 1 {
		t.Fatalf("first Expire = %d, want 1", removed)
	}
	if removed := tbl.Expire(15); removed != 0 {
		t.Fatalf("second Expire at the same tick = %d, want 0", removed)
	}
	if tbl.IsTombstone("dialog-a") {
		t.Fatal("IsTombstone(dialog-a) is true after its window ended")
	}
	if !tbl.IsTombstone("dialog-b") {
		t.Fatal("IsTombstone(dialog-b) turned false before its window ended")
	}
	if got := tbl.TombstoneCount(); got != 1 {
		t.Fatalf("TombstoneCount after the first Expire = %d, want 1", got)
	}
	if removed := tbl.Expire(17); removed != 1 {
		t.Fatalf("Expire at the second window end = %d, want 1", removed)
	}
	if removed := tbl.Expire(1000); removed != 0 {
		t.Fatalf("Expire long after every window = %d, want 0", removed)
	}
	stats := tbl.Stats()
	if stats.Active != 0 || stats.Tombstones != 0 || stats.Expired != 2 {
		t.Fatalf("Stats after all tombstones expired = %+v, want 0 active, 0 tombstones and 2 expired", stats)
	}
}
