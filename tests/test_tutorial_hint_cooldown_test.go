package task

import (
	"errors"
	"reflect"
	"runtime"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-other-18"
)

func newCooldown(t *testing.T, defaultCooldown int) *impl.TutorialHintCooldown {
	t.Helper()
	c := impl.NewTutorialHintCooldown(defaultCooldown)
	if c == nil {
		t.Fatal("NewTutorialHintCooldown returned nil")
	}
	return c
}

func mustRegister(t *testing.T, c *impl.TutorialHintCooldown, id string, once bool) {
	t.Helper()
	if err := c.Register(id, once); err != nil {
		t.Fatalf("Register(%q, %v) failed: %v", id, once, err)
	}
}

func mustDismiss(t *testing.T, c *impl.TutorialHintCooldown, id, context string, tick int) {
	t.Helper()
	if err := c.Dismiss(id, context, tick); err != nil {
		t.Fatalf("Dismiss(%q, %q, %d) failed: %v", id, context, tick, err)
	}
}

func TestRegisterAndUnknownHint(t *testing.T) {
	c := newCooldown(t, 5)
	if err := c.Register("", false); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Register with a blank identifier error = %v, want ErrHintUnknown", err)
	}
	if err := c.SetCooldown("h9", 3); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("SetCooldown on an unknown hint error = %v, want ErrHintUnknown", err)
	}
	if err := c.Dismiss("h9", "c1", 1); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Dismiss on an unknown hint error = %v, want ErrHintUnknown", err)
	}
	if err := c.Suppress("h9"); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Suppress on an unknown hint error = %v, want ErrHintUnknown", err)
	}
	if err := c.ClearCooldown("h9", "c1"); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("ClearCooldown on an unknown hint error = %v, want ErrHintUnknown", err)
	}
	if _, err := c.Eligible("h9", "c1", 1); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Eligible on an unknown hint error = %v, want ErrHintUnknown", err)
	}
	if _, ok := c.CooldownOf("h9", "c1"); ok {
		t.Fatal("CooldownOf reports a window for an unknown hint")
	}

	mustRegister(t, c, "h1", false)
	if err := c.Register("h1", true); err != nil {
		t.Fatalf("repeated Register error = %v, want nil", err)
	}
	stats := c.Stats()
	if len(stats.Hints) != 1 || stats.Hints[0].ID != "h1" {
		t.Fatalf("Stats after repeated Register = %+v, want exactly one hint h1", stats)
	}
	if stats.Hints[0].Once {
		t.Fatal("repeated Register changed the one-time mark of the existing hint")
	}
}

func TestCooldownLengthValidation(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	if err := c.SetCooldown("h1", 0); !errors.Is(err, impl.ErrCooldownInvalid) {
		t.Fatalf("SetCooldown with zero ticks error = %v, want ErrCooldownInvalid", err)
	}
	if err := c.SetCooldown("h1", -2); !errors.Is(err, impl.ErrCooldownInvalid) {
		t.Fatalf("SetCooldown with negative ticks error = %v, want ErrCooldownInvalid", err)
	}
	if _, ok := c.CooldownOf("h1", "c1"); ok {
		t.Fatal("a rejected cooldown length created a window")
	}

	zero := newCooldown(t, 0)
	mustRegister(t, zero, "h1", false)
	if err := zero.Dismiss("h1", "c1", 3); !errors.Is(err, impl.ErrCooldownInvalid) {
		t.Fatalf("Dismiss with a zero default length error = %v, want ErrCooldownInvalid", err)
	}
	if _, ok := zero.CooldownOf("h1", "c1"); ok {
		t.Fatal("a rejected dismissal created a window")
	}
	eligible, err := zero.Eligible("h1", "c1", 3)
	if err != nil || !eligible {
		t.Fatalf("Eligible after a rejected dismissal = %v/%v, want true", eligible, err)
	}
}

func TestDismissStartsPerContextWindow(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)

	window, ok := c.CooldownOf("h1", "c1")
	if !ok {
		t.Fatal("CooldownOf(h1, c1) reports no window after Dismiss")
	}
	want := impl.CooldownWindow{HintID: "h1", Context: "c1", DismissedTick: 10, Length: 5}
	if window != want {
		t.Fatalf("window = %+v, want %+v", window, want)
	}
	for _, tick := range []int{12, 14} {
		eligible, err := c.Eligible("h1", "c1", tick)
		if err != nil {
			t.Fatalf("Eligible(%d) failed: %v", tick, err)
		}
		if eligible {
			t.Fatalf("Eligible(%d) = true, want false inside the cooldown", tick)
		}
	}
	if got := c.Remaining("h1", "c1", 12); got != 3 {
		t.Fatalf("Remaining(12) = %d, want 3", got)
	}
	eligible, err := c.Eligible("h1", "c1", 16)
	if err != nil || !eligible {
		t.Fatalf("Eligible(16) = %v/%v, want true after the cooldown", eligible, err)
	}
	if got := c.Remaining("h1", "c1", 16); got != 0 {
		t.Fatalf("Remaining(16) = %d, want 0", got)
	}
}

