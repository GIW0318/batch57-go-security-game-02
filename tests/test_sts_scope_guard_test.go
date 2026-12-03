package task

import (
	"errors"
	"runtime"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-net-21"
)

func newGuard(t *testing.T, maxHosts int) *impl.StsScopeGuard {
	t.Helper()
	g := impl.NewStsScopeGuard(maxHosts)
	if g == nil {
		t.Fatal("NewStsScopeGuard returned nil")
	}
	return g
}

func mustObserve(t *testing.T, g *impl.StsScopeGuard, host string, maxAge int64, includeSubDomains, preload bool, tick int64) impl.Generation {
	t.Helper()
	gen, err := g.Observe(host, maxAge, includeSubDomains, preload, tick)
	if err != nil {
		t.Fatalf("Observe(%q, %d, %v, %v, %d) failed: %v", host, maxAge, includeSubDomains, preload, tick, err)
	}
	return gen
}

func TestObserveReplacesPolicyAndBumpsGeneration(t *testing.T) {
	g := newGuard(t, 8)
	first := mustObserve(t, g, "a.example.com", 300, false, false, 10)
	if first != impl.Generation(1) {
		t.Fatalf("first generation = %d, want 1", first)
	}
	second := mustObserve(t, g, "a.example.com", 600, false, true, 20)
	if second <= first {
		t.Fatalf("second generation = %d, want a value greater than %d", second, first)
	}

	policy, err := g.Resolve("a.example.com", 25)
	if err != nil {
		t.Fatalf("Resolve after replacement failed: %v", err)
	}
	if policy.MaxAge != 600 || !policy.Preload || policy.IncludeSubDomains {
		t.Fatalf("resolved policy = %+v, want the replacement entry with max age 600 and preload", policy)
	}
	if policy.Generation != int64(second) {
		t.Fatalf("resolved generation = %d, want %d", policy.Generation, second)
	}
	if policy.Host != "a.example.com" || policy.Origin != "a.example.com" {
		t.Fatalf("resolved host/origin = %q/%q, want a.example.com/a.example.com", policy.Host, policy.Origin)
	}
	if stats := g.Stats(); stats.Hosts != 1 || stats.Covered != 0 {
		t.Fatalf("Stats after replacement = %+v, want one host without subdomain coverage", stats)
	}
}

func TestHostValidationRejectsMalformedNames(t *testing.T) {
	g := newGuard(t, 4)
	bad := []string{
		"",
		"HTTPS://a.example.com",
		"a.example.com:443",
		"a.example.com/path",
		"A.example.com",
		"a..example.com",
		".a.example.com",
		"a.example.com.",
	}
	for _, host := range bad {
		if _, err := g.Observe(host, 60, false, false, 1); !errors.Is(err, impl.ErrHostInvalid) {
			t.Fatalf("Observe(%q) error = %v, want ErrHostInvalid", host, err)
		}
		if _, err := g.Check(host, "http", 1); !errors.Is(err, impl.ErrHostInvalid) {
			t.Fatalf("Check(%q) error = %v, want ErrHostInvalid", host, err)
		}
		if err := g.Clear(host, 1); !errors.Is(err, impl.ErrHostInvalid) {
			t.Fatalf("Clear(%q) error = %v, want ErrHostInvalid", host, err)
		}
	}
	if stats := g.Stats(); stats.Hosts != 0 {
		t.Fatalf("Stats after rejected hosts = %+v, want no host entries", stats)
	}
}

func TestObserveRejectsBadLifetimeAndHeaderCombos(t *testing.T) {
	g := newGuard(t, 4)
	if _, err := g.Observe("a.example.com", -1, false, false, 10); !errors.Is(err, impl.ErrMaxAgeInvalid) {
		t.Fatalf("Observe with a negative max age error = %v, want ErrMaxAgeInvalid", err)
	}
	if _, err := g.Observe("a.example.com", 0, true, false, 10); !errors.Is(err, impl.ErrHeaderInvalid) {
		t.Fatalf("Observe with a zero max age and subdomain coverage error = %v, want ErrHeaderInvalid", err)
	}
	if _, err := g.Observe("a.example.com", 60, true, true, 10); !errors.Is(err, impl.ErrHeaderInvalid) {
		t.Fatalf("Observe with preload and subdomain coverage error = %v, want ErrHeaderInvalid", err)
	}
	if stats := g.Stats(); stats.Hosts != 0 {
		t.Fatalf("Stats after rejected observations = %+v, want no host entries", stats)
	}
}

