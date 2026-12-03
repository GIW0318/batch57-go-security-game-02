package task

import (
	"errors"
	"strings"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-render-19"
)

func newNegotiator(t *testing.T) *impl.DepthStencilFormatNegotiator {
	t.Helper()
	n := impl.NewDepthStencilFormatNegotiator()
	if n == nil {
		t.Fatal("NewDepthStencilFormatNegotiator returned nil")
	}
	return n
}

func mustRegister(t *testing.T, n *impl.DepthStencilFormatNegotiator, name string, depthBits, stencilBits, maxSamples int, usages ...string) {
	t.Helper()
	if err := n.RegisterFormat(name, depthBits, stencilBits, maxSamples, usages...); err != nil {
		t.Fatalf("RegisterFormat(%q, %d, %d, %d, %v) failed: %v", name, depthBits, stencilBits, maxSamples, usages, err)
	}
}

func sameChoice(a, b impl.FormatChoice) bool {
	if a.Name != b.Name || a.Kind != b.Kind || a.DepthFormat != b.DepthFormat || a.StencilFormat != b.StencilFormat {
		return false
	}
	if a.DepthBits != b.DepthBits || a.StencilBits != b.StencilBits || a.Samples != b.Samples || a.Group != b.Group {
		return false
	}
	if len(a.Missing) != len(b.Missing) {
		return false
	}
	for i := range a.Missing {
		if a.Missing[i] != b.Missing[i] {
			return false
		}
	}
	return true
}

func TestRegisterFormatValidatesAndUpdates(t *testing.T) {
	n := newNegotiator(t)
	if err := n.RegisterFormat("", 24, 8, 4); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("RegisterFormat with a blank name error = %v, want ErrUnknownFormat", err)
	}
	if err := n.RegisterFormat("d24", 0, 8, 4); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("RegisterFormat with a zero depth width error = %v, want ErrUnknownFormat", err)
	}
	if stats := n.Stats(); stats.Formats != 0 {
		t.Fatalf("Stats after rejected registrations = %+v, want no formats", stats)
	}

	mustRegister(t, n, "d24", 24, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest)
	if stats := n.Stats(); stats.Formats != 1 || stats.Packed != 1 || stats.Separate != 0 || stats.DepthOnly != 0 {
		t.Fatalf("Stats after one packed registration = %+v, want one packed format", stats)
	}

	mustRegister(t, n, "d24", 32, 8, 8, impl.UsageDepthSample)
	if stats := n.Stats(); stats.Formats != 1 || stats.Packed != 1 {
		t.Fatalf("Stats after re-registration = %+v, want the same single format", stats)
	}
	choice, err := n.Negotiate(impl.FormatRequest{DepthBits: 32, NeedStencil: true, Samples: 4, Usage: impl.UsageDepthSample})
	if err != nil {
		t.Fatalf("Negotiate after re-registration failed: %v", err)
	}
	if choice.Name != "d24" || choice.Kind != impl.KindPacked || choice.DepthBits != 32 || choice.StencilBits != 8 || choice.Samples != 4 {
		t.Fatalf("choice after re-registration = %+v, want d24 packed at 32/8 with 4 samples", choice)
	}
	if _, err := n.Negotiate(impl.FormatRequest{DepthBits: 32, NeedStencil: true, Samples: 4, Usage: "post_depth"}); !errors.Is(err, impl.ErrNoCandidate) {
		t.Fatalf("Negotiate for an undeclared usage error = %v, want ErrNoCandidate", err)
	}
}

