package task

import (
	"errors"
	"runtime"
	"strings"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-render-20"
)

func newCapability(t *testing.T) *impl.FormatTransferCapability {
	t.Helper()
	c := impl.NewFormatTransferCapability()
	if c == nil {
		t.Fatal("NewFormatTransferCapability returned nil")
	}
	return c
}

func mustFormat(t *testing.T, c *impl.FormatTransferCapability, name string, compressed bool) {
	t.Helper()
	if err := c.RegisterFormat(name, compressed); err != nil {
		t.Fatalf("RegisterFormat(%q, %v) failed: %v", name, compressed, err)
	}
}

func mustPair(t *testing.T, c *impl.FormatTransferCapability, src, dst string, ops ...impl.Op) {
	t.Helper()
	if err := c.RegisterPair(src, dst, ops...); err != nil {
		t.Fatalf("RegisterPair(%q, %q, %v) failed: %v", src, dst, ops, err)
	}
}

func mustPlan(t *testing.T, c *impl.FormatTransferCapability, src, dst string, usage impl.Usage) *impl.Plan {
	t.Helper()
	p, err := c.Plan(src, dst, usage)
	if err != nil {
		t.Fatalf("Plan(%q, %q, %q) failed: %v", src, dst, usage, err)
	}
	if p == nil {
		t.Fatalf("Plan(%q, %q, %q) returned a nil plan", src, dst, usage)
	}
	return p
}

func TestRegisterFormatRejectsBlankAndDuplicate(t *testing.T) {
	c := newCapability(t)
	if err := c.RegisterFormat("", false); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("RegisterFormat with a blank name error = %v, want ErrUnknownFormat", err)
	}
	mustFormat(t, c, "rgba8", false)
	if err := c.RegisterFormat("rgba8", true); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("repeated RegisterFormat error = %v, want ErrUnknownFormat", err)
	}
	mustFormat(t, c, "bc7", true)
	if stats := c.Stats(); stats.Formats != 2 {
		t.Fatalf("Stats after two registrations = %+v, want two formats", stats)
	}
}

func TestRegisterPairRejectsUnknownFormats(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "rgba8", false)
	if err := c.RegisterPair("rgba8", "bc7", impl.OpCopy); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("RegisterPair with an unknown target error = %v, want ErrUnknownFormat", err)
	}
	if err := c.RegisterPair("bc7", "rgba8", impl.OpCopy); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("RegisterPair with an unknown source error = %v, want ErrUnknownFormat", err)
	}
	if stats := c.Stats(); stats.Pairs != 0 {
		t.Fatalf("Stats after rejected pairs = %+v, want no pairs", stats)
	}
	mustPair(t, c, "rgba8", "rgba8", impl.OpCopy)
	if stats := c.Stats(); stats.Pairs != 1 {
		t.Fatalf("Stats after one pair = %+v, want one pair", stats)
	}
}

func TestRegisterPairOverwriteReplacesOps(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "rgba8", false)
	mustFormat(t, c, "rgba16f", false)
	mustPair(t, c, "rgba8", "rgba16f", impl.OpMipGen)
	if _, err := c.Plan("rgba8", "rgba16f", impl.UsageAttachment); !errors.Is(err, impl.ErrOpUnsupported) {
		t.Fatalf("Plan over a mip step on a format without mip support error = %v, want ErrOpUnsupported", err)
	}
	mustPair(t, c, "rgba8", "rgba16f", impl.OpCopy)
	p := mustPlan(t, c, "rgba8", "rgba16f", impl.UsageAttachment)
	steps := c.Steps(p)
	if len(steps) != 1 || steps[0].Op != impl.OpCopy {
		t.Fatalf("plan after the overwrite steps = %+v, want a single copy step", steps)
	}
	if stats := c.Stats(); stats.Pairs != 1 {
		t.Fatalf("Stats after the overwrite = %+v, want the pair counted once", stats)
	}
}

