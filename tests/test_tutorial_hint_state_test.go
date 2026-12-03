package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-other-20"
)

func newHintState(t *testing.T, maxHints int) *impl.TutorialHintState {
	t.Helper()
	s := impl.NewTutorialHintState(maxHints)
	if s == nil {
		t.Fatal("NewTutorialHintState returned nil")
	}
	return s
}

func registerHints(t *testing.T, s *impl.TutorialHintState, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if err := s.Register(id); err != nil {
			t.Fatalf("Register(%q) failed: %v", id, err)
		}
	}
}

func mustOffer(t *testing.T, s *impl.TutorialHintState, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if err := s.Offer(id); err != nil {
			t.Fatalf("Offer(%q) failed: %v", id, err)
		}
	}
}

func mustShow(t *testing.T, s *impl.TutorialHintState, id string) {
	t.Helper()
	if err := s.Show(id); err != nil {
		t.Fatalf("Show(%q) failed: %v", id, err)
	}
}

func requireOrder(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("PendingOrder() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("PendingOrder() = %v, want %v", got, want)
		}
	}
}

func TestRegisterIsIdempotent(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1")
	registerHints(t, s, "h1")
	registerHints(t, s, "h2")
	if got := s.Stats().Registered; got != 2 {
		t.Fatalf("Stats().Registered = %d, want 2 after two distinct hint numbers", got)
	}
}

func TestRegisterRejectsBlankAndLimit(t *testing.T) {
	s := newHintState(t, 2)
	if err := s.Register(""); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Register of a blank number error = %v, want ErrHintUnknown", err)
	}
	registerHints(t, s, "h1", "h2")
	if err := s.Register("h3"); !errors.Is(err, impl.ErrHintLimit) {
		t.Fatalf("Register past the limit error = %v, want ErrHintLimit", err)
	}
	registerHints(t, s, "h2")
	if got := s.Stats().Registered; got != 2 {
		t.Fatalf("Stats().Registered = %d after a rejected Register, want 2", got)
	}
}

func TestMarkShownIsIdempotent(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2")
	if err := s.MarkShown("h1"); err != nil {
		t.Fatalf("MarkShown(h1) failed: %v", err)
	}
	if err := s.MarkShown("h1"); err != nil {
		t.Fatalf("repeated MarkShown(h1) failed: %v", err)
	}
	if err := s.MarkShown("gone"); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("MarkShown of an unknown number error = %v, want ErrHintUnknown", err)
	}
	stats := s.Stats()
	if stats.Registered != 2 || stats.Shown != 1 {
		t.Fatalf("Stats = %+v, want 2 registered hints with 1 shown", stats)
	}
}

func TestShownHintStaysOutOfPending(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2", "h3")
	if err := s.MarkShown("h1"); err != nil {
		t.Fatalf("MarkShown(h1) failed: %v", err)
	}
	if err := s.Evaluate(impl.State{Flags: []string{"h1", "h2", "h3"}}); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	requireOrder(t, s.PendingOrder(), "h2", "h3")
}

func TestSuppressBlocksDisplayAndClearsVisible(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2")
	if err := s.Suppress("gone"); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Suppress of an unknown number error = %v, want ErrHintUnknown", err)
	}
	mustShow(t, s, "h1")
	if got := s.Visible(); got != "h1" {
		t.Fatalf("Visible() = %q before Suppress, want h1", got)
	}
	if err := s.Suppress("h1"); err != nil {
		t.Fatalf("Suppress(h1) failed: %v", err)
	}
	if got := s.Visible(); got != "" {
		t.Fatalf("Visible() = %q after suppressing the hint on screen, want empty", got)
	}
	if err := s.Show("h1"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Show of a suppressed hint error = %v, want ErrStateInvalid", err)
	}
	if err := s.Offer("h1"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Offer of a suppressed hint error = %v, want ErrStateInvalid", err)
	}
	if err := s.Suppress("h1"); err != nil {
		t.Fatalf("repeated Suppress(h1) failed: %v", err)
	}
	if got := s.Stats().Suppressed; got != 1 {
		t.Fatalf("Stats().Suppressed = %d, want 1", got)
	}
	requireOrder(t, s.PendingOrder())
}

func TestDismissRejectsInvalidInput(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1")
	if err := s.Dismiss("gone", "map", 10, 5); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Dismiss of an unknown number error = %v, want ErrHintUnknown", err)
	}
	if err := s.Dismiss("h1", "", 10, 5); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Dismiss with an empty context error = %v, want ErrHintUnknown", err)
	}
	if err := s.Dismiss("h1", "map", 10, -1); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Dismiss with a negative cooldown error = %v, want ErrHintUnknown", err)
	}
	if err := s.Dismiss("h1", "map", 10, 5); err != nil {
		t.Fatalf("Dismiss with valid input failed: %v", err)
	}
}