func TestNegotiateIsDeterministicAcrossRegistrationOrder(t *testing.T) {
	req := impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample}

	first := newNegotiator(t)
	mustRegister(t, first, "zeta24", 24, 8, 4, impl.UsageDepthSample)
	mustRegister(t, first, "alpha24", 24, 8, 4, impl.UsageDepthSample)
	one, err := first.Negotiate(req)
	if err != nil {
		t.Fatalf("Negotiate failed: %v", err)
	}
	if one.Name != "alpha24" || one.Kind != impl.KindPacked {
		t.Fatalf("choice = %+v, want the lexicographically first packed format alpha24", one)
	}
	two, err := first.Negotiate(req)
	if err != nil {
		t.Fatalf("repeated Negotiate failed: %v", err)
	}
	if !sameChoice(one, two) {
		t.Fatalf("repeated Negotiate = %+v, want the unchanged choice %+v", two, one)
	}

	second := newNegotiator(t)
	mustRegister(t, second, "alpha24", 24, 8, 4, impl.UsageDepthSample)
	mustRegister(t, second, "zeta24", 24, 8, 4, impl.UsageDepthSample)
	other, err := second.Negotiate(req)
	if err != nil {
		t.Fatalf("Negotiate on the reordered registry failed: %v", err)
	}
	if !sameChoice(one, other) {
		t.Fatalf("choice after a different registration order = %+v, want the same choice %+v", other, one)
	}
}

func TestNegotiateRequiresStencilComponent(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d32", 32, 0, 8, impl.UsageDepthSample)
	choice, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample})
	if !errors.Is(err, impl.ErrStencilMissing) {
		t.Fatalf("Negotiate for a stencil request error = %v, want ErrStencilMissing", err)
	}
	if choice.Kind != impl.KindMissing {
		t.Fatalf("failed choice kind = %q, want %q", choice.Kind, impl.KindMissing)
	}
}

func TestNegotiateRejectsInsufficientDepthBits(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d16", 16, 0, 8, impl.UsageDepthSample)
	if _, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, Samples: 1, Usage: impl.UsageDepthSample}); !errors.Is(err, impl.ErrDepthBitsInsufficient) {
		t.Fatalf("Negotiate for a 24 bit depth request error = %v, want ErrDepthBitsInsufficient", err)
	}
	mustRegister(t, n, "d24", 24, 0, 8, impl.UsageDepthSample)
	choice, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, Samples: 1, Usage: impl.UsageDepthSample})
	if err != nil {
		t.Fatalf("Negotiate with a wide enough format failed: %v", err)
	}
	if choice.Name != "d24" || choice.DepthBits != 24 || choice.Samples != 1 {
		t.Fatalf("choice = %+v, want d24 with 24 depth bits", choice)
	}
}

func TestNegotiateRejectsUnsupportedSampleCount(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d24s8", 24, 8, 2, impl.UsageDepthSample, impl.UsageStencilTest)
	if _, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 4, Usage: impl.UsageDepthSample}); !errors.Is(err, impl.ErrSampleCountUnsupported) {
		t.Fatalf("Negotiate for 4 samples error = %v, want ErrSampleCountUnsupported", err)
	}
	choice, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample})
	if err != nil {
		t.Fatalf("Negotiate within the sample ceiling failed: %v", err)
	}
	if choice.Name != "d24s8" || choice.Samples != 2 {
		t.Fatalf("choice = %+v, want d24s8 at 2 samples", choice)
	}
}

func TestNoCandidateReportsAllMissingItems(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d16", 16, 0, 1, impl.UsageDepthSample)
	choice, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 4, Usage: impl.UsageDepthSample})
	if !errors.Is(err, impl.ErrNoCandidate) {
		t.Fatalf("Negotiate with three missing capabilities error = %v, want ErrNoCandidate", err)
	}
	want := []string{impl.MissingStencil, impl.MissingDepthBits, impl.MissingSamples}
	if len(choice.Missing) != len(want) {
		t.Fatalf("missing items = %v, want %v", choice.Missing, want)
	}
	for i := range want {
		if choice.Missing[i] != want[i] {
			t.Fatalf("missing items = %v, want %v", choice.Missing, want)
		}
	}
	if choice.Kind != impl.KindMissing {
		t.Fatalf("failed choice kind = %q, want %q", choice.Kind, impl.KindMissing)
	}
}