func TestRegisterResolveGatesResolveSteps(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "msaa4", false)
	mustFormat(t, c, "flat", false)
	mustPair(t, c, "msaa4", "flat", impl.OpResolve)
	if _, err := c.Plan("msaa4", "flat", impl.UsageAttachment); !errors.Is(err, impl.ErrOpUnsupported) {
		t.Fatalf("Plan over an unregistered resolve step error = %v, want ErrOpUnsupported", err)
	}
	if err := c.RegisterResolve("missing"); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("RegisterResolve on an unknown format error = %v, want ErrUnknownFormat", err)
	}
	if err := c.RegisterResolve("msaa4"); err != nil {
		t.Fatalf("RegisterResolve(msaa4) failed: %v", err)
	}
	p := mustPlan(t, c, "msaa4", "flat", impl.UsageAttachment)
	steps := c.Steps(p)
	if len(steps) != 1 || steps[0].Src != "msaa4" || steps[0].Dst != "flat" || steps[0].Op != impl.OpResolve {
		t.Fatalf("resolve plan steps = %+v, want one resolve step from msaa4 to flat", steps)
	}
	if err := c.Validate(p); err != nil {
		t.Fatalf("Validate of a resolved plan failed: %v", err)
	}
}

func TestRegisterMipGenRejectsCompressedAndUnknown(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "tex", false)
	mustFormat(t, c, "tex-mip", false)
	mustFormat(t, c, "bc7", true)
	mustPair(t, c, "tex", "tex-mip", impl.OpMipGen)
	if _, err := c.Plan("tex", "tex-mip", impl.UsageAttachment); !errors.Is(err, impl.ErrOpUnsupported) {
		t.Fatalf("Plan before mip registration error = %v, want ErrOpUnsupported", err)
	}
	if err := c.RegisterMipGen("missing"); !errors.Is(err, impl.ErrOpUnsupported) {
		t.Fatalf("RegisterMipGen on an unknown format error = %v, want ErrOpUnsupported", err)
	}
	if err := c.RegisterMipGen("bc7"); !errors.Is(err, impl.ErrOpUnsupported) {
		t.Fatalf("RegisterMipGen on a compressed format error = %v, want ErrOpUnsupported", err)
	}
	if err := c.RegisterMipGen("tex"); err != nil {
		t.Fatalf("RegisterMipGen(tex) failed: %v", err)
	}
	p := mustPlan(t, c, "tex", "tex-mip", impl.UsageAttachment)
	steps := c.Steps(p)
	if len(steps) != 1 || steps[0].Op != impl.OpMipGen {
		t.Fatalf("mip plan steps = %+v, want a single mip step", steps)
	}
}

func TestPlanDirectCopy(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "bgra8", false)
	mustFormat(t, c, "rgba8", false)
	mustPair(t, c, "bgra8", "rgba8", impl.OpCopy)
	p := mustPlan(t, c, "bgra8", "rgba8", impl.UsageAttachment)
	if p.Src != "bgra8" || p.Dst != "rgba8" || p.Usage != impl.UsageAttachment {
		t.Fatalf("plan header = %+v, want bgra8 -> rgba8 for attachment", p)
	}
	if len(p.Steps) != 1 {
		t.Fatalf("direct plan has %d steps, want 1", len(p.Steps))
	}
	if p.Steps[0].Src != "bgra8" || p.Steps[0].Dst != "rgba8" || p.Steps[0].Op != impl.OpCopy {
		t.Fatalf("direct step = %+v, want a copy step bgra8 -> rgba8", p.Steps[0])
	}

	steps := c.Steps(p)
	if len(steps) != 1 {
		t.Fatalf("Steps returned %d steps, want 1", len(steps))
	}
	steps[0].Dst = "tampered"
	again := c.Steps(p)
	if len(again) != 1 || again[0].Dst != "rgba8" {
		t.Fatalf("Steps returned a slice that aliases the plan: %+v", again)
	}

	cleared := mustPlan(t, c, "bgra8", "rgba8", impl.UsageClear)
	if cleared.Usage != impl.UsageClear {
		t.Fatalf("clear plan usage = %q, want %q", cleared.Usage, impl.UsageClear)
	}
	if stats := c.Stats(); stats.Plans != 2 {
		t.Fatalf("Stats after two plans = %+v, want two plans", stats)
	}
}

