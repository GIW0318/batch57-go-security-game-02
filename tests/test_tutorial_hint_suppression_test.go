package task

import (
	"errors"
	"reflect"
	"testing"

	impl "gsb/batch57-go-game-other-19"
)

func mustNewSuppression(t *testing.T, maxHints int) *impl.TutorialHintSuppression {
	t.Helper()
	s, err := impl.NewTutorialHintSuppression(maxHints)
	if err != nil {
		t.Fatalf("NewTutorialHintSuppression(%d) error = %v, want nil", maxHints, err)
	}
	if s == nil {
		t.Fatalf("NewTutorialHintSuppression(%d) returned nil", maxHints)
	}
	return s
}

func mustEnter(t *testing.T, s *impl.TutorialHintSuppression, reason string) {
	t.Helper()
	if err := s.Enter(reason); err != nil {
		t.Fatalf("Enter(%q) error = %v, want nil", reason, err)
	}
}

func mustOffer(t *testing.T, s *impl.TutorialHintSuppression, id, state string) {
	t.Helper()
	if err := s.Offer(id, state); err != nil {
		t.Fatalf("Offer(%q, %q) error = %v, want nil", id, state, err)
	}
}

func mustRelease(t *testing.T, s *impl.TutorialHintSuppression, tick int64) string {
	t.Helper()
	id, err := s.Release(tick)
	if err != nil {
		t.Fatalf("Release(%d) error = %v, want nil", tick, err)
	}
	return id
}

func TestNewRejectsNonPositiveHintLimit(t *testing.T) {
	if _, err := impl.NewTutorialHintSuppression(0); !errors.Is(err, impl.ErrHintLimit) {
		t.Fatalf("NewTutorialHintSuppression(0) error = %v, want ErrHintLimit", err)
	}
	if _, err := impl.NewTutorialHintSuppression(-3); !errors.Is(err, impl.ErrHintLimit) {
		t.Fatalf("NewTutorialHintSuppression(-3) error = %v, want ErrHintLimit", err)
	}
	mustNewSuppression(t, 2)
}

func TestSuppressedFollowsEnterAndLeave(t *testing.T) {
	s := mustNewSuppression(t, 4)
	if s.Suppressed() {
		t.Fatal("a fresh coordinator reports suppressed")
	}
	mustEnter(t, s, impl.ContextCutscene)
	if !s.Suppressed() {
		t.Fatal("Suppressed is false after Enter(cutscene)")
	}
	mustEnter(t, s, impl.ContextCutscene)
	if got := s.Stats().Depth; got != 2 {
		t.Fatalf("Depth after two Enter(cutscene) calls = %d, want 2", got)
	}
	if err := s.Leave(impl.ContextCutscene); err != nil {
		t.Fatalf("first Leave(cutscene) error = %v, want nil", err)
	}
	if !s.Suppressed() {
		t.Fatal("one Leave closed both Enter layers")
	}
	if err := s.Leave(impl.ContextCutscene); err != nil {
		t.Fatalf("second Leave(cutscene) error = %v, want nil", err)
	}
	if s.Suppressed() {
		t.Fatal("Suppressed stays true after every Enter was balanced by Leave")
	}
	if got := s.Stats().Depth; got != 0 {
		t.Fatalf("Depth after balanced Leave = %d, want 0", got)
	}
}

func TestLeaveWithoutEnterAndUnknownReasons(t *testing.T) {
	s := mustNewSuppression(t, 4)
	if err := s.Leave(impl.ContextCombat); !errors.Is(err, impl.ErrContextUnbalanced) {
		t.Fatalf("Leave(combat) without Enter error = %v, want ErrContextUnbalanced", err)
	}
	if err := s.Enter("boss"); !errors.Is(err, impl.ErrReasonUnknown) {
		t.Fatalf("Enter(boss) error = %v, want ErrReasonUnknown", err)
	}
	if s.Suppressed() {
		t.Fatal("an unknown reason opened a suppression layer")
	}
	if err := s.Leave("boss"); !errors.Is(err, impl.ErrReasonUnknown) {
		t.Fatalf("Leave(boss) error = %v, want ErrReasonUnknown", err)
	}
	mustEnter(t, s, impl.ContextMenu)
	if err := s.Leave(impl.ContextLoading); !errors.Is(err, impl.ErrContextUnbalanced) {
		t.Fatalf("Leave(loading) without its Enter error = %v, want ErrContextUnbalanced", err)
	}
	if !s.Suppressed() {
		t.Fatal("a failed Leave closed the open menu layer")
	}
}