func TestCandidatesListOnlyEligibleFormats(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "a16", 16, 0, 4, impl.UsageDepthSample)
	mustRegister(t, n, "b24", 24, 0, 4, impl.UsageDepthSample)
	mustRegister(t, n, "c24s8", 24, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest)

	got := n.Candidates(impl.FormatRequest{DepthBits: 24, Samples: 2, Usage: impl.UsageDepthSample})
	want := []string{"b24", "c24s8"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("Candidates without stencil = %v, want %v", got, want)
	}
	got = n.Candidates(impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample})
	if len(got) != 1 || got[0] != "c24s8" {
		t.Fatalf("Candidates with stencil = %v, want only c24s8", got)
	}
	if got := n.Candidates(impl.FormatRequest{DepthBits: 24, Samples: 2, Usage: "shadow"}); len(got) != 0 {
		t.Fatalf("Candidates for an undeclared usage = %v, want none", got)
	}
}

func TestUnknownFormatQueries(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d24", 24, 8, 4, impl.UsageDepthSample)
	if n.SupportsAspect("nope", impl.AspectDepth) {
		t.Fatal("SupportsAspect reported depth support for an unregistered format")
	}
	if _, err := n.AspectView("nope", impl.AspectDepth); !errors.Is(err, impl.ErrUnknownFormat) {
		t.Fatalf("AspectView on an unregistered format error = %v, want ErrUnknownFormat", err)
	}
	if explain := n.Explain("nope"); !strings.Contains(explain, "not registered") {
		t.Fatalf("Explain on an unregistered format = %q, want it to say the format is not registered", explain)
	}
	explain := n.Explain("d24")
	if !strings.Contains(explain, "depth=24") || !strings.Contains(explain, "stencil=8") || !strings.Contains(explain, "maxSamples=4") {
		t.Fatalf("Explain on a registered format = %q, want its depth, stencil and sample ceiling", explain)
	}
}

func TestPackedFormatPreferredOverSeparate(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d24s8_packed", 24, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest)
	mustRegister(t, n, "depth32_sep", 32, 0, 8, impl.UsageSeparate, impl.UsageDepthSample)
	mustRegister(t, n, "stencil24_sep", 24, 8, 4, impl.UsageSeparate, impl.UsageDepthSample, impl.UsageStencilTest)
	choice, err := n.Negotiate(impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample})
	if err != nil {
		t.Fatalf("Negotiate with packed and separate candidates failed: %v", err)
	}
	if choice.Kind != impl.KindPacked || choice.Name != "d24s8_packed" {
		t.Fatalf("choice = %+v, want the packed format d24s8_packed", choice)
	}
	if stats := n.Stats(); stats.Packed != 1 || stats.Separate != 2 {
		t.Fatalf("Stats = %+v, want one packed and two separate formats", stats)
	}
}

func TestSeparatePairChosenWhenNoPacked(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "depth32_sep", 32, 0, 8, impl.UsageSeparate, impl.UsageDepthSample)
	mustRegister(t, n, "stencil24_sep", 16, 8, 4, impl.UsageSeparate, impl.UsageDepthSample)
	mustRegister(t, n, "astencil24_sep", 16, 8, 4, impl.UsageSeparate, impl.UsageDepthSample)
	req := impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample}
	choice, err := n.Negotiate(req)
	if err != nil {
		t.Fatalf("Negotiate with only separate formats failed: %v", err)
	}
	if choice.Kind != impl.KindSeparate {
		t.Fatalf("choice kind = %q, want %q", choice.Kind, impl.KindSeparate)
	}
	if choice.DepthFormat != "depth32_sep" || choice.StencilFormat != "astencil24_sep" {
		t.Fatalf("separate choice = %+v, want depth32_sep paired with astencil24_sep", choice)
	}
	if choice.Name != "depth32_sep+astencil24_sep" || choice.Samples != 2 || choice.DepthBits != 32 || choice.StencilBits != 8 {
		t.Fatalf("separate choice = %+v, want the first pair name at 2 samples", choice)
	}
	candidates := n.Candidates(req)
	if len(candidates) != 3 || candidates[0] != "astencil24_sep" || candidates[1] != "depth32_sep" || candidates[2] != "stencil24_sep" {
		t.Fatalf("Candidates for the separate request = %v, want the three pair faces sorted", candidates)
	}
}

