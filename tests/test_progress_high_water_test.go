package task

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-other-21"
)

func newMirror(t *testing.T, devices []string, maxMappings int) *impl.ProgressHighWater {
	t.Helper()
	p := impl.NewProgressHighWater(devices, maxMappings)
	if p == nil {
		t.Fatal("NewProgressHighWater returned nil")
	}
	return p
}

func mustMap(t *testing.T, p *impl.ProgressHighWater, device, milestone, canonical string) {
	t.Helper()
	if err := p.Map(device, milestone, canonical); err != nil {
		t.Fatalf("Map(%q, %q, %q) failed: %v", device, milestone, canonical, err)
	}
}

func mustReport(t *testing.T, p *impl.ProgressHighWater, device, milestone string, value int, seq int64) {
	t.Helper()
	if err := p.Report(device, milestone, value, seq); err != nil {
		t.Fatalf("Report(%q, %q, %d, %d) failed: %v", device, milestone, value, seq, err)
	}
}

func mustCanonical(t *testing.T, p *impl.ProgressHighWater, name string) impl.Progress {
	t.Helper()
	progress, err := p.Canonical(name)
	if err != nil {
		t.Fatalf("Canonical(%q) failed: %v", name, err)
	}
	return progress
}

func requireProgress(t *testing.T, got impl.Progress, value int, reached bool, updatedBy string) {
	t.Helper()
	if got.Value != value || got.Reached != reached || got.UpdatedBy != updatedBy {
		t.Fatalf("progress = %+v, want value %d, reached %t, updated by %q", got, value, reached, updatedBy)
	}
}

func requireView(t *testing.T, p *impl.ProgressHighWater, device string, lastSeq int64, want map[string]int) {
	t.Helper()
	view, err := p.DeviceView(device)
	if err != nil {
		t.Fatalf("DeviceView(%q) failed: %v", device, err)
	}
	if view.LastSeq != lastSeq {
		t.Fatalf("DeviceView(%q).LastSeq = %d, want %d", device, view.LastSeq, lastSeq)
	}
	if len(view.Values) != len(want) {
		t.Fatalf("DeviceView(%q).Values = %v, want %v", device, view.Values, want)
	}
	for milestone, value := range want {
		have, ok := view.Values[milestone]
		if !ok || have != value {
			t.Fatalf("DeviceView(%q).Values[%q] = %d (present %t), want %d", device, milestone, have, ok, value)
		}
	}
}

func TestConstructionRegistersDevices(t *testing.T) {
	p := newMirror(t, []string{"handheld", "console", "cloud"}, 8)
	stats := p.Stats()
	if stats.Devices != 3 || stats.Mappings != 0 {
		t.Fatalf("Stats after construction = %+v, want three devices and no mapping", stats)
	}
	if stats.Accepted != 0 || stats.Ignored != 0 || stats.Rejected != 0 {
		t.Fatalf("Stats after construction = %+v, want zero report counters", stats)
	}
	if p.Revision() != 0 {
		t.Fatalf("Revision() = %d after construction, want 0", p.Revision())
	}
	requireView(t, p, "handheld", 0, map[string]int{})
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 0, false, "")
	unlocked, err := p.Unlocked("chapter-3")
	if err != nil {
		t.Fatalf("Unlocked(chapter-3) failed: %v", err)
	}
	if unlocked {
		t.Fatal("Unlocked(chapter-3) is true before any report")
	}
}

func TestReportUnknownDeviceRejected(t *testing.T) {
	p := newMirror(t, []string{"handheld", "console"}, 8)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	if err := p.Report("powermote", "ms-1", 40, 1); !errors.Is(err, impl.ErrDeviceUnknown) {
		t.Fatalf("Report from an unregistered device error = %v, want ErrDeviceUnknown", err)
	}
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 0, false, "")
	if p.Revision() != 0 {
		t.Fatalf("Revision() = %d after a rejected report, want 0", p.Revision())
	}
	if stats := p.Stats(); stats.Rejected != 1 || stats.Accepted != 0 || stats.Ignored != 0 {
		t.Fatalf("Stats after a rejected report = %+v, want one rejection", stats)
	}
	requireView(t, p, "handheld", 0, map[string]int{})
}

