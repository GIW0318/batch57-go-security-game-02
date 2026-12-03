package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-dev-20"
)

func devConfig() impl.Config {
	return impl.Config{
		MaxGeneration: 4,
		MaxWear:       200,
		FailThreshold: 60,
		Equips: []impl.EquipSpec{
			{EquipID: "rifle-1", Slots: []string{"blade", "core"}},
			{EquipID: "vest-1", Slots: []string{"chest", "strap"}},
		},
	}
}

func mustGuard(t *testing.T, cfg impl.Config) *impl.WearGenerationGuard {
	t.Helper()
	g, err := impl.NewWearGenerationGuard(cfg)
	if err != nil {
		t.Fatalf("NewWearGenerationGuard failed: %v", err)
	}
	if g == nil {
		t.Fatal("NewWearGenerationGuard returned a nil guard")
	}
	return g
}

func TestUnknownEquipQueriesFail(t *testing.T) {
	g := mustGuard(t, devConfig())

	if gen, err := g.Generation("ghost-1"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("Generation on unknown equipment = %d, %v, want ErrUnknownEquip", gen, err)
	}
	if wear, err := g.WearOf("ghost-1", "blade"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("WearOf on unknown equipment = %d, %v, want ErrUnknownEquip", wear, err)
	}
	if parts, err := g.SpareParts("ghost-1"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("SpareParts on unknown equipment = %v, %v, want ErrUnknownEquip", parts, err)
	}
	if ok, err := g.Availability("ghost-1"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("Availability on unknown equipment = %v, %v, want ErrUnknownEquip", ok, err)
	}
}

func TestAdvanceRaisesGenerationForOneEquip(t *testing.T) {
	g := mustGuard(t, devConfig())

	gen, err := g.Advance("rifle-1")
	if err != nil || gen != 1 {
		t.Fatalf("first Advance = %d, %v, want 1 and no error", gen, err)
	}
	if got, err := g.Generation("rifle-1"); err != nil || got != 1 {
		t.Fatalf("Generation after first Advance = %d, %v, want 1", got, err)
	}
	gen, err = g.Advance("rifle-1")
	if err != nil || gen != 2 {
		t.Fatalf("second Advance = %d, %v, want 2 and no error", gen, err)
	}
	if got, err := g.Generation("rifle-1"); err != nil || got != 2 {
		t.Fatalf("Generation after second Advance = %d, %v, want 2", got, err)
	}
	if got, err := g.Generation("vest-1"); err != nil || got != 0 {
		t.Fatalf("untouched equipment generation = %d, %v, want 0", got, err)
	}
}

func TestAdvanceStopsAtGenerationCeiling(t *testing.T) {
	cfg := devConfig()
	cfg.MaxGeneration = 2
	g := mustGuard(t, cfg)

	if _, err := g.Advance("vest-1"); err != nil {
		t.Fatalf("first Advance failed: %v", err)
	}
	if _, err := g.Advance("vest-1"); err != nil {
		t.Fatalf("second Advance failed: %v", err)
	}
	if _, err := g.Advance("vest-1"); !errors.Is(err, impl.ErrGenerationOverflow) {
		t.Fatalf("Advance at the ceiling error = %v, want ErrGenerationOverflow", err)
	}
	if got, err := g.Generation("vest-1"); err != nil || got != 2 {
		t.Fatalf("generation after refused Advance = %d, %v, want 2", got, err)
	}
}

func TestIssueWarrantDeduplicatesAndTracksGeneration(t *testing.T) {
	g := mustGuard(t, devConfig())

	first, err := g.IssueWarrant("rifle-1", "impact-a")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if first.EquipID != "rifle-1" || first.ImpactID != "impact-a" || first.Generation != 0 {
		t.Fatalf("first warrant = %+v, want rifle-1/impact-a at generation 0", first)
	}
	again, err := g.IssueWarrant("rifle-1", "impact-a")
	if err != nil || again != first {
		t.Fatalf("repeated IssueWarrant = %+v, %v, want the original receipt", again, err)
	}
	if _, err := g.Advance("rifle-1"); err != nil {
		t.Fatalf("Advance failed: %v", err)
	}
	afterSwap, err := g.IssueWarrant("rifle-1", "impact-a")
	if err != nil || afterSwap != first {
		t.Fatalf("IssueWarrant for an existing number after a swap = %+v, %v, want the original receipt", afterSwap, err)
	}
	fresh, err := g.IssueWarrant("rifle-1", "impact-b")
	if err != nil || fresh.Generation != 1 {
		t.Fatalf("warrant for a new number after a swap = %+v, %v, want generation 1", fresh, err)
	}
	if _, err := g.IssueWarrant("ghost-1", "impact-c"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("IssueWarrant on unknown equipment error = %v, want ErrUnknownEquip", err)
	}

	snap, err := g.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Warrants) != 2 {
		t.Fatalf("registered warrant count = %d, want 2", len(snap.Warrants))
	}
}