func TestCombinedAspectOnlyOnPackedFormats(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d24s8", 24, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest)
	mustRegister(t, n, "sep24s8", 24, 8, 8, impl.UsageSeparate, impl.UsageDepthSample)
	for _, aspect := range []string{impl.AspectDepth, impl.AspectStencil, impl.AspectCombined} {
		if !n.SupportsAspect("d24s8", aspect) {
			t.Fatalf("SupportsAspect(d24s8, %q) = false, want true", aspect)
		}
	}
	if !n.SupportsAspect("sep24s8", impl.AspectDepth) || !n.SupportsAspect("sep24s8", impl.AspectStencil) {
		t.Fatal("a separate format must serve its depth and stencil faces")
	}
	if n.SupportsAspect("sep24s8", impl.AspectCombined) {
		t.Fatal("SupportsAspect reported a combined view on a separate format")
	}
	binding, err := n.AspectView("d24s8", impl.AspectCombined)
	if err != nil {
		t.Fatalf("AspectView on a packed combined view failed: %v", err)
	}
	if !binding.Packed || !binding.Complete || binding.Samples != 4 || binding.Group != "d24s8" {
		t.Fatalf("packed combined binding = %+v, want one complete packed group at 4 samples", binding)
	}
	if _, err := n.AspectView("sep24s8", impl.AspectCombined); !errors.Is(err, impl.ErrAspectUnsupported) {
		t.Fatalf("AspectView of a separate combined view error = %v, want ErrAspectUnsupported", err)
	}
}

func TestReregistrationChangesLaterNegotiation(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "a24s8", 24, 8, 2, impl.UsageDepthSample)
	mustRegister(t, n, "b24s8", 24, 8, 2, impl.UsageDepthSample)
	twoSamples := impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample}
	choice, err := n.Negotiate(twoSamples)
	if err != nil {
		t.Fatalf("first Negotiate failed: %v", err)
	}
	if choice.Name != "a24s8" {
		t.Fatalf("first choice = %+v, want a24s8", choice)
	}

	mustRegister(t, n, "a24s8", 24, 8, 1, impl.UsageDepthSample)
	choice, err = n.Negotiate(twoSamples)
	if err != nil {
		t.Fatalf("Negotiate after the update failed: %v", err)
	}
	if choice.Name != "b24s8" || choice.Samples != 2 {
		t.Fatalf("choice after the update = %+v, want b24s8 because a24s8 now caps at one sample", choice)
	}

	oneSample := impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 1, Usage: impl.UsageDepthSample}
	choice, err = n.Negotiate(oneSample)
	if err != nil {
		t.Fatalf("Negotiate at one sample failed: %v", err)
	}
	if choice.Name != "a24s8" || choice.Samples != 1 {
		t.Fatalf("choice at one sample = %+v, want a24s8 again", choice)
	}
}

func TestSelectPreviewDoesNotRecord(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d24", 24, 8, 4, impl.UsageDepthSample)
	req := impl.FormatRequest{DepthBits: 24, Samples: 1, Usage: impl.UsageDepthSample}
	preview, err := n.Select(req)
	if err != nil {
		t.Fatalf("Select failed: %v", err)
	}
	if preview.Name != "d24" || preview.Kind != impl.KindPacked {
		t.Fatalf("Select choice = %+v, want the d24 packed format", preview)
	}
	if stats := n.Stats(); stats.Negotiations != 0 {
		t.Fatalf("Stats after Select = %+v, want no recorded negotiation", stats)
	}

	recorded, err := n.Negotiate(req)
	if err != nil {
		t.Fatalf("Negotiate failed: %v", err)
	}
	if !sameChoice(recorded, preview) {
		t.Fatalf("Negotiate = %+v, want the same choice as Select = %+v", recorded, preview)
	}
	if stats := n.Stats(); stats.Negotiations != 1 || stats.LastKind != impl.KindPacked {
		t.Fatalf("Stats after Negotiate = %+v, want one packed negotiation", stats)
	}
	if _, err := n.Select(impl.FormatRequest{DepthBits: 64, Samples: 1}); !errors.Is(err, impl.ErrDepthBitsInsufficient) {
		t.Fatalf("Select on an unsatisfiable request error = %v, want ErrDepthBitsInsufficient", err)
	}
	if stats := n.Stats(); stats.Negotiations != 1 {
		t.Fatalf("Stats after a failed Select = %+v, want the recorded negotiation untouched", stats)
	}
	last, ok := n.LastChoice()
	if !ok || last.Name != "d24" {
		t.Fatalf("LastChoice = %+v/%v, want the recorded d24 choice", last, ok)
	}
}