func TestPlanPrefersDirectOverTwoStep(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "src", false)
	mustFormat(t, c, "mid-a", false)
	mustFormat(t, c, "mid-b", false)
	mustFormat(t, c, "dst", false)
	mustPair(t, c, "src", "mid-a", impl.OpCopy)
	mustPair(t, c, "mid-a", "dst", impl.OpCopy)
	mustPair(t, c, "src", "mid-b", impl.OpCopy)
	mustPair(t, c, "mid-b", "dst", impl.OpCopy)
	mustPair(t, c, "src", "dst", impl.OpCopy)

	p := mustPlan(t, c, "src", "dst", impl.UsageAttachment)
	steps := c.Steps(p)
	if len(steps) != 1 {
		t.Fatalf("plan has %d steps, want the direct one-step path: %+v", len(steps), steps)
	}
	if steps[0].Src != "src" || steps[0].Dst != "dst" || steps[0].Op != impl.OpCopy {
		t.Fatalf("direct step = %+v, want a copy step src -> dst", steps[0])
	}
	if mid, ok := c.Intermediate(p); ok {
		t.Fatalf("direct plan reports intermediate %q", mid)
	}
}

func TestPlanTwoStepChoosesSmallestIntermediate(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "src", false)
	mustFormat(t, c, "zeta", false)
	mustFormat(t, c, "alpha", false)
	mustFormat(t, c, "dst", false)
	mustPair(t, c, "src", "zeta", impl.OpCopy)
	mustPair(t, c, "zeta", "dst", impl.OpCopy)
	mustPair(t, c, "src", "alpha", impl.OpCopy)
	mustPair(t, c, "alpha", "dst", impl.OpCopy)

	p := mustPlan(t, c, "src", "dst", impl.UsageAttachment)
	steps := c.Steps(p)
	if len(steps) != 2 {
		t.Fatalf("plan has %d steps, want the two-step path: %+v", len(steps), steps)
	}
	if steps[0].Src != "src" || steps[0].Dst != "alpha" || steps[0].Op != impl.OpCopy {
		t.Fatalf("first step = %+v, want src -> alpha by copy", steps[0])
	}
	if steps[1].Src != "alpha" || steps[1].Dst != "dst" || steps[1].Op != impl.OpCopy {
		t.Fatalf("second step = %+v, want alpha -> dst by copy", steps[1])
	}
	mid, ok := c.Intermediate(p)
	if !ok || mid != "alpha" {
		t.Fatalf("Intermediate = %q/%v, want alpha/true", mid, ok)
	}

	repeated := mustPlan(t, c, "src", "dst", impl.UsageAttachment)
	repeatedSteps := c.Steps(repeated)
	if len(repeatedSteps) != 2 || repeatedSteps[0].Dst != "alpha" {
		t.Fatalf("repeated plan steps = %+v, want the same alpha intermediate", repeatedSteps)
	}
}

func TestPlanNoPathCountsFailure(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "rgba8", false)
	mustFormat(t, c, "rgba16f", false)
	if p, err := c.Plan("rgba8", "rgba16f", impl.UsageAttachment); !errors.Is(err, impl.ErrNoPath) {
		t.Fatalf("Plan without any registered pair = %+v/%v, want ErrNoPath", p, err)
	}
	if _, err := c.Plan("rgba8", "rgba16f", impl.UsageSampling); !errors.Is(err, impl.ErrNoPath) {
		t.Fatalf("Plan without any registered pair for sampling = %v, want ErrNoPath", err)
	}
	stats := c.Stats()
	if stats.Plans != 0 || stats.NoPath != 2 {
		t.Fatalf("Stats after two failed plans = %+v, want zero plans and two no-path answers", stats)
	}
}