func TestDefaultCooldownAppliesWithoutOverride(t *testing.T) {
	c := newCooldown(t, 3)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 5)

	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 5 || window.Length != 3 {
		t.Fatalf("window = %+v/%v, want a dismissal at 5 with the default length 3", window, ok)
	}
	eligible, err := c.Eligible("h1", "c1", 7)
	if err != nil || eligible {
		t.Fatalf("Eligible(7) = %v/%v, want false with one tick left", eligible, err)
	}
	if got := c.Remaining("h1", "c1", 7); got != 1 {
		t.Fatalf("Remaining(7) = %d, want 1", got)
	}
	eligible, err = c.Eligible("h1", "c1", 9)
	if err != nil || !eligible {
		t.Fatalf("Eligible(9) = %v/%v, want true after the default cooldown", eligible, err)
	}
}

func TestSetCooldownAffectsOnlyLaterDismissals(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	if err := c.SetCooldown("h1", 2); err != nil {
		t.Fatalf("SetCooldown(2) failed: %v", err)
	}
	mustDismiss(t, c, "h1", "c1", 10)
	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 2 {
		t.Fatalf("window after the first Dismiss = %+v/%v, want length 2 at tick 10", window, ok)
	}

	if err := c.SetCooldown("h1", 7); err != nil {
		t.Fatalf("SetCooldown(7) failed: %v", err)
	}
	window, ok = c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 2 {
		t.Fatalf("running window after SetCooldown = %+v/%v, want the recorded length 2", window, ok)
	}
	mustDismiss(t, c, "h1", "c1", 20)
	window, ok = c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 20 || window.Length != 7 {
		t.Fatalf("window after the second Dismiss = %+v/%v, want length 7 at tick 20", window, ok)
	}
}

func TestRepeatedDismissRestartsWindow(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)
	mustDismiss(t, c, "h1", "c1", 12)

	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 12 || window.Length != 5 {
		t.Fatalf("window after the second Dismiss = %+v/%v, want a dismissal at 12 with length 5", window, ok)
	}
	for _, tick := range []int{14, 16} {
		eligible, err := c.Eligible("h1", "c1", tick)
		if err != nil {
			t.Fatalf("Eligible(%d) failed: %v", tick, err)
		}
		if eligible {
			t.Fatalf("Eligible(%d) = true, want false after the window restarted at 12", tick)
		}
	}
	eligible, err := c.Eligible("h1", "c1", 18)
	if err != nil || !eligible {
		t.Fatalf("Eligible(18) = %v/%v, want true after the restarted window", eligible, err)
	}
}

func TestCooldownIsolatedPerContext(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)

	eligible, err := c.Eligible("h1", "c2", 11)
	if err != nil || !eligible {
		t.Fatalf("Eligible(h1, c2, 11) = %v/%v, want true because c2 has no window", eligible, err)
	}
	if _, ok := c.CooldownOf("h1", "c2"); ok {
		t.Fatal("CooldownOf(h1, c2) reports a window that was never recorded")
	}
	mustDismiss(t, c, "h1", "c2", 11)
	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 5 {
		t.Fatalf("c1 window after dismissing c2 = %+v/%v, want the untouched dismissal at 10", window, ok)
	}

	if err := c.ClearCooldown("h1", "c1"); err != nil {
		t.Fatalf("ClearCooldown(h1, c1) failed: %v", err)
	}
	eligible, err = c.Eligible("h1", "c2", 13)
	if err != nil || eligible {
		t.Fatalf("Eligible(h1, c2, 13) = %v/%v, want false because c2 is still cooling", eligible, err)
	}
	eligible, err = c.Eligible("h1", "c2", 17)
	if err != nil || !eligible {
		t.Fatalf("Eligible(h1, c2, 17) = %v/%v, want true after the c2 window ended", eligible, err)
	}
}

