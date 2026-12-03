package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-dev-22"
)

func testTiers() impl.Config {
	return impl.Config{TierTicks: []int64{2, 4, 6, 8}}
}

func mustWindow(t *testing.T) *impl.StripResidueWindow {
	t.Helper()
	w := impl.NewStripResidueWindow(testTiers())
	if w == nil {
		t.Fatal("NewStripResidueWindow returned a nil window")
	}
	return w
}

func mustRegister(t *testing.T, w *impl.StripResidueWindow, sigilID string, band int, group string) {
	t.Helper()
	if err := w.RegisterSigil(sigilID, band, group); err != nil {
		t.Fatalf("RegisterSigil(%q, %d, %q) failed: %v", sigilID, band, group, err)
	}
}

func mustAnchor(t *testing.T, w *impl.StripResidueWindow, sigilID, equipID string, slot int) {
	t.Helper()
	if err := w.Anchor(sigilID, equipID, slot); err != nil {
		t.Fatalf("Anchor(%q, %q, %d) failed: %v", sigilID, equipID, slot, err)
	}
}

func mustStrip(t *testing.T, w *impl.StripResidueWindow, equipID string, slot int) impl.StripResult {
	t.Helper()
	res, err := w.Strip(equipID, slot)
	if err != nil {
		t.Fatalf("Strip(%q, %d) failed: %v", equipID, slot, err)
	}
	if !res.Stripped {
		t.Fatalf("Strip(%q, %d) = %+v, want Stripped true", equipID, slot, res)
	}
	return res
}

func cloneSnapshot(s impl.Snapshot) impl.Snapshot {
	out := s
	out.Slots = append([]impl.SlotSnapshot(nil), s.Slots...)
	return out
}

func TestRegisterSigilAndAnchorValidateSigil(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-high", 2, "ember")

	if err := w.RegisterSigil("over-band", 4, "ember"); !errors.Is(err, impl.ErrUnknownSigil) {
		t.Fatalf("RegisterSigil with band past the table error = %v, want ErrUnknownSigil", err)
	}
	if err := w.RegisterSigil("under-band", -1, "ember"); !errors.Is(err, impl.ErrUnknownSigil) {
		t.Fatalf("RegisterSigil with a negative band error = %v, want ErrUnknownSigil", err)
	}
	if err := w.Anchor("never-registered", "blade-1", 0); !errors.Is(err, impl.ErrUnknownSigil) {
		t.Fatalf("Anchor with an unregistered sigil error = %v, want ErrUnknownSigil", err)
	}
	if err := w.Anchor("over-band", "blade-1", 0); !errors.Is(err, impl.ErrUnknownSigil) {
		t.Fatalf("Anchor with an out-of-band sigil error = %v, want ErrUnknownSigil", err)
	}
	if _, err := w.ResidueOf("blade-1", 0); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("ResidueOf after the refused anchors error = %v, want ErrUnknownSlot", err)
	}
}

func TestUnregisteredEquipmentAndSlotRejected(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")

	if _, err := w.Strip("ghost-1", 0); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Strip on an unregistered equipment error = %v, want ErrUnknownSlot", err)
	}
	if _, err := w.ResidueOf("ghost-1", 0); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("ResidueOf on an unregistered equipment error = %v, want ErrUnknownSlot", err)
	}
	if _, err := w.Anchorable("ghost-1", 0, "ember"); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Anchorable on an unregistered equipment error = %v, want ErrUnknownSlot", err)
	}
	if got := w.ResidueTicks("ghost-1", 0); got != 0 {
		t.Fatalf("ResidueTicks on an unregistered equipment = %d, want 0", got)
	}
	if err := w.Anchor("ember-a", "blade-1", -1); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Anchor on a negative slot error = %v, want ErrUnknownSlot", err)
	}
	if _, err := w.Strip("blade-1", -1); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Strip on a negative slot error = %v, want ErrUnknownSlot", err)
	}
	if _, err := w.ResidueOf("blade-1", -1); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("ResidueOf on a negative slot error = %v, want ErrUnknownSlot", err)
	}
	if got := w.ResidueTicks("blade-1", -1); got != 0 {
		t.Fatalf("ResidueTicks on a negative slot = %d, want 0", got)
	}
}