func TestPlanRejectsUnknownFormats(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "rgba8", false)
	if p, err := c.Plan("rgba8", "ghost", impl.UsageAttachment); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("Plan to an unknown format = %+v/%v, want ErrUnknownFormat", p, err)
	}
	if _, err := c.Plan("ghost", "rgba8", impl.UsageAttachment); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("Plan from an unknown format = %v, want ErrUnknownFormat", err)
	}
	stats := c.Stats()
	if stats.Plans != 0 || stats.NoPath != 0 {
		t.Fatalf("Stats after rejected plans = %+v, want the counters untouched", stats)
	}
}

func TestValidateRejectsImplicitConversion(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "a", false)
	mustFormat(t, c, "b", false)
	mustFormat(t, c, "c", false)
	mustPair(t, c, "a", "b", impl.OpCopy)

	missingStep := &impl.Plan{Src: "a", Dst: "c", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "a", Dst: "b", Op: impl.OpCopy},
		{Src: "b", Dst: "c", Op: impl.OpCopy},
	}}
	if err := c.Validate(missingStep); !errors.Is(err, impl.ErrImplicitConversion) {
		t.Fatalf("Validate of an unregistered adjacency error = %v, want ErrImplicitConversion", err)
	}

	wrongOp := &impl.Plan{Src: "a", Dst: "b", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "a", Dst: "b", Op: impl.OpResolve},
	}}
	if err := c.Validate(wrongOp); !errors.Is(err, impl.ErrImplicitConversion) {
		t.Fatalf("Validate of an unregistered operation error = %v, want ErrImplicitConversion", err)
	}
}

func TestValidateChainAndEmptyPlan(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "a", false)
	mustFormat(t, c, "b", false)
	mustFormat(t, c, "c", false)
	mustFormat(t, c, "d", false)
	mustPair(t, c, "a", "b", impl.OpCopy)
	mustPair(t, c, "b", "c", impl.OpCopy)
	mustPair(t, c, "c", "d", impl.OpCopy)

	good := mustPlan(t, c, "a", "b", impl.UsageAttachment)
	if err := c.Validate(good); err != nil {
		t.Fatalf("Validate of a planned path failed: %v", err)
	}
	if err := c.Validate(nil); !errors.Is(err, impl.ErrInvalidPlan) {
		t.Fatalf("Validate(nil) error = %v, want ErrInvalidPlan", err)
	}
	if err := c.Validate(&impl.Plan{}); !errors.Is(err, impl.ErrInvalidPlan) {
		t.Fatalf("Validate of an empty plan error = %v, want ErrInvalidPlan", err)
	}

	gap := &impl.Plan{Src: "a", Dst: "d", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "a", Dst: "b", Op: impl.OpCopy},
		{Src: "c", Dst: "d", Op: impl.OpCopy},
	}}
	if err := c.Validate(gap); !errors.Is(err, impl.ErrInvalidPlan) {
		t.Fatalf("Validate of a broken chain error = %v, want ErrInvalidPlan", err)
	}

	shortEnd := &impl.Plan{Src: "a", Dst: "d", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "a", Dst: "b", Op: impl.OpCopy},
		{Src: "b", Dst: "c", Op: impl.OpCopy},
	}}
	if err := c.Validate(shortEnd); !errors.Is(err, impl.ErrInvalidPlan) {
		t.Fatalf("Validate of a plan that stops before its target error = %v, want ErrInvalidPlan", err)
	}

	wrongStart := &impl.Plan{Src: "c", Dst: "b", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "a", Dst: "b", Op: impl.OpCopy},
	}}
	if err := c.Validate(wrongStart); !errors.Is(err, impl.ErrInvalidPlan) {
		t.Fatalf("Validate of a plan that starts elsewhere error = %v, want ErrInvalidPlan", err)
	}
}

