package task

import (
	"errors"
	"math"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-dev-19"
)

func benchConfig() impl.AvailabilityConfig {
	return impl.AvailabilityConfig{
		Equips: map[string][]impl.SlotSpec{
			"blade-a": {{Slot: "edge"}, {Slot: "guard"}, {Slot: "pommel"}, {Slot: "wrap"}},
			"blade-b": {{Slot: "edge"}, {Slot: "guard"}},
			"bare-c":  {{Slot: "edge"}, {Slot: "guard"}},
		},
		RepairLimit: 70,
		BreakLimit:  100,
		FactorStep:  0.1,
		FactorFloor: 0.7,
	}
}

func newBench(t *testing.T) *impl.CriticalSlotAvailability {
	t.Helper()
	c := impl.NewCriticalSlotAvailability(benchConfig())
	if c == nil {
		t.Fatal("NewCriticalSlotAvailability returned nil")
	}
	return c
}

func almostEqual(got, want float64) bool {
	return math.Abs(got-want) < 1e-9
}

func mustMark(t *testing.T, c *impl.CriticalSlotAvailability, equipID, slot string) {
	t.Helper()
	if err := c.MarkCritical(equipID, slot); err != nil {
		t.Fatalf("MarkCritical(%q, %q) failed: %v", equipID, slot, err)
	}
}

func mustImpact(t *testing.T, c *impl.CriticalSlotAvailability, equipID, slot string, amount int) {
	t.Helper()
	if err := c.Impact(equipID, slot, amount); err != nil {
		t.Fatalf("Impact(%q, %q, %d) failed: %v", equipID, slot, amount, err)
	}
}

func mustRepair(t *testing.T, c *impl.CriticalSlotAvailability, equipID, slot string) {
	t.Helper()
	if err := c.Repair(equipID, slot); err != nil {
		t.Fatalf("Repair(%q, %q) failed: %v", equipID, slot, err)
	}
}

func mustSwap(t *testing.T, c *impl.CriticalSlotAvailability, equipID, slot string, intact bool) {
	t.Helper()
	if err := c.SwapIn(equipID, slot, intact); err != nil {
		t.Fatalf("SwapIn(%q, %q, %v) failed: %v", equipID, slot, intact, err)
	}
}

func slotState(t *testing.T, c *impl.CriticalSlotAvailability, equipID, slot string) impl.SlotState {
	t.Helper()
	return c.Judge(equipID, slot)
}

func factorOf(t *testing.T, c *impl.CriticalSlotAvailability, equipID string) float64 {
	t.Helper()
	return c.AttributeFactor(equipID)
}

func TestUnknownEquipRejected(t *testing.T) {
	c := newBench(t)

	if err := c.MarkCritical("ghost", "edge"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("MarkCritical on an unknown equipment error = %v, want ErrUnknownEquip", err)
	}
	if err := c.Impact("ghost", "edge", 10); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("Impact on an unknown equipment error = %v, want ErrUnknownEquip", err)
	}
	if err := c.Repair("ghost", "edge"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("Repair on an unknown equipment error = %v, want ErrUnknownEquip", err)
	}
	if err := c.SwapIn("ghost", "edge", true); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("SwapIn on an unknown equipment error = %v, want ErrUnknownEquip", err)
	}
	if err := c.Assemble("ghost"); !errors.Is(err, impl.ErrUnknownEquip) {
		t.Fatalf("Assemble on an unknown equipment error = %v, want ErrUnknownEquip", err)
	}
	if c.Availability("ghost") {
		t.Fatal("Availability on an unknown equipment = true, want false")
	}
	if got := c.AttributeFactor("ghost"); got != 0 {
		t.Fatalf("AttributeFactor on an unknown equipment = %v, want 0", got)
	}

	mustImpact(t, c, "blade-a", "edge", 50)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) after the rejected calls = %v, want intact", got)
	}
}

func TestUnknownSlotRejected(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")

	if err := c.MarkCritical("blade-a", "ghost"); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("MarkCritical on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if err := c.Impact("blade-a", "ghost", 10); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Impact on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if err := c.Repair("blade-a", "ghost"); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("Repair on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if err := c.SwapIn("blade-a", "ghost", false); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("SwapIn on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if err := c.UnmarkCritical("blade-a", "ghost"); !errors.Is(err, impl.ErrUnknownSlot) {
		t.Fatalf("UnmarkCritical on an unknown slot error = %v, want ErrUnknownSlot", err)
	}
	if got := c.Judge("blade-a", "ghost"); got != impl.SlotUnknown {
		t.Fatalf("Judge(blade-a, ghost) = %v, want unknown", got)
	}
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) after the rejected calls = %v, want intact", got)
	}
}