func TestResolveReturnsExactPolicy(t *testing.T) {
	g := newGuard(t, 4)
	gen := mustObserve(t, g, "www.example.com", 120, true, false, 50)

	policy, err := g.Resolve("www.example.com", 60)
	if err != nil {
		t.Fatalf("Resolve(www.example.com) failed: %v", err)
	}
	if policy.Host != "www.example.com" || policy.Origin != "www.example.com" {
		t.Fatalf("resolved host/origin = %q/%q, want the queried host for an exact entry", policy.Host, policy.Origin)
	}
	if policy.MaxAge != 120 || !policy.IncludeSubDomains || policy.Preload {
		t.Fatalf("resolved policy = %+v, want max age 120 with subdomain coverage and no preload", policy)
	}
	if policy.Generation != int64(gen) {
		t.Fatalf("resolved generation = %d, want %d", policy.Generation, gen)
	}
}

func TestResolveUnknownHostReturnsNotFound(t *testing.T) {
	g := newGuard(t, 4)
	policy, err := g.Resolve("missing.example.com", 1)
	if !errors.Is(err, impl.ErrPolicyNotFound) {
		t.Fatalf("Resolve of an unknown host error = %v, want ErrPolicyNotFound", err)
	}
	if policy != (impl.Policy{}) {
		t.Fatalf("Resolve of an unknown host policy = %+v, want the zero policy", policy)
	}

	mustObserve(t, g, "other.example.com", 60, false, false, 1)
	if _, err := g.Resolve("missing.example.com", 2); !errors.Is(err, impl.ErrPolicyNotFound) {
		t.Fatalf("Resolve of an unrelated host error = %v, want ErrPolicyNotFound", err)
	}
}

func TestParentCoverageAppliesToUnconfiguredChild(t *testing.T) {
	g := newGuard(t, 4)
	gen := mustObserve(t, g, "example.com", 600, true, false, 0)

	verdict, err := g.Check("api.example.com", "http", 10)
	if err != nil {
		t.Fatalf("Check of a plaintext child request failed: %v", err)
	}
	if !verdict.Upgrade {
		t.Fatal("Check of a plaintext child request did not require encryption")
	}
	if verdict.Policy.Host != "api.example.com" || verdict.Policy.Origin != "example.com" {
		t.Fatalf("verdict host/origin = %q/%q, want api.example.com covered by example.com", verdict.Policy.Host, verdict.Policy.Origin)
	}
	if verdict.Policy.MaxAge != 600 || !verdict.Policy.IncludeSubDomains {
		t.Fatalf("verdict policy = %+v, want the parent entry with max age 600", verdict.Policy)
	}
	if verdict.Policy.Generation != int64(gen) {
		t.Fatalf("verdict generation = %d, want %d", verdict.Policy.Generation, gen)
	}

	secure, err := g.Check("api.example.com", "https", 10)
	if err != nil {
		t.Fatalf("Check of an encrypted child request failed: %v", err)
	}
	if secure.Upgrade {
		t.Fatal("Check of an encrypted child request required an upgrade")
	}
	if secure.Policy != verdict.Policy {
		t.Fatalf("encrypted verdict policy = %+v, want the same policy %+v", secure.Policy, verdict.Policy)
	}

	inScope, err := g.InScope("api.example.com", 10)
	if err != nil {
		t.Fatalf("InScope of a covered child failed: %v", err)
	}
	if !inScope {
		t.Fatal("InScope reports a covered child as out of scope")
	}
}

func TestExactHostPolicyOverridesParent(t *testing.T) {
	g := newGuard(t, 4)
	mustObserve(t, g, "example.com", 600, true, false, 0)
	gen := mustObserve(t, g, "api.example.com", 30, false, false, 5)

	verdict, err := g.Check("api.example.com", "http", 10)
	if err != nil {
		t.Fatalf("Check(api.example.com) failed: %v", err)
	}
	if !verdict.Upgrade {
		t.Fatal("Check of a plaintext request on an exact entry did not require encryption")
	}
	if verdict.Policy.MaxAge != 30 || verdict.Policy.Origin != "api.example.com" || verdict.Policy.Generation != int64(gen) {
		t.Fatalf("verdict policy = %+v, want the exact api.example.com entry with max age 30", verdict.Policy)
	}
	if verdict.Policy.IncludeSubDomains {
		t.Fatal("verdict policy claims subdomain coverage that the exact entry does not carry")
	}

	policy, err := g.Resolve("api.example.com", 10)
	if err != nil {
		t.Fatalf("Resolve(api.example.com) failed: %v", err)
	}
	if policy.MaxAge != 30 || policy.IncludeSubDomains || policy.Origin != "api.example.com" {
		t.Fatalf("resolved policy = %+v, want the exact api.example.com entry", policy)
	}
}