func TestIntermediateAndExplain(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "src", false)
	mustFormat(t, c, "alpha", false)
	mustFormat(t, c, "dst", false)
	mustPair(t, c, "src", "alpha", impl.OpCopy)
	mustPair(t, c, "alpha", "dst", impl.OpCopy)

	p := mustPlan(t, c, "src", "dst", impl.UsageAttachment)
	mid, ok := c.Intermediate(p)
	if !ok || mid != "alpha" {
		t.Fatalf("Intermediate of the two-step plan = %q/%v, want alpha/true", mid, ok)
	}
	text := c.Explain(p)
	if text == "" {
		t.Fatal("Explain returned an empty description for a two-step plan")
	}
	if !strings.Contains(text, "src") || !strings.Contains(text, "dst") || !strings.Contains(text, "alpha") {
		t.Fatalf("Explain = %q, want both endpoints and the intermediate", text)
	}

	if err := c.RegisterPair("src", "dst", impl.OpCopy); err != nil {
		t.Fatalf("RegisterPair(src, dst) failed: %v", err)
	}
	direct := mustPlan(t, c, "src", "dst", impl.UsageAttachment)
	if mid, ok := c.Intermediate(direct); ok || mid != "" {
		t.Fatalf("Intermediate of a direct plan = %q/%v, want empty/false", mid, ok)
	}
	if text := c.Explain(direct); text == "" || !strings.Contains(text, "src") || !strings.Contains(text, "dst") {
		t.Fatalf("Explain of the direct plan = %q, want both endpoints", text)
	}
	if mid, ok := c.Intermediate(nil); ok || mid != "" {
		t.Fatalf("Intermediate(nil) = %q/%v, want empty/false", mid, ok)
	}
}

