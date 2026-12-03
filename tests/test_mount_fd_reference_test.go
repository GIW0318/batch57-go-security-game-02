package task

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-sys-19"
)

func newRef(t *testing.T) *impl.MountFdReference {
	t.Helper()
	m := impl.NewMountFdReference()
	if m == nil {
		t.Fatal("NewMountFdReference returned nil")
	}
	return m
}

func mustContext(t *testing.T, m *impl.MountFdReference, id string) {
	t.Helper()
	if err := m.NewContext(id); err != nil {
		t.Fatalf("NewContext(%q) failed: %v", id, err)
	}
}

func mustOpenContext(t *testing.T, m *impl.MountFdReference, id, source, fstype string) {
	t.Helper()
	mustContext(t, m, id)
	if err := m.Open(id, source, fstype); err != nil {
		t.Fatalf("Open(%q, %q, %q) failed: %v", id, source, fstype, err)
	}
}

func mustRegister(t *testing.T, m *impl.MountFdReference, path, kind string) int {
	t.Helper()
	fd, err := m.RegisterFd(path, kind)
	if err != nil {
		t.Fatalf("RegisterFd(%q, %q) failed: %v", path, kind, err)
	}
	if fd <= 0 {
		t.Fatalf("RegisterFd(%q, %q) returned non-positive number %d", path, kind, fd)
	}
	return fd
}

func findParam(params []impl.Param, key string) (impl.Param, bool) {
	for _, p := range params {
		if p.Key == key {
			return p, true
		}
	}
	return impl.Param{}, false
}

func findContextSnapshot(snap impl.Snapshot, id string) (impl.ContextSnapshot, bool) {
	for _, c := range snap.Contexts {
		if c.ID == id {
			return c, true
		}
	}
	return impl.ContextSnapshot{}, false
}

func TestNewContextAndOpenMoveToParamsPhase(t *testing.T) {
	m := newRef(t)
	mustContext(t, m, "ctx-a")
	if err := m.Open("ctx-a", "/dev/sda1", "ext4"); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	stats := m.Stats()
	if stats.Contexts != 1 || stats.Open != 1 {
		t.Fatalf("Stats after Open = %+v, want one context in the params phase", stats)
	}
	if err := m.Open("ctx-a", "/dev/sda2", "xfs"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("repeated Open error = %v, want ErrBadPhase", err)
	}
	if err := m.NewContext("ctx-a"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("repeated NewContext error = %v, want ErrBadPhase", err)
	}
}

func TestUnknownContextReportsNotFound(t *testing.T) {
	m := newRef(t)
	if err := m.SetFd("ghost", "file:source", 3); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("SetFd on an unknown context error = %v, want ErrContextNotFound", err)
	}
	if err := m.SetString("ghost", "mode", "ro"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("SetString on an unknown context error = %v, want ErrContextNotFound", err)
	}
	if err := m.Create("ghost"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("Create on an unknown context error = %v, want ErrContextNotFound", err)
	}
	if err := m.Attach("ghost", "/mnt/root"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("Attach on an unknown context error = %v, want ErrContextNotFound", err)
	}
	if err := m.ReleaseFd("ghost", "file:source"); !errors.Is(err, impl.ErrContextNotFound) {
		t.Fatalf("ReleaseFd on an unknown context error = %v, want ErrContextNotFound", err)
	}
	if params := m.Params("ghost"); len(params) != 0 {
		t.Fatalf("Params of an unknown context = %v, want none", params)
	}
}

func TestRegisterFdReturnsDistinctDescriptors(t *testing.T) {
	m := newRef(t)
	first := mustRegister(t, m, "/srv/payload.bin", impl.KindFile)
	second := mustRegister(t, m, "/srv/tree", impl.KindDir)
	if first == second {
		t.Fatalf("RegisterFd returned the same number %d twice", first)
	}
	if got := m.RefCount(first); got != 0 {
		t.Fatalf("RefCount of a fresh descriptor = %d, want 0", got)
	}
	if got := m.RefCount(second); got != 0 {
		t.Fatalf("RefCount of a fresh descriptor = %d, want 0", got)
	}
	stats := m.Stats()
	if stats.Fds != 2 || stats.Refs != 0 {
		t.Fatalf("Stats after two registrations = %+v, want two descriptors and no references", stats)
	}
}