func TestVerdictCarriesOriginAndPreloadMark(t *testing.T) {
	g := newGuard(t, 8)
	exactGen := mustObserve(t, g, "secure.example.com", 60, false, true, 0)

	exact, err := g.Check("secure.example.com", "http", 5)
	if err != nil {
		t.Fatalf("Check(secure.example.com) failed: %v", err)
	}
	if !exact.Upgrade {
		t.Fatal("Check of a plaintext exact request did not require encryption")
	}
	if !exact.Policy.Preload || exact.Policy.Origin != "secure.example.com" || exact.Policy.Generation != int64(exactGen) {
		t.Fatalf("exact verdict policy = %+v, want the preload marked secure.example.com entry", exact.Policy)
	}

	parentGen := mustObserve(t, g, "example.org", 500, true, false, 0)
	inherited, err := g.Check("api.example.org", "http", 5)
	if err != nil {
		t.Fatalf("Check(api.example.org) failed: %v", err)
	}
	if !inherited.Upgrade {
		t.Fatal("Check of a plaintext inherited request did not require encryption")
	}
	if inherited.Policy.Preload || inherited.Policy.Origin != "example.org" || inherited.Policy.Host != "api.example.org" {
		t.Fatalf("inherited verdict policy = %+v, want api.example.org covered by example.org without preload", inherited.Policy)
	}
	if inherited.Policy.Generation != int64(parentGen) {
		t.Fatalf("inherited verdict generation = %d, want %d", inherited.Policy.Generation, parentGen)
	}
}

func TestCheckWithoutPolicyAllowsAndReportsOutOfScope(t *testing.T) {
	g := newGuard(t, 4)
	verdict, err := g.Check("nowhere.example.com", "http", 1)
	if err != nil {
		t.Fatalf("Check without a policy error = %v, want nil", err)
	}
	if verdict.Upgrade {
		t.Fatal("Check without a policy required an upgrade")
	}
	if verdict.Policy != (impl.Policy{}) {
		t.Fatalf("verdict policy without a stored policy = %+v, want the zero policy", verdict.Policy)
	}

	inScope, err := g.InScope("nowhere.example.com", 1)
	if err != nil {
		t.Fatalf("InScope without a policy error = %v, want nil", err)
	}
	if inScope {
		t.Fatal("InScope reports a host without policies as in scope")
	}

	if _, err := g.Resolve("nowhere.example.com", 1); !errors.Is(err, impl.ErrPolicyNotFound) {
		t.Fatalf("Resolve without a policy error = %v, want ErrPolicyNotFound", err)
	}
}

func TestClearDropsExactPolicyAndKeepsGenerationMonotonic(t *testing.T) {
	g := newGuard(t, 4)
	first := mustObserve(t, g, "solo.example.com", 300, false, false, 10)

	if err := g.Clear("solo.example.com", 20); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	if _, err := g.Resolve("solo.example.com", 20); !errors.Is(err, impl.ErrPolicyNotFound) {
		t.Fatalf("Resolve after Clear error = %v, want ErrPolicyNotFound", err)
	}
	verdict, err := g.Check("solo.example.com", "http", 20)
	if err != nil {
		t.Fatalf("Check after Clear error = %v, want nil", err)
	}
	if verdict.Upgrade {
		t.Fatal("Check after Clear required an upgrade")
	}
	if err := g.Clear("solo.example.com", 21); !errors.Is(err, impl.ErrPolicyNotFound) {
		t.Fatalf("second Clear error = %v, want ErrPolicyNotFound", err)
	}

	second := mustObserve(t, g, "solo.example.com", 300, false, false, 30)
	if second <= first {
		t.Fatalf("generation after Clear and re-observe = %d, want a value greater than %d", second, first)
	}
	policy, err := g.Resolve("solo.example.com", 35)
	if err != nil {
		t.Fatalf("Resolve after re-observe failed: %v", err)
	}
	if policy.Generation != int64(second) {
		t.Fatalf("re-observed generation = %d, want %d", policy.Generation, second)
	}
}