func TestSnapshotRestoreReproducesChoice(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "d24s8", 24, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest)
	mustRegister(t, n, "d16", 16, 0, 2, impl.UsageDepthSample)
	req := impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample}
	choice, err := n.Negotiate(req)
	if err != nil {
		t.Fatalf("Negotiate failed: %v", err)
	}
	data, err := n.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}
	if err := n.Restore([]byte("{broken")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	again, err := n.Negotiate(req)
	if err != nil || again.Name != choice.Name {
		t.Fatalf("Negotiate after a rejected Restore = %+v/%v, want the d24s8 choice kept", again, err)
	}

	fresh := newNegotiator(t)
	if err := fresh.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	last, ok := fresh.LastChoice()
	if !ok || last.Name != "d24s8" || last.Kind != impl.KindPacked {
		t.Fatalf("restored LastChoice = %+v/%v, want the packed d24s8 choice", last, ok)
	}
	restored, err := fresh.Negotiate(req)
	if err != nil {
		t.Fatalf("Negotiate after Restore failed: %v", err)
	}
	if restored.Name != choice.Name || restored.Samples != choice.Samples {
		t.Fatalf("choice after Restore = %+v, want the same as before the snapshot %+v", restored, choice)
	}
	if stats := fresh.Stats(); stats.Formats != 2 || stats.Negotiations != 2 {
		t.Fatalf("Stats after Restore and Negotiate = %+v, want two formats and two negotiations", stats)
	}
}

func TestConcurrentRegisterAndNegotiate(t *testing.T) {
	n := newNegotiator(t)
	mustRegister(t, n, "base", 24, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest)
	req := impl.FormatRequest{DepthBits: 24, NeedStencil: true, Samples: 2, Usage: impl.UsageDepthSample}

	const readers = 6
	const loops = 40
	start := make(chan struct{})
	problems := make(chan string, readers*loops+loops)
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				choice, err := n.Negotiate(req)
				if err != nil {
					problems <- "Negotiate while formats change: " + err.Error()
					continue
				}
				if choice.Kind != impl.KindPacked || choice.Name != "base" {
					problems <- "unexpected choice " + choice.Kind + "/" + choice.Name
					continue
				}
				if choice.DepthBits != 24 && choice.DepthBits != 32 {
					problems <- "observed a half-updated depth width"
					continue
				}
				if choice.StencilBits != 8 {
					problems <- "observed a half-updated stencil width"
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for j := 0; j < loops; j++ {
			depthBits := 24
			if j%2 == 0 {
				depthBits = 32
			}
			if err := n.RegisterFormat("base", depthBits, 8, 4, impl.UsageDepthSample, impl.UsageStencilTest); err != nil {
				problems <- "RegisterFormat during negotiation failed: " + err.Error()
			}
		}
	}()
	close(start)
	wg.Wait()
	close(problems)
	for message := range problems {
		t.Errorf("%s", message)
	}

	if stats := n.Stats(); stats.Formats != 1 || stats.Packed != 1 {
		t.Fatalf("Stats after concurrent work = %+v, want one packed format", stats)
	}
	choice, err := n.Negotiate(req)
	if err != nil {
		t.Fatalf("final Negotiate failed: %v", err)
	}
	if choice.Name != "base" || choice.Kind != impl.KindPacked || choice.Samples != 2 || choice.DepthBits < 24 {
		t.Fatalf("final choice = %+v, want base packed with at least 24 depth bits at 2 samples", choice)
	}
}