func TestMapIsIdempotentAndConflicts(t *testing.T) {
	p := newMirror(t, []string{"handheld", "console"}, 8)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	if err := p.Map("handheld", "ms-1", "chapter-4"); !errors.Is(err, impl.ErrMappingConflict) {
		t.Fatalf("second mapping of one device milestone error = %v, want ErrMappingConflict", err)
	}
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	if got := p.Stats().Mappings; got != 1 {
		t.Fatalf("Stats().Mappings = %d after a repeated mapping, want 1", got)
	}
	if err := p.Map("powermote", "ms-1", "chapter-3"); !errors.Is(err, impl.ErrDeviceUnknown) {
		t.Fatalf("Map for an unregistered device error = %v, want ErrDeviceUnknown", err)
	}
	mustReport(t, p, "handheld", "ms-1", 40, 1)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 40, false, "handheld")
	requireProgress(t, mustCanonical(t, p, "chapter-4"), 0, false, "")
}

func TestSecondDeviceSharesCanonical(t *testing.T) {
	p := newMirror(t, []string{"handheld", "console"}, 8)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	mustMap(t, p, "console", "milestone-a", "chapter-3")
	if got := p.Stats().Mappings; got != 2 {
		t.Fatalf("Stats().Mappings = %d with two device milestones on one canonical, want 2", got)
	}
	mustReport(t, p, "handheld", "ms-1", 40, 1)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 40, false, "handheld")
	mustReport(t, p, "console", "milestone-a", 70, 1)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 70, false, "console")
	requireView(t, p, "handheld", 1, map[string]int{"ms-1": 40})
	requireView(t, p, "console", 1, map[string]int{"milestone-a": 70})
	if got := p.Stats().Accepted; got != 2 {
		t.Fatalf("Stats().Accepted = %d after two advancing reports, want 2", got)
	}
}

func TestReportUnmappedMilestoneRejected(t *testing.T) {
	p := newMirror(t, []string{"handheld"}, 4)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	if err := p.Report("handheld", "ms-9", 30, 1); !errors.Is(err, impl.ErrMilestoneUnknown) {
		t.Fatalf("Report under an unmapped device milestone error = %v, want ErrMilestoneUnknown", err)
	}
	requireView(t, p, "handheld", 0, map[string]int{})
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 0, false, "")
	if p.Revision() != 0 {
		t.Fatalf("Revision() = %d after a rejected report, want 0", p.Revision())
	}
	if got := p.Stats().Rejected; got != 1 {
		t.Fatalf("Stats().Rejected = %d after a rejected report, want 1", got)
	}
	mustReport(t, p, "handheld", "ms-1", 30, 1)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 30, false, "handheld")
	requireView(t, p, "handheld", 1, map[string]int{"ms-1": 30})
}

func TestReportValueBounds(t *testing.T) {
	p := newMirror(t, []string{"handheld"}, 4)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	if err := p.Report("handheld", "ms-1", -1, 1); !errors.Is(err, impl.ErrInvalidValue) {
		t.Fatalf("Report with a negative value error = %v, want ErrInvalidValue", err)
	}
	if err := p.Report("handheld", "ms-1", impl.MaxProgressValue+1, 2); !errors.Is(err, impl.ErrInvalidValue) {
		t.Fatalf("Report above the maximum value error = %v, want ErrInvalidValue", err)
	}
	if p.Revision() != 0 {
		t.Fatalf("Revision() = %d after two value rejections, want 0", p.Revision())
	}
	if got := p.Stats().Rejected; got != 2 {
		t.Fatalf("Stats().Rejected = %d after two value rejections, want 2", got)
	}
	mustReport(t, p, "handheld", "ms-1", impl.MinProgressValue, 1)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), impl.MinProgressValue, false, "handheld")
	mustReport(t, p, "handheld", "ms-1", impl.MaxProgressValue, 2)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), impl.MaxProgressValue, true, "handheld")
	requireView(t, p, "handheld", 2, map[string]int{"ms-1": impl.MaxProgressValue})
}