func TestNestedContextsLiftOnlyWhenAllClosed(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustEnter(t, s, impl.ContextCombat)
	mustEnter(t, s, impl.ContextMenu)
	if got := s.Stats().Depth; got != 2 {
		t.Fatalf("Depth after Enter(combat), Enter(menu) = %d, want 2", got)
	}
	if err := s.Leave(impl.ContextCombat); err != nil {
		t.Fatalf("Leave(combat) error = %v, want nil", err)
	}
	if !s.Suppressed() {
		t.Fatal("closing the lower combat layer lifted the nested menu layer as well")
	}
	if got := s.Stats().Depth; got != 1 {
		t.Fatalf("Depth after nested Leave(combat) = %d, want 1", got)
	}
	if err := s.Leave(impl.ContextMenu); err != nil {
		t.Fatalf("Leave(menu) error = %v, want nil", err)
	}
	if s.Suppressed() {
		t.Fatal("Suppressed stays true after both nested layers were closed")
	}
}

func TestOfferRespectsHintLimit(t *testing.T) {
	s := mustNewSuppression(t, 2)
	mustOffer(t, s, "h1", impl.HintReady)
	mustOffer(t, s, "h2", impl.HintBlocked)
	if err := s.Offer("h3", impl.HintReady); !errors.Is(err, impl.ErrHintLimit) {
		t.Fatalf("Offer beyond the limit error = %v, want ErrHintLimit", err)
	}
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h1", "h2"}) {
		t.Fatalf("Pending after a rejected Offer = %v, want [h1 h2]", got)
	}
	if err := s.Offer("h1", impl.HintBlocked); err != nil {
		t.Fatalf("re-offer of a registered hint at the limit error = %v, want nil", err)
	}
	if got := s.Stats().Registered; got != 2 {
		t.Fatalf("Registered = %d, want 2", got)
	}
}

func TestOfferRejectsBlankIDAndKeepsOrder(t *testing.T) {
	s := mustNewSuppression(t, 4)
	if err := s.Offer("", impl.HintReady); !errors.Is(err, impl.ErrHintUnknown) {
		t.Fatalf("Offer with a blank identifier error = %v, want ErrHintUnknown", err)
	}
	mustOffer(t, s, "h1", impl.HintReady)
	mustOffer(t, s, "h2", impl.HintBlocked)
	mustOffer(t, s, "h3", impl.HintReady)
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h1", "h2", "h3"}) {
		t.Fatalf("Pending = %v, want [h1 h2 h3]", got)
	}
	mustOffer(t, s, "h1", impl.HintBlocked)
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h1", "h2", "h3"}) {
		t.Fatalf("Pending after refreshing h1 = %v, want the original order [h1 h2 h3]", got)
	}
	if got := s.Stats().Registered; got != 3 {
		t.Fatalf("Registered = %d, want 3", got)
	}
}

func TestSuppressionKeepsPendingUntouched(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintReady)
	mustEnter(t, s, impl.ContextLoading)
	mustOffer(t, s, "h2", impl.HintReady)
	mustEnter(t, s, impl.ContextMenu)
	mustOffer(t, s, "h3", impl.HintBlocked)
	want := []string{"h1", "h2", "h3"}
	for i := 0; i < 3; i++ {
		if got := s.Pending(); !reflect.DeepEqual(got, want) {
			t.Fatalf("Pending call %d during suppression = %v, want %v", i, got, want)
		}
	}
	if !s.Suppressed() {
		t.Fatal("Suppressed is false while two contexts are open")
	}
}

func TestReleaseWhileSuppressedReleasesNothing(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintReady)
	mustEnter(t, s, impl.ContextCombat)
	if id := mustRelease(t, s, 5); id != "" {
		t.Fatalf("Release during suppression returned %q, want no hint", id)
	}
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h1"}) {
		t.Fatalf("Pending after a suppressed Release = %v, want [h1]", got)
	}
	if id := mustRelease(t, s, 6); id != "" {
		t.Fatalf("second Release during suppression returned %q, want no hint", id)
	}
}

func TestReleaseSingleHintAfterContextLift(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustEnter(t, s, impl.ContextCutscene)
	mustOffer(t, s, "h1", impl.HintReady)
	if err := s.Leave(impl.ContextCutscene); err != nil {
		t.Fatalf("Leave(cutscene) error = %v, want nil", err)
	}
	if s.Suppressed() {
		t.Fatal("Suppressed stays true after the cutscene layer closed")
	}
	if id := mustRelease(t, s, 10); id != "h1" {
		t.Fatalf("Release(10) after the lift = %q, want h1", id)
	}
	if got := s.Pending(); len(got) != 0 {
		t.Fatalf("Pending after releasing the only hint = %v, want empty", got)
	}
	if got := s.Stats().Released; got != 1 {
		t.Fatalf("Released = %d, want 1", got)
	}
	if got := s.Stats().Shown; got != 1 {
		t.Fatalf("Shown = %d, want 1", got)
	}
}