func TestSetFdTakesReferenceAtWriteTime(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	fd := mustRegister(t, m, "/srv/data", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd failed: %v", err)
	}
	if got := m.RefCount(fd); got != 1 {
		t.Fatalf("RefCount right after SetFd = %d, want 1", got)
	}
	params := m.Params("ctx-a")
	if len(params) != 1 {
		t.Fatalf("Params after SetFd = %v, want exactly one entry", params)
	}
	p := params[0]
	if p.Key != "file:source" || p.Kind != impl.KindFile || p.Value != "/srv/data" || p.FD != fd || p.Released {
		t.Fatalf("stored descriptor parameter = %+v, want file:source pointing at /srv/data", p)
	}
	if stats := m.Stats(); stats.Refs != 1 {
		t.Fatalf("Stats after SetFd = %+v, want one outstanding reference", stats)
	}
}

func TestSetFdRejectsClosedDescriptor(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	fd := mustRegister(t, m, "/srv/closed", impl.KindFile)
	if err := m.CallerClose(fd); err != nil {
		t.Fatalf("CallerClose failed: %v", err)
	}
	if err := m.SetFd("ctx-a", "file:source", fd); !errors.Is(err, impl.ErrFdClosed) {
		t.Fatalf("SetFd with a closed descriptor error = %v, want ErrFdClosed", err)
	}
	if params := m.Params("ctx-a"); len(params) != 0 {
		t.Fatalf("Params after rejected SetFd = %v, want none", params)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after rejected SetFd = %d, want 0", got)
	}
}

func TestSetFdRejectsKindMismatch(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	dirFd := mustRegister(t, m, "/srv/tree", impl.KindDir)
	if err := m.SetFd("ctx-a", "file:source", dirFd); !errors.Is(err, impl.ErrFdTypeMismatch) {
		t.Fatalf("SetFd with a directory under a file key error = %v, want ErrFdTypeMismatch", err)
	}
	sockFd := mustRegister(t, m, "/run/app.sock", impl.KindSocket)
	if err := m.SetFd("ctx-a", "dir:upper", sockFd); !errors.Is(err, impl.ErrFdTypeMismatch) {
		t.Fatalf("SetFd with a socket under a directory key error = %v, want ErrFdTypeMismatch", err)
	}
	if params := m.Params("ctx-a"); len(params) != 0 {
		t.Fatalf("Params after rejected SetFd = %v, want none", params)
	}
	if got := m.RefCount(dirFd); got != 0 {
		t.Fatalf("RefCount of the rejected directory = %d, want 0", got)
	}
	if got := m.RefCount(sockFd); got != 0 {
		t.Fatalf("RefCount of the rejected socket = %d, want 0", got)
	}
}

func TestParamsRequireOpenPhase(t *testing.T) {
	m := newRef(t)
	mustContext(t, m, "ctx-a")
	fd := mustRegister(t, m, "/srv/data", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("SetFd before Open error = %v, want ErrBadPhase", err)
	}
	if err := m.SetString("ctx-a", "mode", "ro"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("SetString before Open error = %v, want ErrBadPhase", err)
	}
	if err := m.Open("ctx-a", "/dev/sda1", "ext4"); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	if err := m.SetString("ctx-a", "mode", "ro"); err != nil {
		t.Fatalf("SetString after Open failed: %v", err)
	}
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd after Open failed: %v", err)
	}
	if err := m.Create("ctx-a"); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := m.SetString("ctx-a", "mode", "rw"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("SetString after Create error = %v, want ErrBadPhase", err)
	}
	if err := m.SetFd("ctx-a", "file:source", fd); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("SetFd after Create error = %v, want ErrBadPhase", err)
	}
}

