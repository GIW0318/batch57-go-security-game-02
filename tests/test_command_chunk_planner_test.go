package task

import (
	"errors"
	"reflect"
	"sync"
	"testing"

	impl "gsb/batch57-go-game-render-21"
)

func newPlanner(t *testing.T, maxBytes, maxCommands int) *impl.CommandChunkPlanner {
	t.Helper()
	p := impl.NewCommandChunkPlanner(maxBytes, maxCommands)
	if p == nil {
		t.Fatal("NewCommandChunkPlanner returned nil")
	}
	return p
}

func mustAppend(t *testing.T, p *impl.CommandChunkPlanner, kind string, bytes int, flags uint32) {
	t.Helper()
	if err := p.Append(kind, bytes, flags); err != nil {
		t.Fatalf("Append(%q, %d, %d) failed: %v", kind, bytes, flags, err)
	}
}

func mustPlan(t *testing.T, p *impl.CommandChunkPlanner) []impl.Chunk {
	t.Helper()
	chunks, err := p.Plan()
	if err != nil {
		t.Fatalf("Plan failed: %v", err)
	}
	return chunks
}

func TestRejectsNonPositiveLimits(t *testing.T) {
	cases := [][2]int{{0, 4}, {-1, 4}, {8, 0}, {8, -2}}
	for _, limits := range cases {
		p := impl.NewCommandChunkPlanner(limits[0], limits[1])
		if err := p.Append("draw", 4, 0); !errors.Is(err, impl.ErrInvalidLimit) {
			t.Fatalf("limits %v: Append error = %v, want ErrInvalidLimit", limits, err)
		}
		if err := p.BeginPass("shadow"); !errors.Is(err, impl.ErrInvalidLimit) {
			t.Fatalf("limits %v: BeginPass error = %v, want ErrInvalidLimit", limits, err)
		}
		if err := p.Barrier(); !errors.Is(err, impl.ErrInvalidLimit) {
			t.Fatalf("limits %v: Barrier error = %v, want ErrInvalidLimit", limits, err)
		}
		if err := p.BeginQuery("q"); !errors.Is(err, impl.ErrInvalidLimit) {
			t.Fatalf("limits %v: BeginQuery error = %v, want ErrInvalidLimit", limits, err)
		}
		if _, err := p.Plan(); !errors.Is(err, impl.ErrInvalidLimit) {
			t.Fatalf("limits %v: Plan error = %v, want ErrInvalidLimit", limits, err)
		}
	}
}

func TestAppendRejectsEmptyCommands(t *testing.T) {
	p := newPlanner(t, 100, 10)
	if err := p.Append("draw", 0, 0); !errors.Is(err, impl.ErrEmptyCommand) {
		t.Fatalf("Append with zero bytes error = %v, want ErrEmptyCommand", err)
	}
	if err := p.Append("draw", -3, 0); !errors.Is(err, impl.ErrEmptyCommand) {
		t.Fatalf("Append with negative bytes error = %v, want ErrEmptyCommand", err)
	}
	mustAppend(t, p, "draw", 5, 0)
	chunks := mustPlan(t, p)
	if len(chunks) != 1 || chunks[0].Bytes != 5 || chunks[0].Commands != 1 {
		t.Fatalf("chunks = %+v, want one chunk with 5 bytes and 1 command", chunks)
	}
	if got := p.Stats().Rejected; got != 2 {
		t.Fatalf("rejected appends = %d, want 2", got)
	}
}

func TestAppendRejectsOversizedCommand(t *testing.T) {
	p := newPlanner(t, 16, 4)
	if err := p.Append("draw", 17, 0); !errors.Is(err, impl.ErrCommandTooLarge) {
		t.Fatalf("Append with 17 bytes over a 16 byte limit error = %v, want ErrCommandTooLarge", err)
	}
	if err := p.Append("draw", 64, 0); !errors.Is(err, impl.ErrCommandTooLarge) {
		t.Fatalf("Append with 64 bytes over a 16 byte limit error = %v, want ErrCommandTooLarge", err)
	}
	mustAppend(t, p, "draw", 16, 0)
	chunks := mustPlan(t, p)
	if len(chunks) != 1 || chunks[0].Bytes != 16 || chunks[0].Commands != 1 {
		t.Fatalf("chunks = %+v, want one chunk with 16 bytes and 1 command", chunks)
	}
	if got := p.Stats().Rejected; got != 2 {
		t.Fatalf("rejected appends = %d, want 2", got)
	}
}