func TestReleaseAllowsAtMostOnePerTick(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintReady)
	mustOffer(t, s, "h2", impl.HintReady)
	if id := mustRelease(t, s, 10); id != "h1" {
		t.Fatalf("first Release(10) = %q, want h1", id)
	}
	if id := mustRelease(t, s, 10); id != "" {
		t.Fatalf("second Release at the same tick = %q, want no hint", id)
	}
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h2"}) {
		t.Fatalf("Pending after the same-tick Release = %v, want [h2]", got)
	}
	if id := mustRelease(t, s, 11); id != "h2" {
		t.Fatalf("Release(11) = %q, want h2", id)
	}
	if id := mustRelease(t, s, 11); id != "" {
		t.Fatalf("second Release(11) = %q, want no hint", id)
	}
}

func TestReleaseFollowsRegistrationOrder(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintReady)
	mustOffer(t, s, "h2", impl.HintReady)
	mustOffer(t, s, "h3", impl.HintReady)
	steps := []struct {
		tick int64
		want string
	}{
		{1, "h1"},
		{2, "h2"},
		{3, "h3"},
		{4, ""},
	}
	for _, step := range steps {
		if id := mustRelease(t, s, step.tick); id != step.want {
			t.Fatalf("Release(%d) = %q, want %q", step.tick, id, step.want)
		}
	}
	if got := s.Stats().Released; got != 3 {
		t.Fatalf("Released = %d, want 3", got)
	}
}

func TestReleaseDropsUnsatisfiedHints(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintBlocked)
	mustOffer(t, s, "h2", impl.HintBlocked)
	if id := mustRelease(t, s, 1); id != "" {
		t.Fatalf("Release with only blocked hints returned %q, want no hint", id)
	}
	if got := s.Pending(); len(got) != 0 {
		t.Fatalf("Pending after dropping both blocked hints = %v, want empty", got)
	}
	if got := s.Stats().Dropped; got != 2 {
		t.Fatalf("Dropped = %d, want 2", got)
	}
	mustOffer(t, s, "h3", impl.HintReady)
	mustOffer(t, s, "h4", impl.HintBlocked)
	if id := mustRelease(t, s, 2); id != "h3" {
		t.Fatalf("Release(2) = %q, want h3", id)
	}
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h4"}) {
		t.Fatalf("Pending after releasing h3 = %v, want [h4]", got)
	}
	if got := s.Stats().Dropped; got != 2 {
		t.Fatalf("Dropped after releasing h3 = %d, want 2", got)
	}
	if id := mustRelease(t, s, 3); id != "" {
		t.Fatalf("Release(3) with only a blocked hint returned %q, want no hint", id)
	}
	if got := s.Stats().Dropped; got != 3 {
		t.Fatalf("Dropped after dropping h4 = %d, want 3", got)
	}
}

func TestDroppedHintMayBeOfferedAgain(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintBlocked)
	if id := mustRelease(t, s, 1); id != "" {
		t.Fatalf("Release(1) = %q, want no hint", id)
	}
	mustOffer(t, s, "h1", impl.HintReady)
	if got := s.Pending(); !reflect.DeepEqual(got, []string{"h1"}) {
		t.Fatalf("Pending after re-offering the dropped hint = %v, want [h1]", got)
	}
	if id := mustRelease(t, s, 2); id != "h1" {
		t.Fatalf("Release(2) = %q, want h1", id)
	}
	mustOffer(t, s, "h1", impl.HintReady)
	if got := s.Pending(); len(got) != 0 {
		t.Fatalf("Pending after re-offering a displayed hint = %v, want empty", got)
	}
	if got := s.Stats().Registered; got != 1 {
		t.Fatalf("Registered = %d, want 1", got)
	}
	if got := s.Stats().Released; got != 1 {
		t.Fatalf("Released = %d, want 1", got)
	}
}