func TestNonPositiveImpactIgnored(t *testing.T) {
	c := newBench(t)

	if err := c.Impact("blade-a", "edge", 0); err != nil {
		t.Fatalf("Impact with a zero amount error = %v, want success", err)
	}
	if err := c.Impact("blade-a", "edge", -25); err != nil {
		t.Fatalf("Impact with a negative amount error = %v, want success", err)
	}
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) after non-positive impacts = %v, want intact", got)
	}

	mustImpact(t, c, "blade-a", "edge", 40)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) at wear 40 = %v, want intact", got)
	}
	mustImpact(t, c, "blade-a", "edge", 30)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) at the repair limit = %v, want intact", got)
	}
	mustImpact(t, c, "blade-a", "edge", 1)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotRepairable {
		t.Fatalf("Judge(blade-a, edge) just past the repair limit = %v, want repairable", got)
	}
}

func TestImpactAdvancesSlotStates(t *testing.T) {
	c := newBench(t)

	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) at start = %v, want intact", got)
	}
	mustImpact(t, c, "blade-a", "edge", 30)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) at wear 30 = %v, want intact", got)
	}
	mustImpact(t, c, "blade-a", "edge", 50)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotRepairable {
		t.Fatalf("Judge(blade-a, edge) at wear 80 = %v, want repairable", got)
	}
	mustImpact(t, c, "blade-a", "edge", 30)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) at wear 110 = %v, want broken", got)
	}
	if got := slotState(t, c, "blade-a", "guard"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, guard) after wearing edge = %v, want intact", got)
	}
}

func TestBreakBoundaryCountsAsRepairable(t *testing.T) {
	c := newBench(t)

	mustImpact(t, c, "blade-a", "edge", 100)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotRepairable {
		t.Fatalf("Judge(blade-a, edge) at the break limit = %v, want repairable", got)
	}
	mustImpact(t, c, "blade-a", "edge", 1)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) past the break limit = %v, want broken", got)
	}
	mustRepair(t, c, "blade-a", "edge")
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) after Repair = %v, want intact", got)
	}
}

func TestNonCriticalBreaksDegradeFactor(t *testing.T) {
	c := newBench(t)

	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 1) {
		t.Fatalf("AttributeFactor(blade-a) at start = %v, want 1", got)
	}
	mustImpact(t, c, "blade-a", "edge", 105)
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.9) {
		t.Fatalf("AttributeFactor(blade-a) after one broken non-critical slot = %v, want 0.9", got)
	}
	mustImpact(t, c, "blade-a", "guard", 80)
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.9) {
		t.Fatalf("AttributeFactor(blade-a) while one slot is repairable = %v, want 0.9", got)
	}
	mustImpact(t, c, "blade-a", "guard", 25)
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.8) {
		t.Fatalf("AttributeFactor(blade-a) after two broken non-critical slots = %v, want 0.8", got)
	}
	mustImpact(t, c, "blade-a", "pommel", 105)
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.7) {
		t.Fatalf("AttributeFactor(blade-a) after three broken non-critical slots = %v, want 0.7", got)
	}
	mustImpact(t, c, "blade-a", "wrap", 105)
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.7) {
		t.Fatalf("AttributeFactor(blade-a) with the floor reached = %v, want 0.7", got)
	}
}

func TestCriticalBreakMakesItemUnavailableAndKeepsFactor(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")
	mustImpact(t, c, "blade-a", "edge", 105)

	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) with a broken critical slot = true, want false")
	}
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 1) {
		t.Fatalf("AttributeFactor(blade-a) with a broken critical slot = %v, want 1", got)
	}
	if err := c.Assemble("blade-a"); !errors.Is(err, impl.ErrItemUnavailable) {
		t.Fatalf("Assemble(blade-a) with a broken critical slot error = %v, want ErrItemUnavailable", err)
	}
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) = %v, want broken", got)
	}

	stats := c.Stats()
	if stats.Equips != 3 || stats.Slots != 8 || stats.Critical != 1 || stats.Broken != 1 || stats.Unavailable != 1 {
		t.Fatalf("Stats = %+v, want 3 equipment, 8 slots, 1 critical, 1 broken and 1 unavailable", stats)
	}
}

func TestRepairRestoresAvailability(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")
	mustImpact(t, c, "blade-a", "edge", 105)
	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) before Repair = true, want false")
	}

	mustRepair(t, c, "blade-a", "edge")
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) after Repair = %v, want intact", got)
	}
	if !c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) after repairing the critical slot = false, want true")
	}
	if err := c.Assemble("blade-a"); err != nil {
		t.Fatalf("Assemble(blade-a) after repairing the critical slot failed: %v", err)
	}

	mustImpact(t, c, "blade-a", "edge", 10)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotRepairable {
		t.Fatalf("Judge(blade-a, edge) at wear 80 = %v, want repairable", got)
	}
	if !c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) with the critical slot back in the repairable range = false, want true")
	}
	if err := c.Assemble("blade-a"); err != nil {
		t.Fatalf("Assemble(blade-a) with the critical slot repairable failed: %v", err)
	}
}