func TestPassCommandsShareOneChunk(t *testing.T) {
	p := newPlanner(t, 64, 8)
	if err := p.BeginPass("shadow"); err != nil {
		t.Fatalf("BeginPass failed: %v", err)
	}
	mustAppend(t, p, "draw", 10, 0)
	mustAppend(t, p, "draw", 12, 0)
	if err := p.EndPass(); err != nil {
		t.Fatalf("EndPass failed: %v", err)
	}
	chunks := mustPlan(t, p)
	if len(chunks) != 1 {
		t.Fatalf("chunks = %+v, want the whole pass in one chunk", chunks)
	}
	if chunks[0].Index != 0 || chunks[0].Bytes != 22 || chunks[0].Commands != 4 || chunks[0].FirstCommand != 0 {
		t.Fatalf("chunk = %+v, want index 0, 22 bytes, 4 commands from command 0", chunks[0])
	}
	again := mustPlan(t, p)
	if !reflect.DeepEqual(again, chunks) {
		t.Fatalf("second plan = %+v, want the first plan %+v", again, chunks)
	}
}

func TestPassErrors(t *testing.T) {
	p := newPlanner(t, 64, 8)
	if err := p.EndPass(); !errors.Is(err, impl.ErrPassUnbalanced) {
		t.Fatalf("EndPass without a pass error = %v, want ErrPassUnbalanced", err)
	}
	if err := p.BeginPass("shadow"); err != nil {
		t.Fatalf("BeginPass failed: %v", err)
	}
	if err := p.BeginPass("forward"); !errors.Is(err, impl.ErrPassUnbalanced) {
		t.Fatalf("nested BeginPass error = %v, want ErrPassUnbalanced", err)
	}
	mustAppend(t, p, "draw", 8, 0)
	if _, err := p.Plan(); !errors.Is(err, impl.ErrPassUnbalanced) {
		t.Fatalf("Plan with an open pass error = %v, want ErrPassUnbalanced", err)
	}
	if err := p.EndPass(); err != nil {
		t.Fatalf("EndPass failed: %v", err)
	}
	chunks := mustPlan(t, p)
	if len(chunks) != 1 || chunks[0].Commands != 3 || chunks[0].Bytes != 8 {
		t.Fatalf("chunks = %+v, want one chunk with 3 commands and 8 bytes", chunks)
	}
}

func TestBarrierPairIsNotSplit(t *testing.T) {
	p := newPlanner(t, 10, 4)
	mustAppend(t, p, "draw", 6, 0)
	if err := p.Barrier(); err != nil {
		t.Fatalf("first Barrier failed: %v", err)
	}
	if err := p.Barrier(); err != nil {
		t.Fatalf("second Barrier failed: %v", err)
	}
	mustAppend(t, p, "draw", 6, 0)
	chunks := mustPlan(t, p)
	if len(chunks) != 2 {
		t.Fatalf("chunks = %+v, want two chunks", chunks)
	}
	if chunks[0].Bytes != 6 || chunks[0].Commands != 3 {
		t.Fatalf("first chunk = %+v, want 6 bytes and 3 commands", chunks[0])
	}
	if chunks[1].FirstCommand != 3 || chunks[1].Bytes != 6 || chunks[1].Commands != 1 {
		t.Fatalf("second chunk = %+v, want 6 bytes and 1 command from command 3", chunks[1])
	}

	tight := newPlanner(t, 10, 2)
	mustAppend(t, tight, "draw", 1, 0)
	if err := tight.Barrier(); err != nil {
		t.Fatalf("first tight Barrier failed: %v", err)
	}
	if err := tight.Barrier(); err != nil {
		t.Fatalf("second tight Barrier failed: %v", err)
	}
	mustAppend(t, tight, "draw", 1, 0)
	tightChunks := mustPlan(t, tight)
	if len(tightChunks) != 2 {
		t.Fatalf("tight chunks = %+v, want two chunks", tightChunks)
	}
	if tightChunks[0].Commands != 3 {
		t.Fatalf("first tight chunk = %+v, want the barrier pair kept in one chunk", tightChunks[0])
	}
	if tightChunks[1].FirstCommand != 3 {
		t.Fatalf("second tight chunk starts at command %d, want 3", tightChunks[1].FirstCommand)
	}
}