func TestSweepExpiresPolicyAndFreesHostSlot(t *testing.T) {
	g := newGuard(t, 1)
	mustObserve(t, g, "one.example.com", 5, false, false, 100)

	if _, err := g.Observe("two.example.com", 30, false, false, 100); !errors.Is(err, impl.ErrHostLimit) {
		t.Fatalf("Observe at the host limit error = %v, want ErrHostLimit", err)
	}
	if _, err := g.Resolve("one.example.com", 104); err != nil {
		t.Fatalf("Resolve inside the lifetime failed: %v", err)
	}
	if _, err := g.Resolve("one.example.com", 105); !errors.Is(err, impl.ErrPolicyNotFound) {
		t.Fatalf("Resolve at the end of the lifetime error = %v, want ErrPolicyNotFound", err)
	}

	if removed := g.Sweep(105); removed != 1 {
		t.Fatalf("Sweep removed %d entries, want 1", removed)
	}
	stats := g.Stats()
	if stats.Hosts != 0 || stats.Expired != 1 {
		t.Fatalf("Stats after Sweep = %+v, want no hosts and one expired entry", stats)
	}

	gen := mustObserve(t, g, "two.example.com", 30, false, false, 106)
	policy, err := g.Resolve("two.example.com", 110)
	if err != nil {
		t.Fatalf("Resolve after Sweep failed: %v", err)
	}
	if policy.Generation != int64(gen) || policy.MaxAge != 30 {
		t.Fatalf("policy after Sweep = %+v, want generation %d with max age 30", policy, gen)
	}
	if stats := g.Stats(); stats.Hosts != 1 || stats.Expired != 1 {
		t.Fatalf("Stats after reuse = %+v, want one host and one expired entry", stats)
	}
}

func TestSnapshotRestoreKeepsCoverageRelations(t *testing.T) {
	g := newGuard(t, 4)
	parentGen := mustObserve(t, g, "example.com", 600, true, false, 0)
	childGen := mustObserve(t, g, "api.example.com", 120, true, false, 5)
	mustObserve(t, g, "static.example.com", 60, false, false, 5)

	data, err := g.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}

	restored := newGuard(t, 1)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}

	policy, err := restored.Resolve("api.example.com", 10)
	if err != nil {
		t.Fatalf("Resolve on the restored guard failed: %v", err)
	}
	if policy.MaxAge != 120 || policy.Generation != int64(childGen) || policy.Origin != "api.example.com" {
		t.Fatalf("restored exact policy = %+v, want the api.example.com entry at generation %d", policy, childGen)
	}

	inherited, err := restored.Check("x.api.example.com", "http", 10)
	if err != nil {
		t.Fatalf("Check on a restored inheritance path failed: %v", err)
	}
	if !inherited.Upgrade || inherited.Policy.Origin != "api.example.com" || inherited.Policy.Generation != int64(childGen) {
		t.Fatalf("restored inherited policy = %+v, want coverage from api.example.com at generation %d", inherited.Policy, childGen)
	}

	sibling, err := restored.Check("other.example.com", "http", 10)
	if err != nil {
		t.Fatalf("Check on a restored sibling failed: %v", err)
	}
	if !sibling.Upgrade || sibling.Policy.Origin != "example.com" || sibling.Policy.Generation != int64(parentGen) {
		t.Fatalf("restored sibling policy = %+v, want coverage from example.com at generation %d", sibling.Policy, parentGen)
	}

	stats := restored.Stats()
	if stats.Hosts != 3 || stats.Covered != 2 || stats.Inherited != 2 {
		t.Fatalf("Stats of the restored guard = %+v, want three hosts, two covering entries and two inherited hosts", stats)
	}

	if err := restored.Clear("api.example.com", 20); err != nil {
		t.Fatalf("Clear on the restored guard failed: %v", err)
	}
	if _, err := g.Resolve("api.example.com", 20); err != nil {
		t.Fatalf("the source guard changed after the restored guard was modified: %v", err)
	}
}