func TestImpactRejectsUnissuedWarrant(t *testing.T) {
	g := mustGuard(t, devConfig())

	err := g.Impact(impl.Warrant{EquipID: "rifle-1", ImpactID: "impact-x", Generation: 0}, "blade", 15)
	if !errors.Is(err, impl.ErrUnknownWarrant) {
		t.Fatalf("Impact with an unissued receipt error = %v, want ErrUnknownWarrant", err)
	}
	if wear, err := g.WearOf("rifle-1", "blade"); err != nil || wear != 0 {
		t.Fatalf("blade wear after a refused receipt = %d, %v, want 0", wear, err)
	}
}

func TestImpactAddsWearToTheNamedSlot(t *testing.T) {
	g := mustGuard(t, devConfig())

	w, err := g.IssueWarrant("rifle-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "blade", 25); err != nil {
		t.Fatalf("Impact on blade failed: %v", err)
	}
	if wear, err := g.WearOf("rifle-1", "blade"); err != nil || wear != 25 {
		t.Fatalf("blade wear = %d, %v, want 25", wear, err)
	}
	if wear, err := g.WearOf("rifle-1", "core"); err != nil || wear != 0 {
		t.Fatalf("core wear = %d, %v, want 0", wear, err)
	}
}

func TestImpactAccumulatesSuccessiveReceiptsInOrder(t *testing.T) {
	g := mustGuard(t, devConfig())

	w, err := g.IssueWarrant("rifle-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "blade", 12); err != nil {
		t.Fatalf("first blade Impact failed: %v", err)
	}
	if err := g.Impact(w, "blade", 18); err != nil {
		t.Fatalf("second blade Impact failed: %v", err)
	}
	if err := g.Impact(w, "core", 7); err != nil {
		t.Fatalf("core Impact failed: %v", err)
	}
	if wear, err := g.WearOf("rifle-1", "blade"); err != nil || wear != 30 {
		t.Fatalf("blade wear = %d, %v, want 30", wear, err)
	}
	if wear, err := g.WearOf("rifle-1", "core"); err != nil || wear != 7 {
		t.Fatalf("core wear = %d, %v, want 7", wear, err)
	}
}

func TestWearHoldsAtSlotCeiling(t *testing.T) {
	cfg := devConfig()
	cfg.MaxWear = 40
	g := mustGuard(t, cfg)

	w, err := g.IssueWarrant("rifle-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "blade", 30); err != nil {
		t.Fatalf("Impact below the ceiling failed: %v", err)
	}
	if err := g.Impact(w, "blade", 25); err != nil {
		t.Fatalf("Impact at the ceiling failed: %v", err)
	}
	if wear, err := g.WearOf("rifle-1", "blade"); err != nil || wear != 40 {
		t.Fatalf("blade wear = %d, %v, want the 40 ceiling", wear, err)
	}
	if err := g.Impact(w, "blade", 10); err != nil {
		t.Fatalf("Impact past the ceiling failed: %v", err)
	}
	if wear, err := g.WearOf("rifle-1", "blade"); err != nil || wear != 40 {
		t.Fatalf("blade wear after one more Impact = %d, %v, want the 40 ceiling", wear, err)
	}
}