func TestOddBarrierRejectedAtPlan(t *testing.T) {
	p := newPlanner(t, 100, 10)
	mustAppend(t, p, "draw", 5, 0)
	if err := p.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	if _, err := p.Plan(); !errors.Is(err, impl.ErrBarrierSplit) {
		t.Fatalf("Plan with one barrier error = %v, want ErrBarrierSplit", err)
	}

	separated := newPlanner(t, 100, 10)
	if err := separated.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	mustAppend(t, separated, "draw", 4, 0)
	if err := separated.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	if _, err := separated.Plan(); !errors.Is(err, impl.ErrBarrierSplit) {
		t.Fatalf("Plan with two separated barriers error = %v, want ErrBarrierSplit", err)
	}

	paired := newPlanner(t, 100, 10)
	if err := paired.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	if err := paired.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	chunks := mustPlan(t, paired)
	if len(chunks) != 1 || chunks[0].Commands != 2 || chunks[0].Bytes != 0 {
		t.Fatalf("paired chunks = %+v, want one chunk with the two barriers", chunks)
	}
}

func TestQueryPairing(t *testing.T) {
	p := newPlanner(t, 1000, 20)
	if err := p.EndQuery("q"); !errors.Is(err, impl.ErrQueryUnbalanced) {
		t.Fatalf("EndQuery without a begin error = %v, want ErrQueryUnbalanced", err)
	}
	if err := p.BeginQuery("q"); err != nil {
		t.Fatalf("BeginQuery failed: %v", err)
	}
	if err := p.BeginQuery("q2"); !errors.Is(err, impl.ErrQueryUnbalanced) {
		t.Fatalf("nested BeginQuery error = %v, want ErrQueryUnbalanced", err)
	}
	mustAppend(t, p, "draw", 4, 0)
	if err := p.EndQuery("other"); !errors.Is(err, impl.ErrQueryUnbalanced) {
		t.Fatalf("EndQuery with a wrong id error = %v, want ErrQueryUnbalanced", err)
	}
	if err := p.EndQuery("q"); err != nil {
		t.Fatalf("matching EndQuery failed: %v", err)
	}
	chunks := mustPlan(t, p)
	if len(chunks) != 1 || chunks[0].Commands != 3 || chunks[0].Bytes != 4 {
		t.Fatalf("chunks = %+v, want one chunk with 3 commands and 4 bytes", chunks)
	}
}

func TestPlanSplitsOnLimitsAndKeepsOrder(t *testing.T) {
	p := newPlanner(t, 20, 4)
	mustAppend(t, p, "draw", 8, 0)
	mustAppend(t, p, "draw", 8, 0)
	mustAppend(t, p, "debug", 2, impl.FlagDebugMarker)
	mustAppend(t, p, "debug", 2, impl.FlagDebugMarker)
	mustAppend(t, p, "draw", 8, 0)
	mustAppend(t, p, "draw", 8, 0)
	mustAppend(t, p, "draw", 8, 0)
	chunks := mustPlan(t, p)
	if len(chunks) != 3 {
		t.Fatalf("chunks = %+v, want three chunks", chunks)
	}
	wantBytes := []int{20, 16, 8}
	wantCommands := []int{4, 2, 1}
	wantFirst := []int{0, 4, 6}
	totalCommands := 0
	for i, chunk := range chunks {
		if chunk.Index != i {
			t.Fatalf("chunk %d has index %d, want %d", i, chunk.Index, i)
		}
		if chunk.Bytes > 20 {
			t.Fatalf("chunk %d has %d bytes over the 20 byte limit", i, chunk.Bytes)
		}
		if chunk.Commands > 4 {
			t.Fatalf("chunk %d has %d commands over the 4 command limit", i, chunk.Commands)
		}
		if chunk.Bytes != wantBytes[i] || chunk.Commands != wantCommands[i] || chunk.FirstCommand != wantFirst[i] {
			t.Fatalf("chunk %d = %+v, want bytes %d commands %d first %d", i, chunk, wantBytes[i], wantCommands[i], wantFirst[i])
		}
		totalCommands += chunk.Commands
	}
	if totalCommands != 7 {
		t.Fatalf("chunks cover %d commands, want 7", totalCommands)
	}
}