func TestCooldownBlocksUntilExpired(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1")
	if err := s.Dismiss("h1", "map", 100, 5); err != nil {
		t.Fatalf("Dismiss(h1, map, 100, 5) failed: %v", err)
	}
	if err := s.Show("h1"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Show of a cooling hint error = %v, want ErrStateInvalid", err)
	}
	if err := s.Offer("h1"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Offer of a cooling hint error = %v, want ErrStateInvalid", err)
	}
	if got := s.Visible(); got != "" {
		t.Fatalf("Visible() = %q while the hint is cooling, want empty", got)
	}
	if err := s.Dismiss("h1", "map", 105, 0); err != nil {
		t.Fatalf("Dismiss(h1, map, 105, 0) failed: %v", err)
	}
	mustShow(t, s, "h1")
	if got := s.Visible(); got != "h1" {
		t.Fatalf("Visible() = %q after the cooldown expired, want h1", got)
	}
}

func TestOfferIsIdempotentAndCopies(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2")
	mustOffer(t, s, "h1", "h2", "h1")
	requireOrder(t, s.PendingOrder(), "h1", "h2")
	if got := s.Stats().Pending; got != 2 {
		t.Fatalf("Stats().Pending = %d after repeated offers, want 2", got)
	}
	order := s.PendingOrder()
	order[0] = "mutated"
	requireOrder(t, s.PendingOrder(), "h1", "h2")
}

func TestShowTracksVisibleAndPending(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2")
	mustOffer(t, s, "h1", "h2")
	mustShow(t, s, "h1")
	if got := s.Visible(); got != "h1" {
		t.Fatalf("Visible() = %q, want h1", got)
	}
	requireOrder(t, s.PendingOrder(), "h2")
	if got := s.Stats().Pending; got != 1 {
		t.Fatalf("Stats().Pending = %d after showing a queued hint, want 1", got)
	}
	mustShow(t, s, "h1")
	if got := s.Visible(); got != "h1" {
		t.Fatalf("Visible() = %q after repeated Show, want h1", got)
	}
	requireOrder(t, s.PendingOrder(), "h2")
}

func TestEvaluateReconcilesPending(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2", "h3", "h4")
	mustOffer(t, s, "h1", "h2")
	if err := s.Evaluate(impl.State{Flags: []string{"h2", "h1", "h3"}}); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	requireOrder(t, s.PendingOrder(), "h1", "h2", "h3")
	if err := s.Evaluate(impl.State{Flags: []string{"h2"}}); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	requireOrder(t, s.PendingOrder(), "h2")
	if err := s.Evaluate(impl.State{}); err != nil {
		t.Fatalf("Evaluate with an empty state failed: %v", err)
	}
	requireOrder(t, s.PendingOrder())
	mustOffer(t, s, "h1")
	mustShow(t, s, "h1")
	if err := s.Evaluate(impl.State{Flags: []string{"h1", "h2"}}); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if got := s.Visible(); got != "h1" {
		t.Fatalf("Visible() = %q after Evaluate, want the hint on screen unchanged", got)
	}
	requireOrder(t, s.PendingOrder(), "h2")
}

func TestSnapshotShapeAndRejections(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1")
	if err := s.MarkShown("h1"); err != nil {
		t.Fatalf("MarkShown(h1) failed: %v", err)
	}
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if snap.Version != impl.CurrentHintStateVersion {
		t.Fatalf("snapshot version = %d, want %d", snap.Version, impl.CurrentHintStateVersion)
	}
	if len(snap.Hints) != 1 || snap.Hints[0].ID != "h1" || !snap.Hints[0].Shown {
		t.Fatalf("snapshot hints = %+v, want one shown entry for h1", snap.Hints)
	}
	if snap.Hints[0].Cooldowns == nil {
		t.Fatalf("snapshot entry for h1 carries no cooldown field: %+v", snap.Hints[0])
	}
	if err := s.Restore(impl.HintState{}); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an empty snapshot error = %v, want ErrInvalidSnapshot", err)
	}
	other := snap
	other.Version = impl.CurrentHintStateVersion + 7
	if err := s.Restore(other); !errors.Is(err, impl.ErrStateVersion) {
		t.Fatalf("Restore of an unsupported version error = %v, want ErrStateVersion", err)
	}
}