func TestSnapshotRestoreRoundTrip(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "src", false)
	mustFormat(t, c, "flat", false)
	mustFormat(t, c, "dst", false)
	mustFormat(t, c, "tex", false)
	mustFormat(t, c, "tex-mip", false)
	mustFormat(t, c, "bc7", true)
	if err := c.RegisterResolve("src"); err != nil {
		t.Fatalf("RegisterResolve(src) failed: %v", err)
	}
	if err := c.RegisterMipGen("tex"); err != nil {
		t.Fatalf("RegisterMipGen(tex) failed: %v", err)
	}
	mustPair(t, c, "src", "flat", impl.OpResolve)
	mustPair(t, c, "flat", "dst", impl.OpCopy)
	mustPair(t, c, "src", "dst", impl.OpCopy)
	mustPair(t, c, "tex", "tex-mip", impl.OpMipGen)
	mustPlan(t, c, "src", "dst", impl.UsageAttachment)
	if _, err := c.Plan("dst", "src", impl.UsageAttachment); !errors.Is(err, impl.ErrNoPath) {
		t.Fatalf("Plan(dst, src) error = %v, want ErrNoPath", err)
	}

	snap, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if snap.Generation <= 0 {
		t.Fatalf("snapshot generation = %d, want a positive value", snap.Generation)
	}
	if len(snap.Formats) != 6 || len(snap.Pairs) != 4 {
		t.Fatalf("snapshot holds %d formats and %d pairs, want 6 and 4", len(snap.Formats), len(snap.Pairs))
	}
	if snap.Plans != 1 || snap.NoPath != 1 {
		t.Fatalf("snapshot counters = %d/%d, want one plan and one no-path answer", snap.Plans, snap.NoPath)
	}

	restored := newCapability(t)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if stats := restored.Stats(); stats.Formats != 6 || stats.Pairs != 4 || stats.Plans != 1 || stats.NoPath != 1 {
		t.Fatalf("stats after Restore = %+v, want 6 formats, 4 pairs, 1 plan, 1 no-path", stats)
	}
	p := mustPlan(t, restored, "src", "dst", impl.UsageAttachment)
	if steps := restored.Steps(p); len(steps) != 1 || steps[0].Op != impl.OpCopy {
		t.Fatalf("plan after Restore steps = %+v, want a single copy step", steps)
	}
	resolvePlan := &impl.Plan{Src: "src", Dst: "flat", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "src", Dst: "flat", Op: impl.OpResolve},
	}}
	if err := restored.Validate(resolvePlan); err != nil {
		t.Fatalf("Validate of the restored resolve step failed: %v", err)
	}
	mipPlan := &impl.Plan{Src: "tex", Dst: "tex-mip", Usage: impl.UsageAttachment, Steps: []impl.Step{
		{Src: "tex", Dst: "tex-mip", Op: impl.OpMipGen},
	}}
	if err := restored.Validate(mipPlan); err != nil {
		t.Fatalf("Validate of the restored mip step failed: %v", err)
	}

	plain := newCapability(t)
	mustFormat(t, plain, "src", false)
	mustFormat(t, plain, "flat", false)
	mustPair(t, plain, "src", "flat", impl.OpResolve)
	if err := plain.Validate(resolvePlan); !errors.Is(err, impl.ErrOpUnsupported) {
		t.Fatalf("Validate without a resolve registration error = %v, want ErrOpUnsupported", err)
	}

	if err := restored.Restore(impl.Snapshot{}); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an empty snapshot error = %v, want ErrInvalidSnapshot", err)
	}
	badVersion := snap
	badVersion.Version = snap.Version + 7
	if err := restored.Restore(badVersion); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an unknown snapshot revision error = %v, want ErrInvalidSnapshot", err)
	}
	badGeneration := snap
	badGeneration.Generation = -1
	if err := restored.Restore(badGeneration); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an impossible generation error = %v, want ErrInvalidSnapshot", err)
	}
	badPairs := snap
	badPairs.Pairs = append(append([]impl.PairSpec{}, snap.Pairs...), impl.PairSpec{Src: "src", Dst: "ghost", Ops: []impl.Op{impl.OpCopy}})
	if err := restored.Restore(badPairs); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a snapshot naming an unknown format error = %v, want ErrInvalidSnapshot", err)
	}
	if stats := restored.Stats(); stats.Formats != 6 || stats.Pairs != 4 {
		t.Fatalf("stats after rejected restores = %+v, want the restored table untouched", stats)
	}
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("second Restore of the same snapshot failed: %v", err)
	}
	if stats := restored.Stats(); stats.Formats != 6 || stats.Pairs != 4 || stats.Plans != 1 || stats.NoPath != 1 {
		t.Fatalf("stats after the second Restore = %+v, want the snapshot table and counters", stats)
	}
}

func TestConcurrentPlanSeesConsistentTable(t *testing.T) {
	c := newCapability(t)
	mustFormat(t, c, "src", false)
	mustFormat(t, c, "side", false)
	mustFormat(t, c, "dst", false)
	mustPair(t, c, "src", "dst", impl.OpCopy)
	mustPair(t, c, "src", "side", impl.OpCopy)
	mustPair(t, c, "side", "dst", impl.OpCopy)

	const workers = 8
	const loops = 100
	start := make(chan struct{})
	errCh := make(chan error, workers+1)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				p, err := c.Plan("src", "dst", impl.UsageAttachment)
				if err != nil {
					errCh <- err
					return
				}
				if p == nil || len(p.Steps) != 1 || p.Steps[0].Op != impl.OpCopy {
					errCh <- errors.New("concurrent plan observed an inconsistent step set")
					return
				}
				runtime.Gosched()
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for j := 0; j < loops; j++ {
			if err := c.RegisterPair("src", "side", impl.OpCopy); err != nil {
				errCh <- err
				return
			}
			runtime.Gosched()
		}
	}()
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent plan failed: %v", err)
	}
	stats := c.Stats()
	if stats.Plans != workers*loops {
		t.Fatalf("Stats after concurrent plans = %+v, want %d planned requests", stats, workers*loops)
	}
	if stats.Pairs != 3 {
		t.Fatalf("Stats after concurrent registrations = %+v, want three pairs", stats)
	}
}