func TestOccupiedSlotRefusesAnotherSigil(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustRegister(t, w, "ember-b", 1, "ember")
	mustRegister(t, w, "frost-a", 2, "frost")

	mustAnchor(t, w, "ember-a", "blade-1", 0)
	if err := w.Anchor("ember-b", "blade-1", 0); !errors.Is(err, impl.ErrResidueActive) {
		t.Fatalf("Anchor on an occupied slot error = %v, want ErrResidueActive", err)
	}
	if err := w.Anchor("frost-a", "blade-1", 0); !errors.Is(err, impl.ErrResidueActive) {
		t.Fatalf("Anchor of another group on an occupied slot error = %v, want ErrResidueActive", err)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
		t.Fatalf("Anchorable on an occupied slot = %v, %v, want false and no error", ok, err)
	}
	if ok, err := w.Anchorable("blade-1", 0, "frost"); err != nil || ok {
		t.Fatalf("Anchorable of another group on an occupied slot = %v, %v, want false and no error", ok, err)
	}
	if got := w.Stats(); got.Anchored != 1 || got.Stripped != 0 || got.Blocked != 2 || got.Expired != 0 {
		t.Fatalf("Stats after one anchor and two refusals = %+v, want Anchored 1 and Blocked 2", got)
	}
}