func TestSwapInBrokenCriticalPartMakesItemUnavailable(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")

	mustSwap(t, c, "blade-a", "edge", false)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) after swapping in a broken part = %v, want broken", got)
	}
	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) after swapping a broken part into a critical slot = true, want false")
	}
	if err := c.Assemble("blade-a"); !errors.Is(err, impl.ErrItemUnavailable) {
		t.Fatalf("Assemble(blade-a) after a broken swap error = %v, want ErrItemUnavailable", err)
	}

	mustSwap(t, c, "blade-a", "edge", true)
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, edge) after swapping in an intact part = %v, want intact", got)
	}
}

func TestCriticalMarkPersistsAcrossSwap(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")
	mustMark(t, c, "blade-a", "guard")
	mustSwap(t, c, "blade-a", "edge", false)
	mustSwap(t, c, "blade-a", "edge", true)

	if err := c.UnmarkCritical("blade-a", "edge"); err != nil {
		t.Fatalf("UnmarkCritical after a swap failed: %v, want the critical mark to survive the swap", err)
	}
	if err := c.UnmarkCritical("blade-a", "edge"); !errors.Is(err, impl.ErrSlotNotCritical) {
		t.Fatalf("UnmarkCritical on an unmarked slot error = %v, want ErrSlotNotCritical", err)
	}
	if err := c.UnmarkCritical("blade-a", "guard"); err != nil {
		t.Fatalf("UnmarkCritical on the remaining critical slot failed: %v", err)
	}
	if err := c.UnmarkCritical("blade-a", "guard"); !errors.Is(err, impl.ErrSlotNotCritical) {
		t.Fatalf("UnmarkCritical on a slot that was never critical error = %v, want ErrSlotNotCritical", err)
	}
}

func TestUnavailableItemSwapsButCannotAssemble(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")
	mustImpact(t, c, "blade-a", "edge", 105)
	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) before the swap = true, want false")
	}

	mustSwap(t, c, "blade-a", "guard", true)
	if got := slotState(t, c, "blade-a", "guard"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, guard) after a swap on an unavailable item = %v, want intact", got)
	}
	if err := c.Assemble("blade-a"); !errors.Is(err, impl.ErrItemUnavailable) {
		t.Fatalf("Assemble(blade-a) while unavailable error = %v, want ErrItemUnavailable", err)
	}

	mustRepair(t, c, "blade-a", "edge")
	if !c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) after Repair = false, want true")
	}
	if err := c.Assemble("blade-a"); err != nil {
		t.Fatalf("Assemble(blade-a) after Repair failed: %v", err)
	}
}

func TestNoCriticalSlotOperationsRejected(t *testing.T) {
	c := newBench(t)

	if err := c.UnmarkCritical("bare-c", "edge"); !errors.Is(err, impl.ErrSlotNotCritical) {
		t.Fatalf("UnmarkCritical on an equipment without critical marks error = %v, want ErrSlotNotCritical", err)
	}
	if err := c.Assemble("bare-c"); !errors.Is(err, impl.ErrNoCriticalSlot) {
		t.Fatalf("Assemble on an equipment without critical marks error = %v, want ErrNoCriticalSlot", err)
	}

	mustMark(t, c, "bare-c", "edge")
	if err := c.Assemble("bare-c"); err != nil {
		t.Fatalf("Assemble after marking a critical slot failed: %v", err)
	}
}

func TestEquipmentsAreIndependent(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")
	mustImpact(t, c, "blade-a", "edge", 105)

	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) with a broken critical slot = true, want false")
	}
	if !c.Availability("blade-b") {
		t.Fatal("Availability(blade-b) = false, want true while its own slots are intact")
	}
	if got := factorOf(t, c, "blade-b"); !almostEqual(got, 1) {
		t.Fatalf("AttributeFactor(blade-b) = %v, want 1", got)
	}
	if got := c.Stats().Unavailable; got != 1 {
		t.Fatalf("Stats().Unavailable = %d, want 1", got)
	}

	mustMark(t, c, "blade-b", "edge")
	mustSwap(t, c, "blade-b", "edge", false)
	if c.Availability("blade-b") {
		t.Fatal("Availability(blade-b) after a broken critical swap = true, want false")
	}
	if got := c.Stats().Unavailable; got != 2 {
		t.Fatalf("Stats().Unavailable after two broken items = %d, want 2", got)
	}

	mustRepair(t, c, "blade-a", "edge")
	if !c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) after Repair = false, want true")
	}
	if got := c.Stats().Unavailable; got != 1 {
		t.Fatalf("Stats().Unavailable after repairing blade-a = %d, want 1", got)
	}
}

