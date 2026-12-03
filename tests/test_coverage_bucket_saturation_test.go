package task

import (
	"errors"
	"sort"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-vuln-19"
)

func newTable(t *testing.T, bucketCount, maxCount int) *impl.CoverageBucketSaturation {
	t.Helper()
	c, err := impl.NewCoverageBucketSaturation(bucketCount, maxCount)
	if err != nil {
		t.Fatalf("NewCoverageBucketSaturation(%d, %d) failed: %v", bucketCount, maxCount, err)
	}
	if c == nil {
		t.Fatalf("NewCoverageBucketSaturation(%d, %d) returned nil", bucketCount, maxCount)
	}
	return c
}

func mustHit(t *testing.T, c *impl.CoverageBucketSaturation, edge string) int {
	t.Helper()
	count, err := c.Hit(edge)
	if err != nil {
		t.Fatalf("Hit(%q) failed: %v", edge, err)
	}
	return count
}

func sameInts(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func sameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func TestNewRejectsBucketCountOutOfRange(t *testing.T) {
	for _, buckets := range []int{0, -1, -64, impl.MaxBucketCount + 1} {
		c, err := impl.NewCoverageBucketSaturation(buckets, 5)
		if !errors.Is(err, impl.ErrBucketRange) {
			t.Fatalf("NewCoverageBucketSaturation(%d, 5) error = %v, want ErrBucketRange", buckets, err)
		}
		if c != nil {
			t.Fatalf("NewCoverageBucketSaturation(%d, 5) returned a usable table", buckets)
		}
	}
	smallest := newTable(t, impl.MinBucketCount, 5)
	if err := smallest.Validate(); err != nil {
		t.Fatalf("Validate on the smallest allowed table failed: %v", err)
	}
}

func TestNewRejectsNonPositiveMaxCount(t *testing.T) {
	for _, maxCount := range []int{0, -1, -100} {
		c, err := impl.NewCoverageBucketSaturation(4, maxCount)
		if !errors.Is(err, impl.ErrMaxCountRange) {
			t.Fatalf("NewCoverageBucketSaturation(4, %d) error = %v, want ErrMaxCountRange", maxCount, err)
		}
		if c != nil {
			t.Fatalf("NewCoverageBucketSaturation(4, %d) returned a usable table", maxCount)
		}
	}
	oneHit := newTable(t, 4, 1)
	if err := oneHit.Validate(); err != nil {
		t.Fatalf("Validate on a table with a one-hit ceiling failed: %v", err)
	}
}

func TestHitRejectsEmptyEdgeWithoutMutation(t *testing.T) {
	c := newTable(t, 4, 10)
	if _, err := c.Hit(""); !errors.Is(err, impl.ErrEmptyEdge) {
		t.Fatalf("Hit with an empty edge error = %v, want ErrEmptyEdge", err)
	}
	buckets := c.Buckets()
	if len(buckets) != 4 {
		t.Fatalf("Buckets() has %d entries, want 4", len(buckets))
	}
	for i, count := range buckets {
		if count != 0 {
			t.Fatalf("bucket %d count after the rejected hit = %d, want 0", i, count)
		}
	}
	if seeds := c.Seeds(); len(seeds) != 0 {
		t.Fatalf("Seeds() after the rejected hit = %v, want no seed", seeds)
	}
	if stats := c.Stats(); stats.Hits != 0 {
		t.Fatalf("Stats().Hits after the rejected hit = %d, want 0", stats.Hits)
	}
}

func TestHitReturnsBucketCountAfterIncrement(t *testing.T) {
	c := newTable(t, 8, 10)
	first := mustHit(t, c, "edge-a")
	if first != 1 {
		t.Fatalf("first Hit(edge-a) = %d, want 1", first)
	}
	second := mustHit(t, c, "edge-a")
	if second != first+1 {
		t.Fatalf("second Hit(edge-a) = %d, want %d", second, first+1)
	}
	third := mustHit(t, c, "edge-a")
	if third != second+1 {
		t.Fatalf("third Hit(edge-a) = %d, want %d", third, second+1)
	}
	count, ok := c.Count("edge-a")
	if !ok {
		t.Fatal("Count(edge-a) reports the edge as absent after three hits")
	}
	if count != third {
		t.Fatalf("Count(edge-a) = %d, want the last Hit value %d", count, third)
	}
	stats := c.Stats()
	if stats.Hits != 3 {
		t.Fatalf("Stats().Hits = %d, want 3", stats.Hits)
	}
	if stats.Generation != 1 {
		t.Fatalf("Stats().Generation = %d, want 1", stats.Generation)
	}
}

func TestHitOrderIsDeterministicAcrossInstances(t *testing.T) {
	edges := []string{"edge-c", "edge-a", "edge-b", "edge-a", "edge-d"}
	left := newTable(t, 4, 10)
	right := newTable(t, 4, 10)
	for _, edge := range edges {
		mustHit(t, left, edge)
		mustHit(t, right, edge)
	}
	leftBuckets, rightBuckets := left.Buckets(), right.Buckets()
	if len(leftBuckets) != 4 || len(rightBuckets) != 4 {
		t.Fatalf("Buckets() lengths = %d/%d, want 4/4", len(leftBuckets), len(rightBuckets))
	}
	if !sameInts(leftBuckets, rightBuckets) {
		t.Fatalf("bucket order for the same hit sequence differs: %v vs %v", leftBuckets, rightBuckets)
	}
	leftSeeds, rightSeeds := left.Seeds(), right.Seeds()
	if len(leftSeeds) != 4 || len(rightSeeds) != 4 {
		t.Fatalf("Seeds() lengths = %d/%d, want 4/4", len(leftSeeds), len(rightSeeds))
	}
	if !sameStrings(leftSeeds, rightSeeds) {
		t.Fatalf("seed order for the same hit sequence differs: %v vs %v", leftSeeds, rightSeeds)
	}
}

func TestCountReportsUnknownEdgeAsAbsent(t *testing.T) {
	c := newTable(t, 4, 10)
	if count, ok := c.Count("edge-unknown"); ok || count != 0 {
		t.Fatalf("Count(edge-unknown) = %d/%v, want 0/false", count, ok)
	}
	mustHit(t, c, "edge-a")
	count, ok := c.Count("edge-a")
	if !ok {
		t.Fatal("Count(edge-a) reports the edge as absent after a hit")
	}
	if count != 1 {
		t.Fatalf("Count(edge-a) = %d, want 1", count)
	}
	if stats := c.Stats(); stats.Hits != 1 {
		t.Fatalf("Stats().Hits = %d, want 1", stats.Hits)
	}
}

func TestHotUsesInclusiveThreshold(t *testing.T) {
	c := newTable(t, 8, 10)
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-a")
	hot, err := c.Hot("edge-a", 3)
	if err != nil {
		t.Fatalf("Hot(edge-a, 3) failed: %v", err)
	}
	if !hot {
		t.Fatal("a bucket whose count equals the threshold must be hot")
	}
	hot, err = c.Hot("edge-a", 4)
	if err != nil {
		t.Fatalf("Hot(edge-a, 4) failed: %v", err)
	}
	if hot {
		t.Fatal("a bucket whose count is below the threshold must not be hot")
	}
	hot, err = c.Hot("edge-missing", 1)
	if err != nil {
		t.Fatalf("Hot(edge-missing, 1) failed: %v", err)
	}
	if hot {
		t.Fatal("an unknown edge must not be hot")
	}
	if stats := c.Stats(); stats.Hot != 1 {
		t.Fatalf("Stats().Hot = %d, want 1 distinct hot edge", stats.Hot)
	}
}

func TestHotRejectsNonPositiveThreshold(t *testing.T) {
	c := newTable(t, 4, 10)
	mustHit(t, c, "edge-a")
	for _, threshold := range []int{0, -1, -25} {
		hot, err := c.Hot("edge-a", threshold)
		if !errors.Is(err, impl.ErrBucketRange) {
			t.Fatalf("Hot(edge-a, %d) error = %v, want ErrBucketRange", threshold, err)
		}
		if hot {
			t.Fatalf("Hot(edge-a, %d) = true, want false together with the error", threshold)
		}
	}
	if _, err := c.Hot("", 2); !errors.Is(err, impl.ErrEmptyEdge) {
		t.Fatalf("Hot with an empty edge error = %v, want ErrEmptyEdge", err)
	}
	if stats := c.Stats(); stats.Hot != 0 {
		t.Fatalf("Stats().Hot after rejected calls = %d, want 0", stats.Hot)
	}
}

func TestBucketsReturnsIndependentCopy(t *testing.T) {
	c := newTable(t, 4, 10)
	mustHit(t, c, "edge-a")
	first := c.Buckets()
	if len(first) != 4 {
		t.Fatalf("Buckets() has %d entries, want 4", len(first))
	}
	baseline := append([]int(nil), first...)
	first[0] = 99
	second := c.Buckets()
	if !sameInts(second, baseline) {
		t.Fatalf("mutating the Buckets() result changed the table: %v, want %v", second, baseline)
	}
	second[1] = 42
	third := c.Buckets()
	if !sameInts(third, baseline) {
		t.Fatalf("mutating a second copy changed the table: %v, want %v", third, baseline)
	}
}

func TestSeedsAreSortedAndDeduplicated(t *testing.T) {
	c := newTable(t, 8, 10)
	for _, edge := range []string{"edge-c", "edge-a", "edge-c", "edge-b", "edge-a"} {
		mustHit(t, c, edge)
	}
	got := c.Seeds()
	want := []string{"edge-a", "edge-b", "edge-c"}
	if !sameStrings(got, want) {
		t.Fatalf("Seeds() = %v, want %v", got, want)
	}
}

func TestResetSwitchesGenerationAndClearsBuckets(t *testing.T) {
	c := newTable(t, 4, 10)
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-b")
	old := c.Generation()
	if old != 1 {
		t.Fatalf("initial Generation() = %d, want 1", old)
	}
	next, err := c.Reset()
	if err != nil {
		t.Fatalf("Reset failed: %v", err)
	}
	if next != old+1 {
		t.Fatalf("Reset returned %d, want the next generation %d", next, old+1)
	}
	if got := c.Generation(); got != next {
		t.Fatalf("Generation() after Reset = %d, want %d", got, next)
	}
	buckets := c.Buckets()
	if len(buckets) != 4 {
		t.Fatalf("Buckets() after Reset has %d entries, want 4", len(buckets))
	}
	for i, count := range buckets {
		if count != 0 {
			t.Fatalf("bucket %d after Reset = %d, want 0", i, count)
		}
	}
	if seeds := c.Seeds(); len(seeds) != 0 {
		t.Fatalf("Seeds() after Reset = %v, want no seed", seeds)
	}
	if count, ok := c.Count("edge-a"); ok || count != 0 {
		t.Fatalf("Count(edge-a) after Reset = %d/%v, want 0/false", count, ok)
	}
	stats := c.Stats()
	if stats.Hits != 0 || stats.Hot != 0 || stats.Saturated != 0 || stats.Generation != next {
		t.Fatalf("Stats() after Reset = %+v, want a fresh generation %d", stats, next)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate after Reset failed: %v", err)
	}
	second, err := c.Reset()
	if err != nil {
		t.Fatalf("second Reset failed: %v", err)
	}
	if second != next+1 || c.Generation() != second {
		t.Fatalf("second Reset returned %d with Generation() %d, want %d", second, c.Generation(), next+1)
	}
	if got := mustHit(t, c, "edge-a"); got != 1 {
		t.Fatalf("first Hit of the new generation = %d, want 1", got)
	}
}

func TestSnapshotRestoreKeepsCountsAndSeeds(t *testing.T) {
	c := newTable(t, 4, 10)
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-b")
	snap, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if snap.BucketCount != 4 || snap.MaxCount != 10 || snap.Generation != 1 {
		t.Fatalf("snapshot header = %+v, want 4 buckets, ceiling 10, generation 1", snap)
	}
	if len(snap.Counts) != 4 || len(snap.Saturated) != 4 {
		t.Fatalf("snapshot slices = %d counts and %d marks, want 4 and 4", len(snap.Counts), len(snap.Saturated))
	}
	if !sameStrings(snap.Seeds, []string{"edge-a", "edge-b"}) {
		t.Fatalf("snapshot seeds = %v, want [edge-a edge-b]", snap.Seeds)
	}
	restored := newTable(t, 4, 10)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if !sameInts(restored.Buckets(), c.Buckets()) {
		t.Fatalf("restored buckets = %v, want %v", restored.Buckets(), c.Buckets())
	}
	if !sameStrings(restored.Seeds(), c.Seeds()) {
		t.Fatalf("restored seeds = %v, want %v", restored.Seeds(), c.Seeds())
	}
	if restored.Generation() != c.Generation() {
		t.Fatalf("restored generation = %d, want %d", restored.Generation(), c.Generation())
	}
	wantCount, wantOK := c.Count("edge-a")
	gotCount, gotOK := restored.Count("edge-a")
	if gotCount != wantCount || gotOK != wantOK {
		t.Fatalf("restored Count(edge-a) = %d/%v, want %d/%v", gotCount, gotOK, wantCount, wantOK)
	}
}

func TestRestoreRejectsInvalidSnapshotWithoutMutation(t *testing.T) {
	c := newTable(t, 4, 10)
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-a")
	snap, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	beforeBuckets := c.Buckets()
	beforeSeeds := c.Seeds()
	beforeGeneration := c.Generation()

	clone := func() impl.Snapshot {
		cp := snap
		cp.Counts = append([]int(nil), snap.Counts...)
		cp.Saturated = append([]bool(nil), snap.Saturated...)
		cp.Seeds = append([]string(nil), snap.Seeds...)
		return cp
	}
	truncated := clone()
	truncated.Counts = truncated.Counts[:len(truncated.Counts)-1]
	markMismatch := clone()
	markMismatch.Saturated[0] = !markMismatch.Saturated[0]
	negativeCount := clone()
	negativeCount.Counts[0] = -1
	overCeiling := clone()
	overCeiling.Counts[0] = overCeiling.MaxCount + 1
	zeroBuckets := clone()
	zeroBuckets.BucketCount = 0
	tooManyBuckets := clone()
	tooManyBuckets.BucketCount = impl.MaxBucketCount + 1
	zeroCeiling := clone()
	zeroCeiling.MaxCount = 0
	zeroGeneration := clone()
	zeroGeneration.Generation = 0
	emptySeed := clone()
	emptySeed.Seeds = append(emptySeed.Seeds, "")

	cases := []struct {
		name string
		snap impl.Snapshot
	}{
		{"truncated counts", truncated},
		{"saturation mark mismatch", markMismatch},
		{"negative count", negativeCount},
		{"count above the ceiling", overCeiling},
		{"zero bucket count", zeroBuckets},
		{"bucket count above the allowed range", tooManyBuckets},
		{"zero ceiling", zeroCeiling},
		{"zero generation", zeroGeneration},
		{"empty seed", emptySeed},
	}
	for _, tc := range cases {
		if err := c.Restore(tc.snap); !errors.Is(err, impl.ErrInvalidSnapshot) {
			t.Fatalf("Restore(%s) error = %v, want ErrInvalidSnapshot", tc.name, err)
		}
		if !sameInts(c.Buckets(), beforeBuckets) {
			t.Fatalf("Restore(%s) changed the buckets: %v, want %v", tc.name, c.Buckets(), beforeBuckets)
		}
		if !sameStrings(c.Seeds(), beforeSeeds) {
			t.Fatalf("Restore(%s) changed the seeds: %v, want %v", tc.name, c.Seeds(), beforeSeeds)
		}
		if c.Generation() != beforeGeneration {
			t.Fatalf("Restore(%s) changed the generation to %d, want %d", tc.name, c.Generation(), beforeGeneration)
		}
	}
}

func TestRestoreIsIdempotentAndRejectsOlderGeneration(t *testing.T) {
	c := newTable(t, 4, 10)
	mustHit(t, c, "edge-a")
	mustHit(t, c, "edge-a")
	snap, err := c.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if err := c.Restore(snap); err != nil {
		t.Fatalf("first Restore failed: %v", err)
	}
	firstBuckets := c.Buckets()
	firstSeeds := c.Seeds()
	if err := c.Restore(snap); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	if !sameInts(c.Buckets(), firstBuckets) {
		t.Fatalf("repeated Restore changed the buckets: %v, want %v", c.Buckets(), firstBuckets)
	}
	if !sameStrings(c.Seeds(), firstSeeds) {
		t.Fatalf("repeated Restore changed the seeds: %v, want %v", c.Seeds(), firstSeeds)
	}
	if c.Generation() != snap.Generation {
		t.Fatalf("Generation() after Restore = %d, want %d", c.Generation(), snap.Generation)
	}
	if _, err := c.Reset(); err != nil {
		t.Fatalf("Reset failed: %v", err)
	}
	advanced := c.Generation()
	if err := c.Restore(snap); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an older generation error = %v, want ErrInvalidSnapshot", err)
	}
	if c.Generation() != advanced {
		t.Fatalf("generation went back to %d after a rejected Restore, want %d", c.Generation(), advanced)
	}
	for i, count := range c.Buckets() {
		if count != 0 {
			t.Fatalf("bucket %d after the rejected Restore = %d, want the reset value 0", i, count)
		}
	}
}