func TestStripEmptySlotAfterResidueExpiry(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustAnchor(t, w, "ember-a", "blade-1", 0)
	res := mustStrip(t, w, "blade-1", 0)
	if res.ResidueTicks != 6 {
		t.Fatalf("residue length = %d, want 6", res.ResidueTicks)
	}
	if err := w.AdvanceTicks(6); err != nil {
		t.Fatalf("AdvanceTicks(6) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 0 {
		t.Fatalf("residue after the full advance = %d, want 0", got)
	}
	empty, err := w.Strip("blade-1", 0)
	if !errors.Is(err, impl.ErrEmptySlot) {
		t.Fatalf("Strip on an empty slot error = %v, want ErrEmptySlot", err)
	}
	if empty.Stripped || empty.SigilID != "" || empty.ResidueTicks != 0 {
		t.Fatalf("Strip on an empty slot = %+v, want the zero result", empty)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 0 {
		t.Fatalf("residue after the refused strip = %d, want 0", got)
	}
	if got := w.Stats().Expired; got != 1 {
		t.Fatalf("Expired after one residue ran out = %d, want 1", got)
	}
}

func TestStripReturnsSigilAndResidueTicks(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustAnchor(t, w, "ember-a", "blade-1", 0)

	res := mustStrip(t, w, "blade-1", 0)
	if !res.Stripped || res.SigilID != "ember-a" || res.ResidueTicks != 6 {
		t.Fatalf("Strip result = %+v, want the stripped sigil and 6 ticks", res)
	}
	got, err := w.ResidueOf("blade-1", 0)
	if err != nil || got.Group != "ember" || got.Remaining != 6 {
		t.Fatalf("ResidueOf after the strip = %+v, %v, want ember with 6 ticks", got, err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 6 {
		t.Fatalf("ResidueTicks after the strip = %d, want 6", got)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
		t.Fatalf("Anchorable of the same group during residue = %v, %v, want false and no error", ok, err)
	}
	if got := w.Stats(); got.Anchored != 1 || got.Stripped != 1 {
		t.Fatalf("Stats after one anchor and one strip = %+v, want Anchored 1 and Stripped 1", got)
	}
}

func TestResidueLengthFollowsBandNotOrder(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustRegister(t, w, "gale-a", 0, "gale")
	mustRegister(t, w, "gale-b", 0, "gale")

	mustAnchor(t, w, "gale-a", "blade-1", 0)
	first := mustStrip(t, w, "blade-1", 0)
	mustAnchor(t, w, "gale-b", "helm-1", 0)
	second := mustStrip(t, w, "helm-1", 0)
	if first.ResidueTicks != 2 || second.ResidueTicks != 2 {
		t.Fatalf("residue lengths for one band = %d and %d, want 2 and 2", first.ResidueTicks, second.ResidueTicks)
	}
	if err := w.AdvanceTicks(2); err != nil {
		t.Fatalf("AdvanceTicks(2) failed: %v", err)
	}
	mustAnchor(t, w, "ember-a", "blade-1", 0)
	third := mustStrip(t, w, "blade-1", 0)
	if third.ResidueTicks != 6 {
		t.Fatalf("residue length for the higher band = %d, want 6", third.ResidueTicks)
	}
	if third.ResidueTicks <= first.ResidueTicks {
		t.Fatalf("higher band residue = %d, lower band residue = %d, want the higher band longer", third.ResidueTicks, first.ResidueTicks)
	}
	if got := w.ResidueTicks("helm-1", 0); got != 0 {
		t.Fatalf("residue on the second slot after the advance = %d, want 0", got)
	}
}

func TestSameGroupBlockedWhileResidueRemains(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustRegister(t, w, "ember-b", 1, "ember")
	mustAnchor(t, w, "ember-a", "blade-1", 0)
	mustStrip(t, w, "blade-1", 0)

	if err := w.Anchor("ember-b", "blade-1", 0); !errors.Is(err, impl.ErrResidueActive) {
		t.Fatalf("Anchor of the same group during residue error = %v, want ErrResidueActive", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 6 {
		t.Fatalf("residue after the refused anchor = %d, want 6", got)
	}
	if got := w.Stats().Blocked; got != 1 {
		t.Fatalf("Blocked after one refusal = %d, want 1", got)
	}
	if err := w.AdvanceTicks(2); err != nil {
		t.Fatalf("AdvanceTicks(2) failed: %v", err)
	}
	if err := w.Anchor("ember-b", "blade-1", 0); !errors.Is(err, impl.ErrResidueActive) {
		t.Fatalf("Anchor of the same group with residue left error = %v, want ErrResidueActive", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 4 {
		t.Fatalf("residue after the second refused anchor = %d, want 4", got)
	}
	if got := w.Stats(); got.Blocked != 2 || got.Anchored != 1 {
		t.Fatalf("Stats after two refusals = %+v, want Blocked 2 and Anchored 1", got)
	}
}

func TestSameGroupAnchorableAfterTicksReachZero(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 1, "ember")
	mustRegister(t, w, "ember-b", 1, "ember")
	mustAnchor(t, w, "ember-a", "blade-1", 0)
	mustStrip(t, w, "blade-1", 0)

	if err := w.AdvanceTicks(3); err != nil {
		t.Fatalf("AdvanceTicks(3) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 1 {
		t.Fatalf("residue after advancing three of four ticks = %d, want 1", got)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
		t.Fatalf("Anchorable with one tick left = %v, %v, want false and no error", ok, err)
	}
	if err := w.AdvanceTicks(1); err != nil {
		t.Fatalf("AdvanceTicks(1) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 0 {
		t.Fatalf("residue after the last tick = %d, want 0", got)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || !ok {
		t.Fatalf("Anchorable after the residue ran out = %v, %v, want true and no error", ok, err)
	}
	if err := w.Anchor("ember-b", "blade-1", 0); err != nil {
		t.Fatalf("Anchor after the residue ran out failed: %v", err)
	}
	got := w.Stats()
	if got.Anchored != 2 || got.Expired != 1 || got.Blocked != 0 {
		t.Fatalf("Stats after anchoring again = %+v, want Anchored 2, Expired 1 and Blocked 0", got)
	}
}

func TestResidueCountsDownByTickDifference(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "frost-a", 3, "frost")
	mustAnchor(t, w, "frost-a", "blade-1", 0)
	mustStrip(t, w, "blade-1", 0)

	if err := w.AdvanceTicks(3); err != nil {
		t.Fatalf("AdvanceTicks(3) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 5 {
		t.Fatalf("residue after advancing three ticks = %d, want 5", got)
	}
	if err := w.AdvanceTicks(0); err != nil {
		t.Fatalf("AdvanceTicks(0) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 5 {
		t.Fatalf("residue after a zero advance = %d, want 5", got)
	}
	if err := w.AdvanceTicks(4); err != nil {
		t.Fatalf("AdvanceTicks(4) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 1 {
		t.Fatalf("residue after advancing four more ticks = %d, want 1", got)
	}
	if err := w.AdvanceTicks(10); err != nil {
		t.Fatalf("AdvanceTicks(10) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 0 {
		t.Fatalf("residue after overshooting = %d, want 0", got)
	}
	if got, err := w.ResidueOf("blade-1", 0); err != nil || got != (impl.Residue{}) {
		t.Fatalf("ResidueOf after the residue ran out = %+v, %v, want the zero residue", got, err)
	}
	if got := w.Stats().Expired; got != 1 {
		t.Fatalf("Expired after the residue ran out = %d, want 1", got)
	}
	if err := w.AdvanceTicks(2); err != nil {
		t.Fatalf("AdvanceTicks(2) on a cleared slot failed: %v", err)
	}
	if got := w.Stats().Expired; got != 1 {
		t.Fatalf("Expired after further ticks = %d, want 1", got)
	}
}

func TestAdvanceTicksRejectsNegative(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 1, "ember")
	mustAnchor(t, w, "ember-a", "blade-1", 0)
	mustStrip(t, w, "blade-1", 0)

	before, err := w.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if err := w.AdvanceTicks(-1); !errors.Is(err, impl.ErrInvalidTick) {
		t.Fatalf("AdvanceTicks(-1) error = %v, want ErrInvalidTick", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 4 {
		t.Fatalf("residue after a negative advance = %d, want 4", got)
	}
	after, err := w.Snapshot()
	if err != nil {
		t.Fatalf("second Snapshot failed: %v", err)
	}
	if after.Ticks != before.Ticks {
		t.Fatalf("logical ticks after a negative advance = %d, want %d", after.Ticks, before.Ticks)
	}
	if err := w.AdvanceTicks(0); err != nil {
		t.Fatalf("AdvanceTicks(0) failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 4 {
		t.Fatalf("residue after a zero advance = %d, want 4", got)
	}
}

func TestReadOnlyResidueQueries(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 1, "ember")
	mustAnchor(t, w, "ember-a", "blade-1", 0)

	if got, err := w.ResidueOf("blade-1", 0); err != nil || got != (impl.Residue{}) {
		t.Fatalf("ResidueOf on a slot without residue = %+v, %v, want the zero residue", got, err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 0 {
		t.Fatalf("ResidueTicks without residue = %d, want 0", got)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
		t.Fatalf("Anchorable on an occupied slot = %v, %v, want false and no error", ok, err)
	}
	mustStrip(t, w, "blade-1", 0)

	for i := 0; i < 3; i++ {
		if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
			t.Fatalf("Anchorable call %d during residue = %v, %v, want false and no error", i, ok, err)
		}
	}
	if got, err := w.ResidueOf("blade-1", 0); err != nil || got.Group != "ember" || got.Remaining != 4 {
		t.Fatalf("ResidueOf after read-only checks = %+v, %v, want ember with 4 ticks", got, err)
	}
	if got := w.Stats(); got.Anchored != 1 || got.Stripped != 1 || got.Blocked != 0 || got.Expired != 0 {
		t.Fatalf("Stats after read-only checks = %+v, want unchanged counters", got)
	}
	if _, err := w.Anchorable("blade-1", 7, "ember"); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Anchorable on an unregistered slot error = %v, want ErrUnknownSlot", err)
	}
}

func TestSnapshotRestoreKeepsResidueAndCounters(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustRegister(t, w, "gale-a", 0, "gale")

	mustAnchor(t, w, "ember-a", "blade-1", 0)
	mustStrip(t, w, "blade-1", 0)
	mustAnchor(t, w, "gale-a", "helm-1", 0)
	mustStrip(t, w, "helm-1", 0)
	if err := w.AdvanceTicks(2); err != nil {
		t.Fatalf("AdvanceTicks(2) failed: %v", err)
	}
	snap, err := w.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	wantStats := impl.Stats{Anchored: 2, Stripped: 2, Expired: 1}
	if snap.Stats != wantStats {
		t.Fatalf("snapshot stats = %+v, want %+v", snap.Stats, wantStats)
	}
	if err := w.AdvanceTicks(3); err != nil {
		t.Fatalf("AdvanceTicks(3) after the snapshot failed: %v", err)
	}
	mustAnchor(t, w, "gale-a", "helm-1", 0)
	if err := w.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 4 {
		t.Fatalf("residue after Restore = %d, want 4", got)
	}
	if got, err := w.ResidueOf("blade-1", 0); err != nil || got.Group != "ember" || got.Remaining != 4 {
		t.Fatalf("ResidueOf after Restore = %+v, %v, want ember with 4 ticks", got, err)
	}
	if got := w.ResidueTicks("helm-1", 0); got != 0 {
		t.Fatalf("residue on the second slot after Restore = %d, want 0", got)
	}
	if ok, err := w.Anchorable("helm-1", 0, "gale"); err != nil || !ok {
		t.Fatalf("Anchorable after Restore = %v, %v, want true and no error", ok, err)
	}
	if got := w.Stats(); got != wantStats {
		t.Fatalf("Stats after Restore = %+v, want %+v", got, wantStats)
	}
	again, err := w.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot after Restore failed: %v", err)
	}
	if again.Ticks != snap.Ticks {
		t.Fatalf("logical ticks after Restore = %d, want %d", again.Ticks, snap.Ticks)
	}
	if err := w.Restore(snap); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 4 {
		t.Fatalf("residue after a repeated Restore = %d, want 4", got)
	}
	if got := w.Stats(); got != wantStats {
		t.Fatalf("Stats after a repeated Restore = %+v, want %+v", got, wantStats)
	}
}

func TestRestoreRejectsIllegalSnapshot(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 2, "ember")
	mustRegister(t, w, "frost-a", 2, "frost")
	mustAnchor(t, w, "ember-a", "blade-1", 0)
	mustStrip(t, w, "blade-1", 0)
	mustAnchor(t, w, "frost-a", "blade-1", 1)

	snap, err := w.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}

	negTicks := cloneSnapshot(snap)
	negTicks.Ticks = -1

	negRemaining := cloneSnapshot(snap)
	negRemaining.Slots[0].ResidueTicks = -1

	emptyGroup := cloneSnapshot(snap)
	emptyGroup.Slots[0].ResidueGroup = ""

	unknownSigil := cloneSnapshot(snap)
	unknownSigil.Slots[1].SigilID = "ghost-sigil"

	negativeSlot := cloneSnapshot(snap)
	negativeSlot.Slots[1].Slot = -1

	blankEquip := cloneSnapshot(snap)
	blankEquip.Slots[1].EquipID = ""

	negStats := cloneSnapshot(snap)
	negStats.Stats.Blocked = -1

	duplicate := cloneSnapshot(snap)
	duplicate.Slots = append(duplicate.Slots, duplicate.Slots[0])

	cases := []struct {
		name string
		snap impl.Snapshot
	}{
		{"negative tick counter", negTicks},
		{"negative residue", negRemaining},
		{"residue without a group", emptyGroup},
		{"sigil that was never registered", unknownSigil},
		{"negative slot number", negativeSlot},
		{"blank equipment", blankEquip},
		{"negative counter", negStats},
		{"duplicate slot", duplicate},
	}
	for _, tc := range cases {
		if err := w.Restore(tc.snap); !errors.Is(err, impl.ErrInvalidSnapshot) {
			t.Fatalf("Restore with a %s error = %v, want ErrInvalidSnapshot", tc.name, err)
		}
		if got := w.ResidueTicks("blade-1", 0); got != 6 {
			t.Fatalf("residue after a refused restore (%s) = %d, want 6", tc.name, got)
		}
		if got := w.Stats(); got != snap.Stats {
			t.Fatalf("Stats after a refused restore (%s) = %+v, want %+v", tc.name, got, snap.Stats)
		}
	}
	if err := w.Restore(snap); err != nil {
		t.Fatalf("Restore of the valid snapshot failed: %v", err)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
		t.Fatalf("Anchorable after the valid Restore = %v, %v, want false and no error", ok, err)
	}
}

func TestConcurrentAnchorsKeepOneSigil(t *testing.T) {
	w := mustWindow(t)
	ids := []string{"ember-0", "ember-1", "ember-2", "ember-3", "ember-4", "ember-5", "ember-6", "ember-7"}
	for _, id := range ids {
		mustRegister(t, w, id, 1, "ember")
	}

	errs := make([]error, len(ids))
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(len(ids))
	for i, id := range ids {
		go func(i int, id string) {
			defer wg.Done()
			<-start
			errs[i] = w.Anchor(id, "blade-1", 0)
		}(i, id)
	}
	close(start)
	wg.Wait()

	anchored := 0
	blocked := 0
	for _, err := range errs {
		switch {
		case err == nil:
			anchored++
		case errors.Is(err, impl.ErrResidueActive):
			blocked++
		default:
			t.Fatalf("concurrent Anchor error = %v, want nil or ErrResidueActive", err)
		}
	}
	if anchored != 1 || blocked != len(ids)-1 {
		t.Fatalf("concurrent anchors: %d succeeded and %d were blocked, want 1 and %d", anchored, blocked, len(ids)-1)
	}
	if got := w.Stats(); got.Anchored != 1 || got.Blocked != len(ids)-1 {
		t.Fatalf("Stats after the concurrent anchors = %+v, want Anchored 1 and Blocked %d", got, len(ids)-1)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 0 {
		t.Fatalf("residue after the concurrent anchors = %d, want 0", got)
	}
	if ok, err := w.Anchorable("blade-1", 0, "ember"); err != nil || ok {
		t.Fatalf("Anchorable after the concurrent anchors = %v, %v, want false and no error", ok, err)
	}
}

func TestStatsTrackAnchorsStripsBlocksAndExpiries(t *testing.T) {
	w := mustWindow(t)
	mustRegister(t, w, "ember-a", 1, "ember")
	mustRegister(t, w, "ember-b", 1, "ember")
	mustRegister(t, w, "gale-a", 0, "gale")

	mustAnchor(t, w, "ember-a", "blade-1", 0)
	if err := w.Anchor("ember-a", "blade-1", 0); !errors.Is(err, impl.ErrResidueActive) {
		t.Fatalf("second Anchor on the occupied slot error = %v, want ErrResidueActive", err)
	}
	mustAnchor(t, w, "gale-a", "helm-1", 0)
	mustStrip(t, w, "helm-1", 0)
	if err := w.Anchor("gale-a", "helm-1", 0); !errors.Is(err, impl.ErrResidueActive) {
		t.Fatalf("Anchor during the same-group residue error = %v, want ErrResidueActive", err)
	}
	mustStrip(t, w, "blade-1", 0)
	if err := w.AdvanceTicks(2); err != nil {
		t.Fatalf("AdvanceTicks(2) failed: %v", err)
	}
	got := w.Stats()
	want := impl.Stats{Anchored: 2, Stripped: 2, Blocked: 2, Expired: 1}
	if got != want {
		t.Fatalf("Stats = %+v, want %+v", got, want)
	}
	if got := w.ResidueTicks("blade-1", 0); got != 2 {
		t.Fatalf("blade residue = %d, want 2", got)
	}
	if got := w.ResidueTicks("helm-1", 0); got != 0 {
		t.Fatalf("helm residue = %d, want 0", got)
	}
}