func TestCreateReleasesContextReference(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	fd := mustRegister(t, m, "/srv/payload", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd failed: %v", err)
	}
	if err := m.SetString("ctx-a", "mode", "rw"); err != nil {
		t.Fatalf("SetString failed: %v", err)
	}
	if err := m.Create("ctx-a"); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after Create = %d, want 0", got)
	}
	p, ok := findParam(m.Params("ctx-a"), "file:source")
	if !ok {
		t.Fatal("the descriptor parameter disappeared after Create")
	}
	if !p.Released || p.Value != "/srv/payload" || p.FD != fd {
		t.Fatalf("descriptor parameter after Create = %+v, want a released reference to /srv/payload", p)
	}
	if err := m.Create("ctx-a"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("second Create error = %v, want ErrBadPhase", err)
	}
	stats := m.Stats()
	if stats.Created != 1 || stats.Open != 0 || stats.Refs != 0 {
		t.Fatalf("Stats after Create = %+v, want one created context and no references", stats)
	}
}

func TestCreateFailsAfterReleaseAndCanBeRetried(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	fd := mustRegister(t, m, "/srv/payload", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd failed: %v", err)
	}
	if err := m.ReleaseFd("ctx-a", "file:source"); err != nil {
		t.Fatalf("ReleaseFd failed: %v", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after ReleaseFd = %d, want 0", got)
	}
	if err := m.Create("ctx-a"); !errors.Is(err, impl.ErrFdClosed) {
		t.Fatalf("Create after the reference was released error = %v, want ErrFdClosed", err)
	}
	stats := m.Stats()
	if stats.Created != 0 || stats.Open != 1 {
		t.Fatalf("Stats after failed Create = %+v, want the context to stay in the params phase", stats)
	}
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd for retry failed: %v", err)
	}
	if got := m.RefCount(fd); got != 1 {
		t.Fatalf("RefCount after retry SetFd = %d, want 1", got)
	}
	if err := m.Create("ctx-a"); err != nil {
		t.Fatalf("Create after retry failed: %v", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after retried Create = %d, want 0", got)
	}
}

func TestAttachRequiresCreatedContext(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	if err := m.SetString("ctx-a", "mode", "rw"); err != nil {
		t.Fatalf("SetString failed: %v", err)
	}
	if err := m.Attach("ctx-a", "/mnt/root"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Attach before Create error = %v, want ErrBadPhase", err)
	}
	if err := m.Create("ctx-a"); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := m.Attach("ctx-a", ""); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Attach with a blank target error = %v, want ErrBadPhase", err)
	}
	stats := m.Stats()
	if stats.Created != 1 || stats.Mounted != 0 {
		t.Fatalf("Stats after failed Attach = %+v, want the context to stay created", stats)
	}
	if err := m.Attach("ctx-a", "/mnt/root"); err != nil {
		t.Fatalf("Attach failed: %v", err)
	}
	stats = m.Stats()
	if stats.Mounted != 1 || stats.Created != 0 {
		t.Fatalf("Stats after Attach = %+v, want one mounted context", stats)
	}
	if err := m.SetString("ctx-a", "mode", "ro"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("SetString after Attach error = %v, want ErrBadPhase", err)
	}
	if err := m.Attach("ctx-a", "/mnt/other"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("second Attach error = %v, want ErrBadPhase", err)
	}
}