func TestConcurrentHitsProduceUniqueMonotonicCounts(t *testing.T) {
	c := newTable(t, 4, 1000)
	const workers = 8
	const perWorker = 50
	start := make(chan struct{})
	results := make(chan int, workers*perWorker)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < perWorker; j++ {
				count, err := c.Hit("edge-hot")
				if err != nil {
					results <- -1
					return
				}
				results <- count
			}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	values := make([]int, 0, workers*perWorker)
	for value := range results {
		if value < 0 {
			t.Fatal("a concurrent Hit failed")
		}
		values = append(values, value)
	}
	if len(values) != workers*perWorker {
		t.Fatalf("observed %d hit results, want %d", len(values), workers*perWorker)
	}
	sort.Ints(values)
	for i, value := range values {
		if value != i+1 {
			t.Fatalf("hit results[%d] = %d, want %d", i, value, i+1)
		}
	}
	count, ok := c.Count("edge-hot")
	if !ok || count != workers*perWorker {
		t.Fatalf("Count(edge-hot) = %d/%v, want %d/true", count, ok, workers*perWorker)
	}
	if stats := c.Stats(); stats.Hits != workers*perWorker {
		t.Fatalf("Stats().Hits = %d, want %d", stats.Hits, workers*perWorker)
	}
}