func TestUnknownSlotIsRejected(t *testing.T) {
	g := mustGuard(t, devConfig())

	w, err := g.IssueWarrant("rifle-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "grip", 9); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Impact on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if _, err := g.WearOf("rifle-1", "grip"); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("WearOf on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if wear, err := g.WearOf("rifle-1", "blade"); err != nil || wear != 0 {
		t.Fatalf("blade wear after a refused slot = %d, %v, want 0", wear, err)
	}
}

func TestSparePartsKeepRemovedWearAndFailureMode(t *testing.T) {
	g := mustGuard(t, devConfig())

	parts, err := g.SpareParts("vest-1")
	if err != nil || len(parts) != 0 {
		t.Fatalf("spare area before any swap = %v, %v, want an empty list", parts, err)
	}
	w, err := g.IssueWarrant("vest-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "chest", 25); err != nil {
		t.Fatalf("chest Impact failed: %v", err)
	}
	if err := g.Impact(w, "strap", 75); err != nil {
		t.Fatalf("strap Impact failed: %v", err)
	}
	if _, err := g.Advance("vest-1"); err != nil {
		t.Fatalf("Advance failed: %v", err)
	}

	parts, err = g.SpareParts("vest-1")
	if err != nil {
		t.Fatalf("SpareParts failed: %v", err)
	}
	if len(parts) != 2 {
		t.Fatalf("spare part count = %d, want 2", len(parts))
	}
	if parts[0].Slot != "chest" || parts[0].Wear != 25 || parts[0].Failed {
		t.Fatalf("chest spare = %+v, want wear 25 and normal", parts[0])
	}
	if parts[1].Slot != "strap" || parts[1].Wear != 75 || !parts[1].Failed {
		t.Fatalf("strap spare = %+v, want wear 75 and failed", parts[1])
	}
	if wear, err := g.WearOf("vest-1", "chest"); err != nil || wear != 0 {
		t.Fatalf("chest main wear after the swap = %d, %v, want 0", wear, err)
	}
}

func TestAvailabilityFollowsMainSlotsOnly(t *testing.T) {
	cfg := devConfig()
	cfg.FailThreshold = 40
	g := mustGuard(t, cfg)

	if ok, err := g.Availability("rifle-1"); err != nil || !ok {
		t.Fatalf("initial availability = %v, %v, want true", ok, err)
	}
	w, err := g.IssueWarrant("rifle-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "blade", 20); err != nil {
		t.Fatalf("first blade Impact failed: %v", err)
	}
	if ok, err := g.Availability("rifle-1"); err != nil || !ok {
		t.Fatalf("availability below the threshold = %v, %v, want true", ok, err)
	}
	if err := g.Impact(w, "blade", 20); err != nil {
		t.Fatalf("second blade Impact failed: %v", err)
	}
	if ok, err := g.Availability("rifle-1"); err != nil || ok {
		t.Fatalf("availability with a failed main slot = %v, %v, want false", ok, err)
	}
	if _, err := g.Advance("rifle-1"); err != nil {
		t.Fatalf("Advance failed: %v", err)
	}
	if ok, err := g.Availability("rifle-1"); err != nil || !ok {
		t.Fatalf("availability after the failed part moved to the spare area = %v, %v, want true", ok, err)
	}

	next, err := g.IssueWarrant("rifle-1", "impact-2")
	if err != nil {
		t.Fatalf("IssueWarrant after swap failed: %v", err)
	}
	if err := g.Impact(next, "blade", 40); err != nil {
		t.Fatalf("blade Impact failed: %v", err)
	}
	if err := g.Impact(next, "core", 40); err != nil {
		t.Fatalf("core Impact failed: %v", err)
	}
	if ok, err := g.Availability("rifle-1"); err != nil || ok {
		t.Fatalf("availability with both main slots failed = %v, %v, want false", ok, err)
	}
	if _, err := g.Advance("rifle-1"); err != nil {
		t.Fatalf("second Advance failed: %v", err)
	}
	if ok, err := g.Availability("rifle-1"); err != nil || !ok {
		t.Fatalf("availability with a fully failed spare area = %v, %v, want true", ok, err)
	}
}

func TestStatsFollowTheCurrentGenerationOnly(t *testing.T) {
	g := mustGuard(t, devConfig())

	w, err := g.IssueWarrant("rifle-1", "impact-1")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(w, "blade", 20); err != nil {
		t.Fatalf("blade Impact failed: %v", err)
	}
	if err := g.Impact(w, "core", 35); err != nil {
		t.Fatalf("core Impact failed: %v", err)
	}
	if err := g.Impact(impl.Warrant{EquipID: "rifle-1", ImpactID: "impact-missing", Generation: 0}, "blade", 5); !errors.Is(err, impl.ErrUnknownWarrant) {
		t.Fatalf("Impact with an unissued receipt error = %v, want ErrUnknownWarrant", err)
	}

	stats := g.Stats()
	if stats.Impacts != 2 || stats.Rejected != 1 {
		t.Fatalf("impact counters = %+v, want 2 accepted and 1 refused", stats)
	}
	if stats.Wear != 55 {
		t.Fatalf("wear total = %d, want 55", stats.Wear)
	}
	if stats.Generation != 0 {
		t.Fatalf("generation = %d, want 0", stats.Generation)
	}

	if _, err := g.Advance("rifle-1"); err != nil {
		t.Fatalf("Advance failed: %v", err)
	}
	stats = g.Stats()
	if stats.Wear != 0 {
		t.Fatalf("wear total after the swap = %d, want the current generation only", stats.Wear)
	}
	if stats.Generation != 1 {
		t.Fatalf("generation after the swap = %d, want 1", stats.Generation)
	}
	if stats.Impacts != 2 || stats.Rejected != 1 {
		t.Fatalf("impact counters after the swap = %+v, want them unchanged", stats)
	}

	next, err := g.IssueWarrant("rifle-1", "impact-2")
	if err != nil {
		t.Fatalf("IssueWarrant after swap failed: %v", err)
	}
	if err := g.Impact(next, "blade", 12); err != nil {
		t.Fatalf("blade Impact after swap failed: %v", err)
	}
	stats = g.Stats()
	if stats.Wear != 12 || stats.Impacts != 3 || stats.Rejected != 1 || stats.Generation != 1 {
		t.Fatalf("stats after the first current-generation impact = %+v, want wear 12 and 3 accepted", stats)
	}
}

func TestSnapshotRestoreKeepsGenerationSlotsAndWarrants(t *testing.T) {
	cfg := devConfig()
	g := mustGuard(t, cfg)

	old, err := g.IssueWarrant("rifle-1", "impact-old")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}
	if err := g.Impact(old, "blade", 18); err != nil {
		t.Fatalf("blade Impact failed: %v", err)
	}
	if _, err := g.Advance("rifle-1"); err != nil {
		t.Fatalf("Advance failed: %v", err)
	}
	fresh, err := g.IssueWarrant("rifle-1", "impact-new")
	if err != nil {
		t.Fatalf("IssueWarrant after swap failed: %v", err)
	}
	if err := g.Impact(fresh, "core", 22); err != nil {
		t.Fatalf("core Impact failed: %v", err)
	}

	snap, err := g.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Equips) != 2 || len(snap.Warrants) != 2 {
		t.Fatalf("snapshot shape = %d equips, %d warrants, want 2 and 2", len(snap.Equips), len(snap.Warrants))
	}

	restored := mustGuard(t, cfg)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if gen, err := restored.Generation("rifle-1"); err != nil || gen != 1 {
		t.Fatalf("restored generation = %d, %v, want 1", gen, err)
	}
	if wear, err := restored.WearOf("rifle-1", "core"); err != nil || wear != 22 {
		t.Fatalf("restored core wear = %d, %v, want 22", wear, err)
	}
	if wear, err := restored.WearOf("rifle-1", "blade"); err != nil || wear != 0 {
		t.Fatalf("restored blade wear = %d, %v, want 0", wear, err)
	}
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("second Restore of the same snapshot failed: %v", err)
	}
	if wear, err := restored.WearOf("rifle-1", "core"); err != nil || wear != 22 {
		t.Fatalf("core wear after the repeated Restore = %d, %v, want 22", wear, err)
	}
	if err := restored.Impact(fresh, "core", 8); err != nil {
		t.Fatalf("Impact with a restored receipt failed: %v", err)
	}
	if wear, err := restored.WearOf("rifle-1", "core"); err != nil || wear != 30 {
		t.Fatalf("core wear after a restored receipt = %d, %v, want 30", wear, err)
	}
}