func TestRestoreRejectsMissingCooldownField(t *testing.T) {
	s := newHintState(t, 4)
	registerHints(t, s, "h1", "h2")
	if err := s.MarkShown("h1"); err != nil {
		t.Fatalf("MarkShown(h1) failed: %v", err)
	}
	if err := s.Suppress("h2"); err != nil {
		t.Fatalf("Suppress(h2) failed: %v", err)
	}
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	found := false
	for i := range snap.Hints {
		if snap.Hints[i].ID == "h1" {
			snap.Hints[i].Cooldowns = nil
			found = true
		}
	}
	if !found {
		t.Fatalf("snapshot has no entry for h1: %+v", snap.Hints)
	}
	before := s.Stats()
	if err := s.Restore(snap); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Restore of a snapshot without the cooldown field error = %v, want ErrStateInvalid", err)
	}
	if after := s.Stats(); after != before {
		t.Fatalf("Stats after a rejected Restore = %+v, want %+v", after, before)
	}
	if err := s.Show("h2"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Show of the suppressed hint after a rejected Restore error = %v, want ErrStateInvalid", err)
	}
	if err := s.Evaluate(impl.State{Flags: []string{"h1", "h2"}}); err != nil {
		t.Fatalf("Evaluate after a rejected Restore failed: %v", err)
	}
	requireOrder(t, s.PendingOrder())
}

func TestRestoreKeepsPerHintFlags(t *testing.T) {
	src := newHintState(t, 4)
	registerHints(t, src, "h1", "h2", "h3")
	if err := src.MarkShown("h1"); err != nil {
		t.Fatalf("MarkShown(h1) failed: %v", err)
	}
	if err := src.Suppress("h2"); err != nil {
		t.Fatalf("Suppress(h2) failed: %v", err)
	}
	if err := src.Dismiss("h3", "panel", 40, 10); err != nil {
		t.Fatalf("Dismiss(h3, panel, 40, 10) failed: %v", err)
	}
	snap, err := src.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}

	dst := newHintState(t, 4)
	registerHints(t, dst, "h1", "h2", "h3")
	if err := dst.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	stats := dst.Stats()
	if stats.Registered != 3 || stats.Shown != 1 || stats.Suppressed != 1 {
		t.Fatalf("Stats after Restore = %+v, want 3 registered with 1 shown and 1 suppressed", stats)
	}
	if err := dst.Offer("h2"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Offer of the restored suppressed hint error = %v, want ErrStateInvalid", err)
	}
	if err := dst.Show("h3"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Show of the restored cooling hint error = %v, want ErrStateInvalid", err)
	}
	if err := dst.Dismiss("h3", "panel", 50, 0); err != nil {
		t.Fatalf("Dismiss(h3, panel, 50, 0) failed: %v", err)
	}
	mustShow(t, dst, "h3")
	if got := dst.Visible(); got != "h3" {
		t.Fatalf("Visible() = %q after the restored cooldown expired, want h3", got)
	}
}

func TestConcurrentOffersAreAtomic(t *testing.T) {
	s := newHintState(t, 16)
	ids := []string{"h1", "h2", "h3", "h4", "h5", "h6", "h7", "h8"}
	registerHints(t, s, ids...)

	start := make(chan struct{})
	errs := make(chan error, len(ids))
	var wg sync.WaitGroup
	for _, id := range ids {
		id := id
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := s.Offer(id); err != nil {
				errs <- err
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Offer failed: %v", err)
	}

	order := s.PendingOrder()
	if len(order) != len(ids) {
		t.Fatalf("PendingOrder() = %v, want all %d queued hints", order, len(ids))
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range order {
		if seen[id] {
			t.Fatalf("PendingOrder() contains %q twice: %v", id, order)
		}
		seen[id] = true
	}
	for _, id := range ids {
		if !seen[id] {
			t.Fatalf("PendingOrder() lost %q: %v", id, order)
		}
	}
	if got := s.Stats().Pending; got != len(ids) {
		t.Fatalf("Stats().Pending = %d after concurrent offers, want %d", got, len(ids))
	}
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot after concurrent offers failed: %v", err)
	}
	if len(snap.Pending) != len(ids) {
		t.Fatalf("snapshot pending = %v, want %d queued hints", snap.Pending, len(ids))
	}
	snapSeen := make(map[string]bool, len(ids))
	for _, id := range snap.Pending {
		if snapSeen[id] {
			t.Fatalf("snapshot pending contains %q twice: %v", id, snap.Pending)
		}
		snapSeen[id] = true
	}
	for _, id := range ids {
		if !snapSeen[id] {
			t.Fatalf("snapshot pending lost %q: %v", id, snap.Pending)
		}
	}
}

func TestUnknownHintRejectedByOfferAndShow(t *testing.T) {
	s := newHintState(t, 4)
	if err := s.Offer("h9"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Offer of an unregistered hint error = %v, want ErrStateInvalid", err)
	}
	if err := s.Show("h9"); !errors.Is(err, impl.ErrStateInvalid) {
		t.Fatalf("Show of an unregistered hint error = %v, want ErrStateInvalid", err)
	}
	registerHints(t, s, "h9")
	mustOffer(t, s, "h9")
	if got := s.Visible(); got != "" {
		t.Fatalf("Visible() = %q after Offer, want empty", got)
	}
}