func TestReplayKeepsRevisionAndCounters(t *testing.T) {
	p := newMirror(t, []string{"handheld"}, 4)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	mustReport(t, p, "handheld", "ms-1", 40, 7)
	if p.Revision() != 1 {
		t.Fatalf("Revision() = %d after the first accepted report, want 1", p.Revision())
	}
	before := p.Stats()
	if before.Accepted != 1 || before.Ignored != 0 || before.Rejected != 0 {
		t.Fatalf("Stats after the first accepted report = %+v, want one acceptance", before)
	}
	if err := p.Report("handheld", "ms-1", 40, 7); err != nil {
		t.Fatalf("replayed report failed: %v", err)
	}
	if p.Revision() != 1 {
		t.Fatalf("Revision() = %d after a replay, want 1", p.Revision())
	}
	if after := p.Stats(); after != before {
		t.Fatalf("Stats after a replay = %+v, want %+v", after, before)
	}
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 40, false, "handheld")
	requireView(t, p, "handheld", 7, map[string]int{"ms-1": 40})
}

func TestStaleSequenceRejected(t *testing.T) {
	p := newMirror(t, []string{"handheld"}, 4)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	mustReport(t, p, "handheld", "ms-1", 40, 5)
	if err := p.Report("handheld", "ms-1", 90, 4); !errors.Is(err, impl.ErrStaleSequence) {
		t.Fatalf("Report with an older sequence error = %v, want ErrStaleSequence", err)
	}
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 40, false, "handheld")
	if p.Revision() != 1 {
		t.Fatalf("Revision() = %d after a stale report, want 1", p.Revision())
	}
	if got := p.Stats().Rejected; got != 1 {
		t.Fatalf("Stats().Rejected = %d after a stale report, want 1", got)
	}
	requireView(t, p, "handheld", 5, map[string]int{"ms-1": 40})
	mustReport(t, p, "handheld", "ms-1", 50, 6)
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 50, false, "handheld")
	if p.Revision() != 2 {
		t.Fatalf("Revision() = %d after the next accepted report, want 2", p.Revision())
	}
}

func TestUnmapDisablesMapping(t *testing.T) {
	p := newMirror(t, []string{"handheld", "console"}, 4)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	mustReport(t, p, "handheld", "ms-1", 70, 1)
	if err := p.Unmap("handheld", "ms-1"); err != nil {
		t.Fatalf("Unmap failed: %v", err)
	}
	if got := p.Stats().Mappings; got != 0 {
		t.Fatalf("Stats().Mappings = %d after Unmap, want 0", got)
	}
	if err := p.Report("handheld", "ms-1", 80, 2); !errors.Is(err, impl.ErrMilestoneUnknown) {
		t.Fatalf("Report after Unmap error = %v, want ErrMilestoneUnknown", err)
	}
	requireProgress(t, mustCanonical(t, p, "chapter-3"), 70, false, "handheld")
	if p.Revision() != 1 {
		t.Fatalf("Revision() = %d after a report on a removed mapping, want 1", p.Revision())
	}
	if got := p.Stats().Rejected; got != 1 {
		t.Fatalf("Stats().Rejected = %d after a report on a removed mapping, want 1", got)
	}
	if err := p.Unmap("powermote", "ms-1"); !errors.Is(err, impl.ErrDeviceUnknown) {
		t.Fatalf("Unmap for an unregistered device error = %v, want ErrDeviceUnknown", err)
	}
}

func TestUnlockedTracksFullValue(t *testing.T) {
	p := newMirror(t, []string{"console"}, 4)
	mustMap(t, p, "console", "milestone-a", "chapter-3")
	unlocked, err := p.Unlocked("chapter-3")
	if err != nil || unlocked {
		t.Fatalf("Unlocked(chapter-3) = %v (error %v) before any report, want false and no error", unlocked, err)
	}
	mustReport(t, p, "console", "milestone-a", impl.MaxProgressValue-1, 1)
	unlocked, err = p.Unlocked("chapter-3")
	if err != nil || unlocked {
		t.Fatalf("Unlocked(chapter-3) = %v (error %v) below the full value, want false and no error", unlocked, err)
	}
	mustReport(t, p, "console", "milestone-a", impl.MaxProgressValue, 2)
	unlocked, err = p.Unlocked("chapter-3")
	if err != nil || !unlocked {
		t.Fatalf("Unlocked(chapter-3) = %v (error %v) at the full value, want true and no error", unlocked, err)
	}
	if prog := mustCanonical(t, p, "chapter-3"); !prog.Reached || prog.Value != impl.MaxProgressValue {
		t.Fatalf("Canonical(chapter-3) = %+v at the full value", prog)
	}
	unlocked, err = p.Unlocked("chapter-9")
	if err != nil || unlocked {
		t.Fatalf("Unlocked(chapter-9) = %v (error %v) for an unknown canonical milestone, want false and no error", unlocked, err)
	}
}