func TestReleaseFdIsIdempotent(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	fd := mustRegister(t, m, "/srv/data", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd failed: %v", err)
	}
	if err := m.ReleaseFd("ctx-a", "file:source"); err != nil {
		t.Fatalf("first ReleaseFd failed: %v", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after first ReleaseFd = %d, want 0", got)
	}
	if err := m.ReleaseFd("ctx-a", "file:source"); err != nil {
		t.Fatalf("second ReleaseFd failed: %v, want a successful no-op", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after second ReleaseFd = %d, want 0", got)
	}
	if err := m.ReleaseFd("ctx-a", "file:source"); err != nil {
		t.Fatalf("third ReleaseFd failed: %v, want a successful no-op", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after third ReleaseFd = %d, want 0", got)
	}
}

func TestRepeatedCallerCloseIsDoubleRelease(t *testing.T) {
	m := newRef(t)
	fd := mustRegister(t, m, "/srv/data", impl.KindFile)
	if err := m.CallerClose(fd); err != nil {
		t.Fatalf("first CallerClose failed: %v", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after first CallerClose = %d, want 0", got)
	}
	if err := m.CallerClose(fd); !errors.Is(err, impl.ErrDoubleRelease) {
		t.Fatalf("second CallerClose error = %v, want ErrDoubleRelease", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after second CallerClose = %d, want 0", got)
	}
	if err := m.CallerClose(9999); !errors.Is(err, impl.ErrFdClosed) {
		t.Fatalf("CallerClose on an unknown descriptor error = %v, want ErrFdClosed", err)
	}
}

func TestCallerCloseKeepsTakenReference(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	fd := mustRegister(t, m, "/srv/data", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd failed: %v", err)
	}
	if err := m.CallerClose(fd); err != nil {
		t.Fatalf("CallerClose failed: %v", err)
	}
	if got := m.RefCount(fd); got != 1 {
		t.Fatalf("RefCount after CallerClose = %d, want the taken reference to stay at 1", got)
	}
	p, ok := findParam(m.Params("ctx-a"), "file:source")
	if !ok || p.Value != "/srv/data" || p.Released {
		t.Fatalf("stored parameter after CallerClose = %+v/%v, want the untouched /srv/data reference", p, ok)
	}
	if err := m.SetFd("ctx-a", "file:other", fd); !errors.Is(err, impl.ErrFdClosed) {
		t.Fatalf("SetFd on a descriptor the caller closed error = %v, want ErrFdClosed", err)
	}
	if err := m.ReleaseFd("ctx-a", "file:source"); err != nil {
		t.Fatalf("ReleaseFd after CallerClose failed: %v", err)
	}
	if got := m.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after ReleaseFd = %d, want 0", got)
	}
}

func TestSnapshotRestoreRoundTripAndRejectsInvalid(t *testing.T) {
	m := newRef(t)
	mustOpenContext(t, m, "ctx-a", "/dev/sda1", "ext4")
	if err := m.SetString("ctx-a", "mode", "ro"); err != nil {
		t.Fatalf("SetString failed: %v", err)
	}
	fd := mustRegister(t, m, "/srv/data", impl.KindFile)
	if err := m.SetFd("ctx-a", "file:source", fd); err != nil {
		t.Fatalf("SetFd failed: %v", err)
	}
	mustOpenContext(t, m, "ctx-b", "/dev/sdb1", "xfs")
	if err := m.Create("ctx-b"); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := m.Attach("ctx-b", "/mnt/b"); err != nil {
		t.Fatalf("Attach failed: %v", err)
	}

	snap := m.Snapshot()
	if len(snap.Contexts) != 2 || len(snap.Fds) != 1 {
		t.Fatalf("snapshot holds %d contexts and %d descriptors, want 2 and 1", len(snap.Contexts), len(snap.Fds))
	}
	if snap.Fds[0].RefCount != 1 || snap.Fds[0].Path != "/srv/data" {
		t.Fatalf("descriptor snapshot = %+v, want one reference to /srv/data", snap.Fds[0])
	}
	ctxSnap, ok := findContextSnapshot(snap, "ctx-a")
	if !ok || ctxSnap.Phase != impl.PhaseParams || len(ctxSnap.Params) != 2 {
		t.Fatalf("context snapshot = %+v/%v, want two parameters in the params phase", ctxSnap, ok)
	}

	restored := newRef(t)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if got := restored.RefCount(fd); got != 1 {
		t.Fatalf("restored RefCount = %d, want 1", got)
	}
	if params := restored.Params("ctx-a"); len(params) != 2 {
		t.Fatalf("restored params = %v, want two entries", params)
	}
	if err := restored.Create("ctx-a"); err != nil {
		t.Fatalf("Create after Restore failed: %v", err)
	}
	if got := restored.RefCount(fd); got != 0 {
		t.Fatalf("RefCount after restored Create = %d, want 0", got)
	}
	if err := restored.Attach("ctx-b", "/mnt/b2"); !errors.Is(err, impl.ErrBadPhase) {
		t.Fatalf("Attach on a restored mounted context error = %v, want ErrBadPhase", err)
	}
	stats := restored.Stats()
	if stats.Created != 1 || stats.Mounted != 1 || stats.Open != 0 {
		t.Fatalf("Stats after restored operations = %+v, want one created and one mounted context", stats)
	}

	before := restored.Stats()
	negative := snap
	negative.Fds = []impl.FdSnapshot{{FD: fd, Path: "/srv/data", Kind: impl.KindFile, CallerOpen: true, RefCount: -1}}
	if err := restored.Restore(negative); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a negative reference count error = %v, want ErrInvalidSnapshot", err)
	}
	if after := restored.Stats(); after != before {
		t.Fatalf("Stats changed after a rejected Restore: before %+v, after %+v", before, after)
	}

	duplicate := impl.Snapshot{
		NextFD: 10,
		Fds: []impl.FdSnapshot{
			{FD: 3, Path: "/srv/a", Kind: impl.KindFile, CallerOpen: true, RefCount: 1},
			{FD: 4, Path: "/srv/b", Kind: impl.KindFile, CallerOpen: true, RefCount: 1},
		},
		Contexts: []impl.ContextSnapshot{
			{
				ID:     "ctx-dup",
				Phase:  impl.PhaseParams,
				Source: "/dev/sdc1",
				FSType: "ext4",
				Params: []impl.Param{
					{Key: "file:source", Kind: impl.KindFile, Value: "/srv/a", FD: 3},
					{Key: "file:source", Kind: impl.KindFile, Value: "/srv/b", FD: 4},
				},
			},
		},
	}
	if err := restored.Restore(duplicate); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of duplicate parameter keys error = %v, want ErrInvalidSnapshot", err)
	}
	if after := restored.Stats(); after != before {
		t.Fatalf("Stats changed after duplicate-key Restore: before %+v, after %+v", before, after)
	}
}

func TestConcurrentCreateKeepsReferenceCountsWhole(t *testing.T) {
	m := newRef(t)
	const workers = 8
	const reads = 40
	fds := make([]int, workers)
	for i := 0; i < workers; i++ {
		id := fmt.Sprintf("ctx-%d", i)
		mustOpenContext(t, m, id, fmt.Sprintf("/dev/loop%d", i), "ext4")
		fds[i] = mustRegister(t, m, fmt.Sprintf("/srv/data-%d", i), impl.KindFile)
		if err := m.SetFd(id, "file:source", fds[i]); err != nil {
			t.Fatalf("SetFd(%q) failed: %v", id, err)
		}
	}

	start := make(chan struct{})
	errs := make(chan error, workers)
	observed := make(chan int, workers*reads)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs <- m.Create(fmt.Sprintf("ctx-%d", i))
		}(i)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(fd int) {
			defer wg.Done()
			<-start
			for j := 0; j < reads; j++ {
				observed <- m.RefCount(fd)
			}
		}(fds[i])
	}
	close(start)
	wg.Wait()
	close(errs)
	close(observed)

	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Create failed: %v", err)
		}
	}
	for got := range observed {
		if got < 0 || got > 1 {
			t.Fatalf("RefCount observed %d, want only 0 or 1 for a single reference", got)
		}
	}
	for i := 0; i < workers; i++ {
		if got := m.RefCount(fds[i]); got != 0 {
			t.Fatalf("RefCount of descriptor %d after concurrent creates = %d, want 0", fds[i], got)
		}
	}
	stats := m.Stats()
	if stats.Created != workers || stats.Refs != 0 {
		t.Fatalf("Stats after concurrent creates = %+v, want %d created contexts and no references", stats, workers)
	}
}