func TestClearCooldownOnlyRemovesWindow(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)

	if err := c.ClearCooldown("h1", "c1"); err != nil {
		t.Fatalf("ClearCooldown failed: %v", err)
	}
	if _, ok := c.CooldownOf("h1", "c1"); ok {
		t.Fatal("a cleared window is still reported")
	}
	eligible, err := c.Eligible("h1", "c1", 10)
	if err != nil || !eligible {
		t.Fatalf("Eligible after ClearCooldown = %v/%v, want true", eligible, err)
	}
	if err := c.ClearCooldown("h1", "c1"); err != nil {
		t.Fatalf("second ClearCooldown error = %v, want nil", err)
	}
	if _, ok := c.CooldownOf("h1", "c1"); ok {
		t.Fatal("clearing an absent window created a record")
	}
	stats := c.Stats()
	if len(stats.Hints) != 1 || stats.Hints[0].CoolingContexts != 0 || stats.CoolingContexts != 0 {
		t.Fatalf("Stats after ClearCooldown = %+v, want no cooling context", stats)
	}
}

func TestSuppressedHintStaysIneligible(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	if err := c.Suppress("h1"); err != nil {
		t.Fatalf("Suppress failed: %v", err)
	}
	eligible, err := c.Eligible("h1", "c1", 5)
	if err != nil || eligible {
		t.Fatalf("Eligible on a suppressed hint = %v/%v, want false", eligible, err)
	}
	if err := c.Dismiss("h1", "c1", 6); !errors.Is(err, impl.ErrHintSuppressed) {
		t.Fatalf("Dismiss on a suppressed hint error = %v, want ErrHintSuppressed", err)
	}
	if err := c.Suppress("h1"); err != nil {
		t.Fatalf("repeated Suppress error = %v, want nil", err)
	}
	stats := c.Stats()
	if stats.Suppressed != 1 {
		t.Fatalf("Stats Suppressed = %d, want 1", stats.Suppressed)
	}
	if len(stats.Hints) != 1 || !stats.Hints[0].Suppressed {
		t.Fatalf("Stats hints = %+v, want h1 reported as suppressed", stats.Hints)
	}
}

func TestSuppressedHintKeepsWindowUnchanged(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)
	if err := c.Suppress("h1"); err != nil {
		t.Fatalf("Suppress failed: %v", err)
	}
	if err := c.Dismiss("h1", "c1", 20); !errors.Is(err, impl.ErrHintSuppressed) {
		t.Fatalf("Dismiss on a suppressed hint error = %v, want ErrHintSuppressed", err)
	}
	if err := c.SetCooldown("h1", 3); !errors.Is(err, impl.ErrHintSuppressed) {
		t.Fatalf("SetCooldown on a suppressed hint error = %v, want ErrHintSuppressed", err)
	}
	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 5 {
		t.Fatalf("window after rejected writes = %+v/%v, want the recorded dismissal at 10 with length 5", window, ok)
	}
	eligible, err := c.Eligible("h1", "c1", 30)
	if err != nil || eligible {
		t.Fatalf("Eligible on a suppressed hint = %v/%v, want false", eligible, err)
	}
}

func TestDismissPreservesOneTimeMark(t *testing.T) {
	c := newCooldown(t, 4)
	mustRegister(t, c, "h1", true)
	mustRegister(t, c, "h2", false)
	mustDismiss(t, c, "h1", "c1", 10)

	byID := make(map[string]impl.HintStat)
	for _, hint := range c.Stats().Hints {
		byID[hint.ID] = hint
	}
	if len(byID) != 2 {
		t.Fatalf("Stats reports %d hints, want 2", len(byID))
	}
	if !byID["h1"].Once {
		t.Fatal("Dismiss cleared the one-time mark of h1")
	}
	if byID["h2"].Once {
		t.Fatal("h2 reports a one-time mark that was never set")
	}
	if err := c.ClearCooldown("h1", "c1"); err != nil {
		t.Fatalf("ClearCooldown failed: %v", err)
	}
	for _, hint := range c.Stats().Hints {
		if hint.ID == "h1" && !hint.Once {
			t.Fatal("ClearCooldown cleared the one-time mark of h1")
		}
	}
}