func TestDeviceViewsStayIndependent(t *testing.T) {
	p := newMirror(t, []string{"handheld", "console"}, 8)
	mustMap(t, p, "handheld", "ms-1", "chapter-3")
	mustMap(t, p, "handheld", "ms-2", "chapter-5")
	mustMap(t, p, "console", "milestone-a", "chapter-7")
	mustReport(t, p, "handheld", "ms-1", 65, 1)
	mustReport(t, p, "console", "milestone-a", 30, 1)
	requireView(t, p, "handheld", 1, map[string]int{"ms-1": 65})
	requireView(t, p, "console", 1, map[string]int{"milestone-a": 30})
	mustReport(t, p, "handheld", "ms-2", 20, 2)
	requireView(t, p, "handheld", 2, map[string]int{"ms-1": 65, "ms-2": 20})
	requireView(t, p, "console", 1, map[string]int{"milestone-a": 30})
	requireProgress(t, mustCanonical(t, p, "chapter-5"), 20, false, "handheld")
	if _, err := p.DeviceView("powermote"); !errors.Is(err, impl.ErrDeviceUnknown) {
		t.Fatalf("DeviceView for an unregistered device error = %v, want ErrDeviceUnknown", err)
	}
}

func TestSnapshotRestoreRoundTrip(t *testing.T) {
	src := newMirror(t, []string{"handheld", "console"}, 8)
	mustMap(t, src, "handheld", "ms-1", "chapter-3")
	mustMap(t, src, "console", "milestone-a", "chapter-5")
	mustReport(t, src, "handheld", "ms-1", 80, 3)
	mustReport(t, src, "console", "milestone-a", 55, 2)
	snap, err := src.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Devices) != 2 || len(snap.Mappings) != 2 {
		t.Fatalf("snapshot devices/mappings = %v/%v, want two of each", snap.Devices, snap.Mappings)
	}
	if snap.Revision != src.Revision() {
		t.Fatalf("snapshot revision = %d, want %d", snap.Revision, src.Revision())
	}
	dst := newMirror(t, []string{"handheld", "console"}, 8)
	if err := dst.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if dst.Revision() != src.Revision() {
		t.Fatalf("Revision() after Restore = %d, want %d", dst.Revision(), src.Revision())
	}
	if dst.Stats() != src.Stats() {
		t.Fatalf("Stats after Restore = %+v, want %+v", dst.Stats(), src.Stats())
	}
	requireProgress(t, mustCanonical(t, dst, "chapter-3"), 80, false, "handheld")
	requireProgress(t, mustCanonical(t, dst, "chapter-5"), 55, false, "console")
	requireView(t, dst, "handheld", 3, map[string]int{"ms-1": 80})
	requireView(t, dst, "console", 2, map[string]int{"milestone-a": 55})

	snap.Canonicals[0].Value = 1
	snap.Views[0].Values["ms-1"] = 1
	requireProgress(t, mustCanonical(t, dst, "chapter-3"), 80, false, "handheld")
	mustReport(t, dst, "handheld", "ms-1", 90, 4)
	requireProgress(t, mustCanonical(t, dst, "chapter-3"), 90, false, "handheld")
	requireView(t, dst, "handheld", 4, map[string]int{"ms-1": 90})
}

func TestRestoreRejectsInvalidSnapshot(t *testing.T) {
	src := newMirror(t, []string{"handheld"}, 4)
	mustMap(t, src, "handheld", "ms-1", "chapter-3")
	mustReport(t, src, "handheld", "ms-1", 70, 1)
	snap, err := src.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}

	dst := newMirror(t, []string{"handheld"}, 4)
	mustMap(t, dst, "handheld", "ms-1", "chapter-9")
	mustReport(t, dst, "handheld", "ms-1", 35, 1)
	beforeRevision := dst.Revision()
	beforeStats := dst.Stats()

	if err := dst.Restore(impl.Snapshot{}); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an empty snapshot error = %v, want ErrInvalidSnapshot", err)
	}
	outOfRange := snap
	outOfRange.Canonicals = []impl.CanonicalEntry{{Name: "chapter-3", Value: impl.MaxProgressValue + 1, UpdatedBy: "handheld"}}
	if err := dst.Restore(outOfRange); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an out-of-range snapshot error = %v, want ErrInvalidSnapshot", err)
	}
	unknownDevice := snap
	unknownDevice.Mappings = []impl.MappingEntry{{Device: "powermote", DeviceMilestone: "ms-1", Canonical: "chapter-3"}}
	if err := dst.Restore(unknownDevice); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a snapshot mapping an unregistered device error = %v, want ErrInvalidSnapshot", err)
	}
	if dst.Revision() != beforeRevision {
		t.Fatalf("Revision() = %d after rejected snapshots, want %d", dst.Revision(), beforeRevision)
	}
	if dst.Stats() != beforeStats {
		t.Fatalf("Stats after rejected snapshots = %+v, want %+v", dst.Stats(), beforeStats)
	}
	requireProgress(t, mustCanonical(t, dst, "chapter-9"), 35, false, "handheld")
	requireView(t, dst, "handheld", 1, map[string]int{"ms-1": 35})
}