func TestPlanIsReadOnlyAndRepeatable(t *testing.T) {
	p := newPlanner(t, 20, 5)
	mustAppend(t, p, "draw", 10, 0)
	mustAppend(t, p, "draw", 10, 0)
	mustAppend(t, p, "draw", 10, 0)
	first := mustPlan(t, p)
	if len(first) != 2 || first[0].Bytes != 20 || first[1].Bytes != 10 {
		t.Fatalf("first plan = %+v, want 20 bytes then 10 bytes", first)
	}
	second := mustPlan(t, p)
	if !reflect.DeepEqual(second, first) {
		t.Fatalf("second plan = %+v, want the unchanged first plan %+v", second, first)
	}
	stats := p.Stats()
	if stats.Planned != 2 || stats.Rejected != 0 {
		t.Fatalf("stats = %+v, want 2 planned chunks and no rejections", stats)
	}
	again := p.Stats()
	if again != stats {
		t.Fatalf("repeated stats = %+v, want %+v", again, stats)
	}
}

func TestBytesAndChunksAccess(t *testing.T) {
	p := newPlanner(t, 20, 5)
	mustAppend(t, p, "draw", 10, 0)
	mustAppend(t, p, "draw", 10, 0)
	mustAppend(t, p, "draw", 10, 0)
	chunks := mustPlan(t, p)
	for i, chunk := range chunks {
		got, err := p.Bytes(i)
		if err != nil {
			t.Fatalf("Bytes(%d) failed: %v", i, err)
		}
		if got != chunk.Bytes {
			t.Fatalf("Bytes(%d) = %d, want %d", i, got, chunk.Bytes)
		}
	}
	if _, err := p.Bytes(-1); !errors.Is(err, impl.ErrInvalidChunk) {
		t.Fatalf("Bytes(-1) error = %v, want ErrInvalidChunk", err)
	}
	if _, err := p.Bytes(len(chunks)); !errors.Is(err, impl.ErrInvalidChunk) {
		t.Fatalf("Bytes(%d) error = %v, want ErrInvalidChunk", len(chunks), err)
	}
	listed := p.Chunks()
	if !reflect.DeepEqual(listed, chunks) {
		t.Fatalf("Chunks = %+v, want %+v", listed, chunks)
	}
	listed[0].Index = 99
	again := p.Chunks()
	if again[0].Index != 0 {
		t.Fatalf("Chunks returned shared state, index = %d, want 0", again[0].Index)
	}
}

func TestStatsReportsLimitsAndRejections(t *testing.T) {
	p := newPlanner(t, 12, 3)
	mustAppend(t, p, "draw", 12, 0)
	if err := p.Append("draw", 13, 0); !errors.Is(err, impl.ErrCommandTooLarge) {
		t.Fatalf("oversized append error = %v, want ErrCommandTooLarge", err)
	}
	if err := p.Append("draw", 0, 0); !errors.Is(err, impl.ErrEmptyCommand) {
		t.Fatalf("empty append error = %v, want ErrEmptyCommand", err)
	}
	mustAppend(t, p, "draw", 4, 0)
	mustAppend(t, p, "draw", 4, 0)
	mustAppend(t, p, "draw", 4, 0)
	if before := p.Stats(); before.Planned != 0 || before.Rejected != 2 {
		t.Fatalf("stats before Plan = %+v, want no planned chunks and 2 rejections", before)
	}
	chunks := mustPlan(t, p)
	if len(chunks) != 2 {
		t.Fatalf("chunks = %+v, want two chunks", chunks)
	}
	stats := p.Stats()
	if stats.Planned != 2 || stats.Rejected != 2 {
		t.Fatalf("stats = %+v, want 2 planned chunks and 2 rejections", stats)
	}
	if stats.MaxChunkBytes != 12 || stats.MaxChunkCommands != 3 {
		t.Fatalf("stats limits = %d/%d, want 12/3", stats.MaxChunkBytes, stats.MaxChunkCommands)
	}
	if again := p.Stats(); again != stats {
		t.Fatalf("repeated stats = %+v, want %+v", again, stats)
	}
}