func TestRestoreRejectsIllegalSnapshots(t *testing.T) {
	g := mustGuard(t, devConfig())

	snap, err := g.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	bad := snap
	bad.Equips = append([]impl.EquipSnapshot{}, snap.Equips...)
	bad.Equips[0].EquipID = "ghost-1"
	if err := g.Restore(bad); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a snapshot with an unknown equipment error = %v, want ErrInvalidSnapshot", err)
	}
	if gen, err := g.Generation("rifle-1"); err != nil || gen != 0 {
		t.Fatalf("generation after a refused Restore = %d, %v, want 0", gen, err)
	}
	if ok, err := g.Availability("rifle-1"); err != nil || !ok {
		t.Fatalf("availability after a refused Restore = %v, %v, want true", ok, err)
	}

	negative := snap
	negative.Equips = append([]impl.EquipSnapshot{}, snap.Equips...)
	negative.Equips[1].Generation = -1
	if err := g.Restore(negative); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a snapshot with a negative generation error = %v, want ErrInvalidSnapshot", err)
	}
}

func TestConcurrentIssueAndImpactStayWhole(t *testing.T) {
	cfg := devConfig()
	cfg.MaxWear = 100000
	g := mustGuard(t, cfg)

	base, err := g.IssueWarrant("rifle-1", "impact-base")
	if err != nil {
		t.Fatalf("IssueWarrant failed: %v", err)
	}

	const issuers = 8
	dup := make([]impl.Warrant, issuers)
	issueErrs := make([]error, issuers)
	start := make(chan struct{})
	var issueWG sync.WaitGroup
	for i := 0; i < issuers; i++ {
		issueWG.Add(1)
		go func(i int) {
			defer issueWG.Done()
			<-start
			dup[i], issueErrs[i] = g.IssueWarrant("rifle-1", "impact-dup")
		}(i)
	}
	close(start)
	issueWG.Wait()
	for i := 0; i < issuers; i++ {
		if issueErrs[i] != nil {
			t.Fatalf("concurrent IssueWarrant %d failed: %v", i, issueErrs[i])
		}
		if dup[i] != dup[0] {
			t.Fatalf("concurrent IssueWarrant %d = %+v, want the shared receipt %+v", i, dup[i], dup[0])
		}
	}
	if dup[0].ImpactID != "impact-dup" || dup[0].Generation != 0 {
		t.Fatalf("shared receipt = %+v, want impact-dup at generation 0", dup[0])
	}
	snap, err := g.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	dupCount := 0
	for _, w := range snap.Warrants {
		if w.ImpactID == "impact-dup" {
			dupCount++
		}
	}
	if dupCount != 1 {
		t.Fatalf("registered impact-dup count = %d, want 1", dupCount)
	}

	const workers = 24
	amount := 7
	errs := make(chan error, workers)
	start2 := make(chan struct{})
	var impactWG sync.WaitGroup
	for i := 0; i < workers; i++ {
		impactWG.Add(1)
		go func() {
			defer impactWG.Done()
			<-start2
			errs <- g.Impact(base, "blade", amount)
		}()
	}
	var advanceErr error
	var advanceWG sync.WaitGroup
	advanceWG.Add(1)
	go func() {
		defer advanceWG.Done()
		<-start2
		_, advanceErr = g.Advance("rifle-1")
	}()
	close(start2)
	impactWG.Wait()
	advanceWG.Wait()
	close(errs)
	if advanceErr != nil {
		t.Fatalf("concurrent Advance failed: %v", advanceErr)
	}

	accepted := 0
	for err := range errs {
		if err == nil {
			accepted++
		}
	}
	mainWear, err := g.WearOf("rifle-1", "blade")
	if err != nil {
		t.Fatalf("WearOf(blade) failed: %v", err)
	}
	parts, err := g.SpareParts("rifle-1")
	if err != nil {
		t.Fatalf("SpareParts failed: %v", err)
	}
	spareWear := 0
	for _, part := range parts {
		if part.Slot == "blade" {
			spareWear = part.Wear
		}
	}
	if total := mainWear + spareWear; total != accepted*amount {
		t.Fatalf("blade wear main=%d spare=%d total=%d, want %d whole impacts of %d", mainWear, spareWear, total, accepted, amount)
	}
	if wear, err := g.WearOf("rifle-1", "core"); err != nil || wear != 0 {
		t.Fatalf("core wear after the concurrent impacts = %d, %v, want 0", wear, err)
	}
	if stats := g.Stats(); stats.Impacts != accepted {
		t.Fatalf("accepted impact counter = %d, want %d", stats.Impacts, accepted)
	}
}