func TestSnapshotRestoreKeepsState(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", true)
	mustRegister(t, c, "h2", false)
	mustDismiss(t, c, "h1", "c1", 10)
	mustDismiss(t, c, "h1", "c2", 11)
	if err := c.Suppress("h2"); err != nil {
		t.Fatalf("Suppress failed: %v", err)
	}
	data, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}

	twin := newCooldown(t, 5)
	mustRegister(t, twin, "h1", true)
	mustRegister(t, twin, "h2", false)
	mustDismiss(t, twin, "h1", "c1", 10)
	mustDismiss(t, twin, "h1", "c2", 11)
	if err := twin.Suppress("h2"); err != nil {
		t.Fatalf("Suppress on the twin store failed: %v", err)
	}
	twinData, err := twin.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot on the twin store failed: %v", err)
	}
	if string(twinData) != string(data) {
		t.Fatalf("identical sequences produced different snapshots:\n%s\n%s", data, twinData)
	}

	before := c.Stats()
	restored := newCooldown(t, 9)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if after := restored.Stats(); !reflect.DeepEqual(before, after) {
		t.Fatalf("Stats after Restore = %+v, want %+v", after, before)
	}
	window, ok := restored.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 5 {
		t.Fatalf("restored c1 window = %+v/%v, want a dismissal at 10 with length 5", window, ok)
	}
	if _, ok := restored.CooldownOf("h1", "c2"); !ok {
		t.Fatal("restored store lost the c2 window")
	}
	eligible, err := restored.Eligible("h1", "c1", 14)
	if err != nil || eligible {
		t.Fatalf("restored Eligible(h1, c1, 14) = %v/%v, want false", eligible, err)
	}
	eligible, err = restored.Eligible("h1", "c1", 16)
	if err != nil || !eligible {
		t.Fatalf("restored Eligible(h1, c1, 16) = %v/%v, want true", eligible, err)
	}
	eligible, err = restored.Eligible("h2", "cX", 20)
	if err != nil || eligible {
		t.Fatalf("restored suppressed hint Eligible = %v/%v, want false", eligible, err)
	}
	mustDismiss(t, restored, "h1", "c3", 20)
	window, ok = restored.CooldownOf("h1", "c3")
	if !ok || window.Length != 5 {
		t.Fatalf("window after restoring into a store with another default = %+v/%v, want the snapshot default length 5", window, ok)
	}
}

func TestRestoreRejectsBadSnapshot(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)

	payloads := [][]byte{
		[]byte("{not-json"),
		[]byte(`{"version":99}`),
		[]byte(`{"version":1,"default_cooldown":5,"hints":[{"id":"","once":false}]}`),
	}
	for _, payload := range payloads {
		if err := c.Restore(payload); !errors.Is(err, impl.ErrInvalidSnapshot) {
			t.Fatalf("Restore(%q) error = %v, want ErrInvalidSnapshot", payload, err)
		}
	}
	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 5 {
		t.Fatalf("window after rejected Restore = %+v/%v, want the untouched dismissal at 10", window, ok)
	}
	eligible, err := c.Eligible("h1", "c1", 12)
	if err != nil || eligible {
		t.Fatalf("Eligible after rejected Restore = %v/%v, want false", eligible, err)
	}
}

func TestTickRegressionRejected(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)
	mustDismiss(t, c, "h1", "c1", 10)

	if err := c.Dismiss("h1", "c1", 9); !errors.Is(err, impl.ErrTickRegressed) {
		t.Fatalf("Dismiss at an earlier tick error = %v, want ErrTickRegressed", err)
	}
	window, ok := c.CooldownOf("h1", "c1")
	if !ok || window.DismissedTick != 10 || window.Length != 5 {
		t.Fatalf("window after a rejected regression = %+v/%v, want the dismissal at 10", window, ok)
	}
	if eligible, err := c.Eligible("h1", "c1", 9); !errors.Is(err, impl.ErrTickRegressed) || eligible {
		t.Fatalf("Eligible at an earlier tick = %v/%v, want ErrTickRegressed", eligible, err)
	}
	if stats := c.Stats(); stats.LastTick != 10 {
		t.Fatalf("Stats LastTick = %d, want 10 after the rejected regressions", stats.LastTick)
	}
}

func TestConcurrentEligibleDuringDismiss(t *testing.T) {
	c := newCooldown(t, 5)
	mustRegister(t, c, "h1", false)

	type observation struct {
		eligible bool
		err      error
	}
	const readers = 8
	const loops = 50
	start := make(chan struct{})
	out := make(chan observation, readers*loops)
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				eligible, err := c.Eligible("h1", "c1", 10)
				out <- observation{eligible: eligible, err: err}
				runtime.Gosched()
			}
		}()
	}
	close(start)
	if err := c.Dismiss("h1", "c1", 10); err != nil {
		t.Fatalf("Dismiss during concurrent queries failed: %v", err)
	}
	wg.Wait()
	close(out)

	seen := 0
	for obs := range out {
		seen++
		if obs.err != nil {
			t.Fatalf("concurrent Eligible failed: %v", obs.err)
		}
	}
	if seen != readers*loops {
		t.Fatalf("observed %d results, want %d", seen, readers*loops)
	}
	eligible, err := c.Eligible("h1", "c1", 10)
	if err != nil || eligible {
		t.Fatalf("Eligible after the dismissal = %v/%v, want false", eligible, err)
	}
}