func TestSnapshotRestoreRoundTrip(t *testing.T) {
	p := newPlanner(t, 20, 4)
	mustAppend(t, p, "draw", 8, 0)
	if err := p.BeginPass("shadow"); err != nil {
		t.Fatalf("BeginPass failed: %v", err)
	}
	mustAppend(t, p, "draw", 6, 0)
	if err := p.EndPass(); err != nil {
		t.Fatalf("EndPass failed: %v", err)
	}
	if err := p.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	if err := p.Barrier(); err != nil {
		t.Fatalf("Barrier failed: %v", err)
	}
	original := mustPlan(t, p)
	if len(original) != 2 {
		t.Fatalf("original plan = %+v, want two chunks", original)
	}
	data, err := p.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned no bytes")
	}

	restored := impl.NewCommandChunkPlanner(4, 2)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	after := mustPlan(t, restored)
	if !reflect.DeepEqual(after, original) {
		t.Fatalf("restored plan = %+v, want %+v", after, original)
	}
	stats := restored.Stats()
	if stats.Planned != 2 || stats.MaxChunkBytes != 20 || stats.MaxChunkCommands != 4 {
		t.Fatalf("restored stats = %+v, want 2 chunks with limits 20/4", stats)
	}
	if err := restored.Restore([]byte("{broken")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of broken bytes error = %v, want ErrInvalidSnapshot", err)
	}
	if again := mustPlan(t, restored); !reflect.DeepEqual(again, original) {
		t.Fatalf("plan after rejected Restore = %+v, want the untouched %+v", again, original)
	}
}

func TestRestoreRejectsBrokenChunkIndexes(t *testing.T) {
	broken := []byte(`{"maxBytes":10,"maxCommands":5,"commands":[` +
		`{"kind":"draw","bytes":3,"flags":0,"pass":""},` +
		`{"kind":"draw","bytes":3,"flags":0,"pass":""}],` +
		`"chunks":[{"index":0,"bytes":3,"commands":1,"firstCommand":0},` +
		`{"index":2,"bytes":3,"commands":1,"firstCommand":1}]}`)
	p := newPlanner(t, 10, 5)
	if err := p.Restore(broken); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore with a non-contiguous chunk index error = %v, want ErrInvalidSnapshot", err)
	}
	if err := p.Restore([]byte(`[]`)); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a JSON array error = %v, want ErrInvalidSnapshot", err)
	}
	chunks := mustPlan(t, p)
	if len(chunks) != 0 {
		t.Fatalf("plan after rejected restores = %+v, want an empty plan", chunks)
	}
	if got := p.Stats().Planned; got != 0 {
		t.Fatalf("planned chunks after rejected restores = %d, want 0", got)
	}
}

func TestConcurrentPlanReadersAgree(t *testing.T) {
	p := newPlanner(t, 16, 4)
	for i := 0; i < 4; i++ {
		mustAppend(t, p, "draw", 10, 0)
	}
	expected := mustPlan(t, p)
	if len(expected) != 4 {
		t.Fatalf("plan = %+v, want four chunks", expected)
	}

	const readers = 8
	const loops = 100
	failures := make([]string, readers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			for j := 0; j < loops; j++ {
				chunks, err := p.Plan()
				if err != nil {
					failures[idx] = "Plan failed: " + err.Error()
					return
				}
				if !reflect.DeepEqual(chunks, expected) {
					failures[idx] = "Plan returned a different partition"
					return
				}
				if !reflect.DeepEqual(p.Chunks(), expected) {
					failures[idx] = "Chunks returned a different partition"
					return
				}
				if stats := p.Stats(); stats.Planned != 4 || stats.Rejected != 0 {
					failures[idx] = "Stats changed during concurrent reads"
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	for i, failure := range failures {
		if failure != "" {
			t.Fatalf("reader %d: %s", i, failure)
		}
	}
}