func TestRestoreRejectsInvalidAndStaleSnapshots(t *testing.T) {
	g := newGuard(t, 4)
	mustObserve(t, g, "example.com", 600, true, false, 0)
	mustObserve(t, g, "a.example.com", 60, false, false, 0)

	if err := g.Restore([]byte("{not-json")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	if err := g.Restore([]byte("{}")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an empty object error = %v, want ErrInvalidSnapshot", err)
	}
	policy, err := g.Resolve("a.example.com", 5)
	if err != nil {
		t.Fatalf("Resolve after rejected restores failed: %v", err)
	}
	if policy.Generation != 2 {
		t.Fatalf("generation after rejected restores = %d, want 2", policy.Generation)
	}
	if stats := g.Stats(); stats.Hosts != 2 {
		t.Fatalf("Stats after rejected restores = %+v, want two hosts", stats)
	}

	data, err := g.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	mustObserve(t, g, "b.example.com", 60, false, false, 5)
	if err := g.Restore(data); !errors.Is(err, impl.ErrStaleGeneration) {
		t.Fatalf("Restore of a stale snapshot error = %v, want ErrStaleGeneration", err)
	}
	if _, err := g.Resolve("b.example.com", 6); err != nil {
		t.Fatalf("the guard was changed by a rejected stale restore: %v", err)
	}
	if stats := g.Stats(); stats.Hosts != 3 {
		t.Fatalf("Stats after a rejected stale restore = %+v, want three hosts", stats)
	}

	fresh := newGuard(t, 4)
	if err := fresh.Restore(data); err != nil {
		t.Fatalf("Restore into a fresh guard failed: %v", err)
	}
	if stats := fresh.Stats(); stats.Hosts != 2 {
		t.Fatalf("Stats of the restored snapshot = %+v, want two hosts", stats)
	}
	gen := mustObserve(t, fresh, "c.example.com", 60, false, false, 10)
	if int64(gen) != 3 {
		t.Fatalf("generation after restoring the snapshot = %d, want 3", gen)
	}
}

func TestCheckAndResolveArePureReads(t *testing.T) {
	g := newGuard(t, 4)
	mustObserve(t, g, "example.com", 600, true, false, 0)
	before := g.Stats()

	first, err := g.Check("api.example.com", "http", 10)
	if err != nil {
		t.Fatalf("first Check failed: %v", err)
	}
	second, err := g.Check("api.example.com", "http", 10)
	if err != nil {
		t.Fatalf("second Check failed: %v", err)
	}
	if first != second {
		t.Fatalf("repeated Check verdicts differ: %+v and %+v", first, second)
	}

	one, err := g.Resolve("api.example.com", 10)
	if err != nil {
		t.Fatalf("first Resolve failed: %v", err)
	}
	two, err := g.Resolve("api.example.com", 10)
	if err != nil {
		t.Fatalf("second Resolve failed: %v", err)
	}
	if one != two {
		t.Fatalf("repeated Resolve policies differ: %+v and %+v", one, two)
	}

	inOne, err := g.InScope("api.example.com", 10)
	if err != nil {
		t.Fatalf("first InScope failed: %v", err)
	}
	inTwo, err := g.InScope("api.example.com", 10)
	if err != nil {
		t.Fatalf("second InScope failed: %v", err)
	}
	if inOne != inTwo || !inOne {
		t.Fatalf("repeated InScope results = %v and %v, want both true", inOne, inTwo)
	}

	after := g.Stats()
	if after != before {
		t.Fatalf("Stats changed after reads: before %+v, after %+v", before, after)
	}
	if after.Hosts != 1 || after.Covered != 1 {
		t.Fatalf("Stats after reads = %+v, want one covering host", after)
	}

	gen := mustObserve(t, g, "other.example.com", 60, false, false, 10)
	if int64(gen) != 2 {
		t.Fatalf("generation after reads = %d, want 2", gen)
	}
}

func TestConcurrentReadersNeverSeeTornPolicy(t *testing.T) {
	g := newGuard(t, 4)
	mustObserve(t, g, "a.example.com", 100, false, false, 0)

	type observation struct {
		found   bool
		upgrade bool
		maxAge  int64
		gen     int64
		origin  string
	}
	const readers = 8
	const loops = 200
	start := make(chan struct{})
	out := make(chan observation, readers*loops)
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				verdict, err := g.Check("a.example.com", "http", 10)
				if err != nil {
					out <- observation{}
					continue
				}
				out <- observation{
					found:   true,
					upgrade: verdict.Upgrade,
					maxAge:  verdict.Policy.MaxAge,
					gen:     verdict.Policy.Generation,
					origin:  verdict.Policy.Origin,
				}
				runtime.Gosched()
			}
		}()
	}
	close(start)
	second := mustObserve(t, g, "a.example.com", 200, false, false, 5)
	wg.Wait()
	close(out)

	seen := 0
	torn := 0
	for obs := range out {
		seen++
		if !obs.found || !obs.upgrade || obs.origin != "a.example.com" {
			torn++
			continue
		}
		switch {
		case obs.maxAge == 100 && obs.gen == 1:
		case obs.maxAge == 200 && obs.gen == int64(second):
		default:
			torn++
		}
	}
	if seen != readers*loops {
		t.Fatalf("collected %d observations, want %d", seen, readers*loops)
	}
	if torn != 0 {
		t.Fatalf("%d readers saw an incomplete policy", torn)
	}
}