func TestRestoreIsIdempotentAndContinuous(t *testing.T) {
	src := newMirror(t, []string{"handheld", "console"}, 8)
	mustMap(t, src, "handheld", "ms-1", "chapter-3")
	mustMap(t, src, "console", "milestone-a", "chapter-5")
	mustReport(t, src, "handheld", "ms-1", 45, 5)
	mustReport(t, src, "console", "milestone-a", 30, 4)
	snap, err := src.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	dst := newMirror(t, []string{"handheld", "console"}, 8)
	for attempt := 0; attempt < 2; attempt++ {
		if err := dst.Restore(snap); err != nil {
			t.Fatalf("Restore attempt %d failed: %v", attempt+1, err)
		}
		if dst.Revision() != src.Revision() {
			t.Fatalf("Revision() after Restore attempt %d = %d, want %d", attempt+1, dst.Revision(), src.Revision())
		}
	}
	if dst.Stats() != src.Stats() {
		t.Fatalf("Stats after two identical restores = %+v, want %+v", dst.Stats(), src.Stats())
	}
	if err := dst.Report("handheld", "ms-1", 45, 5); err != nil {
		t.Fatalf("replayed report after Restore failed: %v", err)
	}
	if dst.Revision() != src.Revision() {
		t.Fatalf("Revision() = %d after replaying the restored sequence, want %d", dst.Revision(), src.Revision())
	}
	if dst.Stats() != src.Stats() {
		t.Fatalf("Stats after replaying the restored sequence = %+v, want %+v", dst.Stats(), src.Stats())
	}
	mustReport(t, dst, "handheld", "ms-1", 60, 6)
	if dst.Revision() != src.Revision()+1 {
		t.Fatalf("Revision() = %d after the next report, want %d", dst.Revision(), src.Revision()+1)
	}
	requireProgress(t, mustCanonical(t, dst, "chapter-3"), 60, false, "handheld")
}

func TestConcurrentReportsAreAtomic(t *testing.T) {
	devices := []string{"handheld", "console", "cloud", "capture"}
	values := []int{40, 55, 70, 25}
	p := newMirror(t, devices, 8)
	for i, device := range devices {
		mustMap(t, p, device, "ms-1", fmt.Sprintf("chapter-%d", i+1))
	}

	start := make(chan struct{})
	errs := make(chan error, len(devices))
	var wg sync.WaitGroup
	for i, device := range devices {
		i, device := i, device
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := p.Report(device, "ms-1", values[i], 1); err != nil {
				errs <- fmt.Errorf("Report(%q) failed: %w", device, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent report: %v", err)
	}

	for i, device := range devices {
		requireProgress(t, mustCanonical(t, p, fmt.Sprintf("chapter-%d", i+1)), values[i], false, device)
		requireView(t, p, device, 1, map[string]int{"ms-1": values[i]})
	}
	if p.Revision() != int64(len(devices)) {
		t.Fatalf("Revision() = %d after the concurrent reports, want %d", p.Revision(), len(devices))
	}
	if got := p.Stats().Accepted; got != len(devices) {
		t.Fatalf("Stats().Accepted = %d after the concurrent reports, want %d", got, len(devices))
	}
	snap, err := p.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot after the concurrent reports failed: %v", err)
	}
	if len(snap.Canonicals) != len(devices) {
		t.Fatalf("snapshot canonicals = %v, want %d entries", snap.Canonicals, len(devices))
	}
}