func TestSnapshotRestoreKeepsContextsAndHints(t *testing.T) {
	s := mustNewSuppression(t, 4)
	mustOffer(t, s, "h1", impl.HintReady)
	if id := mustRelease(t, s, 1); id != "h1" {
		t.Fatalf("Release(1) = %q, want h1", id)
	}
	mustEnter(t, s, impl.ContextCutscene)
	mustOffer(t, s, "h2", impl.HintBlocked)
	mustOffer(t, s, "h3", impl.HintReady)
	mustOffer(t, s, "h4", impl.HintBlocked)

	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot error = %v, want nil", err)
	}
	if !reflect.DeepEqual(snap.Contexts, []string{impl.ContextCutscene}) {
		t.Fatalf("snapshot contexts = %v, want [cutscene]", snap.Contexts)
	}
	if snap.Released != 1 || snap.Tick != 1 {
		t.Fatalf("snapshot Released/Tick = %d/%d, want 1/1", snap.Released, snap.Tick)
	}
	if len(snap.Hints) != 4 {
		t.Fatalf("snapshot holds %d registry entries, want 4", len(snap.Hints))
	}
	if !reflect.DeepEqual(snap.Shown, []string{"h1"}) {
		t.Fatalf("snapshot shown list = %v, want [h1]", snap.Shown)
	}

	restored := mustNewSuppression(t, 4)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore error = %v, want nil", err)
	}
	if !restored.Suppressed() {
		t.Fatal("restored coordinator is not suppressed although a context was open")
	}
	if got := restored.Pending(); !reflect.DeepEqual(got, []string{"h2", "h3", "h4"}) {
		t.Fatalf("Pending after Restore = %v, want [h2 h3 h4]", got)
	}
	if got, want := restored.Stats(), s.Stats(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Stats after Restore = %+v, want %+v", got, want)
	}
	again, err := restored.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot after Restore error = %v, want nil", err)
	}
	if !reflect.DeepEqual(again, snap) {
		t.Fatalf("snapshot round trip = %+v, want %+v", again, snap)
	}
}

func TestRestoreRejectsInvalidSnapshotsAndRepeats(t *testing.T) {
	s := mustNewSuppression(t, 2)
	mustEnter(t, s, impl.ContextMenu)
	mustOffer(t, s, "h1", impl.HintReady)
	snap, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot error = %v, want nil", err)
	}

	target := mustNewSuppression(t, 2)
	bad := []impl.Snapshot{
		{Contexts: []string{"boss"}},
		{Hints: []impl.Hint{{ID: "", State: impl.HintReady, Status: impl.HintWaiting}}},
		{Hints: []impl.Hint{
			{ID: "dup", State: impl.HintReady, Status: impl.HintWaiting},
			{ID: "dup", State: impl.HintBlocked, Status: impl.HintWaiting},
		}},
		{Hints: []impl.Hint{{ID: "h1", State: impl.HintReady, Status: impl.HintShown}}},
		{Hints: []impl.Hint{{ID: "h1", State: impl.HintReady, Status: impl.HintShown}}, Shown: []string{"h1"}, Released: 2},
		{Hints: []impl.Hint{{ID: "h1", State: impl.HintReady, Status: "paused"}}},
		{Hints: []impl.Hint{{ID: "h1", State: impl.HintReady, Status: impl.HintDropped}}, Shown: []string{"h1"}, Released: 1},
		{Hints: []impl.Hint{
			{ID: "h1", State: impl.HintReady, Status: impl.HintWaiting},
			{ID: "h2", State: impl.HintReady, Status: impl.HintWaiting},
			{ID: "h3", State: impl.HintReady, Status: impl.HintWaiting},
		}},
	}
	for i, badSnap := range bad {
		if err := target.Restore(badSnap); !errors.Is(err, impl.ErrInvalidSnapshot) {
			t.Fatalf("Restore(invalid snapshot %d) error = %v, want ErrInvalidSnapshot", i, err)
		}
		if target.Suppressed() || len(target.Pending()) != 0 || target.Stats().Registered != 0 {
			t.Fatalf("Restore(invalid snapshot %d) changed the coordinator state", i)
		}
	}

	if err := target.Restore(snap); err != nil {
		t.Fatalf("Restore(valid snapshot) error = %v, want nil", err)
	}
	if err := target.Restore(snap); err != nil {
		t.Fatalf("repeated Restore(valid snapshot) error = %v, want nil", err)
	}
	if !target.Suppressed() {
		t.Fatal("repeated Restore lost the open context")
	}
	if got := target.Pending(); !reflect.DeepEqual(got, []string{"h1"}) {
		t.Fatalf("Pending after repeated Restore = %v, want [h1]", got)
	}
	if got, want := target.Stats(), s.Stats(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Stats after repeated Restore = %+v, want %+v", got, want)
	}
}
