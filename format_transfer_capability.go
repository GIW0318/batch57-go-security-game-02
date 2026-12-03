// Package task models a format transfer capability registry for captured
// frames: it records the surface formats, the directed steps every registered
// format pair allows, the formats that can be resolved and the formats that can
// have mip chains generated, then answers the shortest legal transfer path
// between a source and a destination format for one intended use.
package task

import (
	"errors"
	"sync"
)

var (
	errNotImplemented = errors.New("not implemented")

	// ErrUnknownFormat reports a blank name, a repeated registration of the
	// same format name, or a query against a format that was never registered.
	ErrUnknownFormat = errors.New("FTC_UNKNOWN_FORMAT")
	// ErrNoPath reports a request for which no legal transfer path exists.
	ErrNoPath = errors.New("FTC_NO_PATH")
	// ErrOpUnsupported reports a step that the addressed format cannot carry
	// out, such as a resolve or mip step on a format that was never registered
	// for it, or mip generation on a compressed format.
	ErrOpUnsupported = errors.New("FTC_OP_UNSUPPORTED")
	// ErrImplicitConversion reports a step whose source, target and operation
	// are not all present in the registry.
	ErrImplicitConversion = errors.New("FTC_IMPLICIT_CONVERSION")
	// ErrInvalidPlan reports a plan whose steps do not form a connected chain
	// that starts at its source and ends at its target.
	ErrInvalidPlan = errors.New("FTC_INVALID_PLAN")
	// ErrInvalidSnapshot reports a snapshot that cannot be restored.
	ErrInvalidSnapshot = errors.New("FTC_INVALID_SNAPSHOT")
)

// Op is one transfer step that a registered format pair may carry out.
type Op string

// The five step kinds a format pair may allow.
const (
	OpCopy     Op = "copy"
	OpResolve  Op = "resolve"
	OpRerender Op = "rerender"
	OpMipGen   Op = "mipgen"
	OpBarrier  Op = "barrier"
)

// Usage is the intended use of the destination surface.
type Usage string

// The three uses a destination surface may serve.
const (
	UsageAttachment Usage = "attachment"
	UsageSampling   Usage = "sampling"
	UsageClear      Usage = "clear"
)

// Step is one hop of a transfer plan.
type Step struct {
	Src string
	Dst string
	Op  Op
}

// Plan is a legal transfer path from Src to Dst for one Usage.
type Plan struct {
	Src   string
	Dst   string
	Usage Usage
	Steps []Step
}

// Stats summarises the registry and the requests answered so far.
type Stats struct {
	Formats int
	Pairs   int
	Plans   int
	NoPath  int
}

// FormatSpec is the persisted form of one registered format.
type FormatSpec struct {
	Name       string
	Compressed bool
}

// PairSpec is the persisted form of one registered format pair.
type PairSpec struct {
	Src string
	Dst string
	Ops []Op
}

// Snapshot is a complete copy of the registry and its request counters.
type Snapshot struct {
	Version    int
	Generation int64
	Formats    []FormatSpec
	Pairs      []PairSpec
	Resolves   []string
	Mips       []string
	Plans      int
	NoPath     int
}

// FormatTransferCapability records the transfer capability table of one
// offline replay session.
type FormatTransferCapability struct {
	mu       sync.Mutex
	formats  map[string]bool
	pairs    map[string][]Op
	resolves map[string]bool
	mips     map[string]bool
}

// NewFormatTransferCapability builds an empty capability table.
func NewFormatTransferCapability() *FormatTransferCapability {
	return &FormatTransferCapability{
		formats:  make(map[string]bool),
		pairs:    make(map[string][]Op),
		resolves: make(map[string]bool),
		mips:     make(map[string]bool),
	}
}

// RegisterFormat records one surface format and whether it is compressed.
func (c *FormatTransferCapability) RegisterFormat(name string, compressed bool) error {
	return errNotImplemented
}

// RegisterPair records the steps available on one directed format pair.
func (c *FormatTransferCapability) RegisterPair(src, dst string, ops ...Op) error {
	return errNotImplemented
}

// RegisterResolve marks one format as resolvable.
func (c *FormatTransferCapability) RegisterResolve(format string) error {
	return errNotImplemented
}

// RegisterMipGen marks one format as able to have mip chains generated.
func (c *FormatTransferCapability) RegisterMipGen(format string) error {
	return errNotImplemented
}

// Plan finds the shortest legal path from src to dst for the given usage.
func (c *FormatTransferCapability) Plan(src, dst string, usage Usage) (*Plan, error) {
	return nil, errNotImplemented
}

// Steps returns the steps of a plan as a read-only copy.
func (c *FormatTransferCapability) Steps(p *Plan) []Step {
	return nil
}

// Validate checks that every step of a plan is registered and connected.
func (c *FormatTransferCapability) Validate(p *Plan) error {
	return errNotImplemented
}

// Intermediate reports the single intermediate format of a two-step plan.
func (c *FormatTransferCapability) Intermediate(p *Plan) (string, bool) {
	return "", false
}

// Explain renders a readable description of a plan.
func (c *FormatTransferCapability) Explain(p *Plan) string {
	return ""
}

// Snapshot copies the whole capability table and its counters.
func (c *FormatTransferCapability) Snapshot() (Snapshot, error) {
	return Snapshot{}, errNotImplemented
}

// Restore replaces the whole capability table from a snapshot.
func (c *FormatTransferCapability) Restore(s Snapshot) error {
	return errNotImplemented
}

// Stats reports the registry sizes and the request counters.
func (c *FormatTransferCapability) Stats() Stats {
	return Stats{}
}