func TestSnapshotRestoreKeepsAvailabilityAndFactor(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")
	mustImpact(t, c, "blade-a", "edge", 105)
	mustImpact(t, c, "blade-a", "guard", 105)
	mustImpact(t, c, "blade-a", "pommel", 80)

	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) before Snapshot = true, want false")
	}
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.9) {
		t.Fatalf("AttributeFactor(blade-a) before Snapshot = %v, want 0.9", got)
	}
	if got := c.Stats().Unavailable; got != 1 {
		t.Fatalf("Stats().Unavailable before Snapshot = %d, want 1", got)
	}

	data, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}

	if err := c.Restore([]byte("{broken")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) after a rejected Restore = %v, want broken", got)
	}
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 0.9) {
		t.Fatalf("AttributeFactor(blade-a) after a rejected Restore = %v, want 0.9", got)
	}

	restored := newBench(t)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if got := slotState(t, restored, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) after Restore = %v, want broken", got)
	}
	if got := slotState(t, restored, "blade-a", "guard"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, guard) after Restore = %v, want broken", got)
	}
	if got := slotState(t, restored, "blade-a", "pommel"); got != impl.SlotRepairable {
		t.Fatalf("Judge(blade-a, pommel) after Restore = %v, want repairable", got)
	}
	if restored.Availability("blade-a") {
		t.Fatal("Availability(blade-a) after Restore = true, want false")
	}
	if got := factorOf(t, restored, "blade-a"); !almostEqual(got, 0.9) {
		t.Fatalf("AttributeFactor(blade-a) after Restore = %v, want 0.9", got)
	}
	if err := restored.UnmarkCritical("blade-a", "edge"); err != nil {
		t.Fatalf("UnmarkCritical after Restore failed: %v, want the critical mark to survive the snapshot", err)
	}
	if got := factorOf(t, restored, "blade-a"); !almostEqual(got, 0.8) {
		t.Fatalf("AttributeFactor(blade-a) after unmarking a broken slot = %v, want 0.8", got)
	}

	mustImpact(t, restored, "blade-a", "pommel", 30)
	if got := slotState(t, restored, "blade-a", "pommel"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, pommel) after continued wear = %v, want broken", got)
	}
	if got := factorOf(t, restored, "blade-a"); !almostEqual(got, 0.7) {
		t.Fatalf("AttributeFactor(blade-a) at the floor = %v, want 0.7", got)
	}
	mustRepair(t, restored, "blade-a", "guard")
	if got := slotState(t, restored, "blade-a", "guard"); got != impl.SlotIntact {
		t.Fatalf("Judge(blade-a, guard) after Repair = %v, want intact", got)
	}
	if got := factorOf(t, restored, "blade-a"); !almostEqual(got, 0.8) {
		t.Fatalf("AttributeFactor(blade-a) after repairing one broken slot = %v, want 0.8", got)
	}

	again, err := restored.Snapshot()
	if err != nil {
		t.Fatalf("second Snapshot failed: %v", err)
	}
	third := newBench(t)
	if err := third.Restore(again); err != nil {
		t.Fatalf("second Restore failed: %v", err)
	}
	if got := slotState(t, third, "blade-a", "pommel"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, pommel) after a second round trip = %v, want broken", got)
	}
	if got := factorOf(t, third, "blade-a"); !almostEqual(got, 0.8) {
		t.Fatalf("AttributeFactor(blade-a) after a second round trip = %v, want 0.8", got)
	}
}

func TestConcurrentImpactsAreAtomic(t *testing.T) {
	c := newBench(t)
	mustMark(t, c, "blade-a", "edge")

	const workers = 10
	const perImpact = 11
	start := make(chan struct{})
	errs := make([]error, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = c.Impact("blade-a", "edge", perImpact)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent Impact %d failed: %v", i, err)
		}
	}
	if got := slotState(t, c, "blade-a", "edge"); got != impl.SlotBroken {
		t.Fatalf("Judge(blade-a, edge) after %d concurrent impacts = %v, want broken", workers*perImpact, got)
	}
	if c.Availability("blade-a") {
		t.Fatal("Availability(blade-a) after the concurrent impacts = true, want false")
	}
	if got := factorOf(t, c, "blade-a"); !almostEqual(got, 1) {
		t.Fatalf("AttributeFactor(blade-a) after the concurrent impacts = %v, want 1", got)
	}
}
