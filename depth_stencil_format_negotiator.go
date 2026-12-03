package task

import "errors"

var errNotImplemented = errors.New("not implemented")

var (
	// ErrUnknownFormat reports a format name that was never registered, or a
	// registration whose name is blank or whose depth width is not positive.
	ErrUnknownFormat = errors.New("depth stencil format is not registered")
	// ErrNoCandidate reports a request that no registered format can serve.
	ErrNoCandidate = errors.New("no registered format satisfies the request")
	// ErrDepthBitsInsufficient reports that every candidate is narrower than the
	// requested depth width.
	ErrDepthBitsInsufficient = errors.New("no candidate reaches the requested depth width")
	// ErrStencilMissing reports that the request needs a stencil component while
	// no registered format carries one.
	ErrStencilMissing = errors.New("request needs a stencil component but no candidate carries one")
	// ErrSampleCountUnsupported reports that no candidate supports the requested
	// sample count.
	ErrSampleCountUnsupported = errors.New("no candidate supports the requested sample count")
	// ErrAspectUnsupported reports an aspect view that the format kind or the
	// attachment group cannot serve.
	ErrAspectUnsupported = errors.New("aspect is not served by the format or its attachment group")
	// ErrInvalidSnapshot reports snapshot data that cannot be restored.
	ErrInvalidSnapshot = errors.New("invalid depth stencil negotiator snapshot")
)

// FormatChoice.Kind values describe how the depth and stencil components are
// packaged for one negotiation: a single packed target, a separated pair of
// depth and stencil faces, or a missing result when nothing can serve.
const (
	KindPacked   = "packed"
	KindSeparate = "separate"
	KindMissing  = "missing"
)

// Aspect names used by SupportsAspect and AspectView.
const (
	AspectDepth    = "depth"
	AspectStencil  = "stencil"
	AspectCombined = "combined"
)

// Usage tokens understood by the negotiator. UsageSeparate marks a format that
// is only used as one face of a separated depth and stencil pair; the other
// tokens are ordinary view purposes that a request may ask for.
const (
	UsageSeparate    = "separate"
	UsageDepthSample = "depth_sample"
	UsageStencilTest = "stencil_test"
)

// Missing tokens reported on a FormatChoice when negotiation fails. They can
// appear together.
const (
	MissingStencil   = "stencil_component_missing"
	MissingDepthBits = "depth_bits_insufficient"
	MissingSamples   = "sample_count_exceeded"
	MissingUsage     = "usage_not_declared"
)

// FormatRequest is one depth stencil target request. DepthBits is required.
// NeedStencil and Usage are judged separately, so a usage that names stencil
// testing also demands a stencil component.
type FormatRequest struct {
	DepthBits   int    `json:"depthBits"`
	NeedStencil bool   `json:"needStencil"`
	Samples     int    `json:"samples"`
	Usage       string `json:"usage"`
}

// FormatChoice is the outcome of one negotiation. A packed choice fills both
// face names with the same format; a separate choice names the depth face and
// the stencil face and their shared attachment group.
type FormatChoice struct {
	Name          string   `json:"name"`
	Kind          string   `json:"kind"`
	DepthFormat   string   `json:"depthFormat"`
	StencilFormat string   `json:"stencilFormat"`
	DepthBits     int      `json:"depthBits"`
	StencilBits   int      `json:"stencilBits"`
	Samples       int      `json:"samples"`
	Group         string   `json:"group"`
	Missing       []string `json:"missing,omitempty"`
}

// AspectBinding describes where one aspect of a format is bound.
type AspectBinding struct {
	Format   string `json:"format"`
	Aspect   string `json:"aspect"`
	Group    string `json:"group"`
	Samples  int    `json:"samples"`
	Packed   bool   `json:"packed"`
	Complete bool   `json:"complete"`
}

// NegotiatorStats summarizes the registered formats and negotiation activity.
type NegotiatorStats struct {
	Formats      int
	Packed       int
	Separate     int
	DepthOnly    int
	Negotiations int
	LastKind     string
	BoundAspects int
}

// DepthStencilFormatNegotiator registers depth stencil formats and picks one
// for a request by depth width, stencil component, sample count and usage.
type DepthStencilFormatNegotiator struct {
}

// NewDepthStencilFormatNegotiator creates an empty negotiator.
func NewDepthStencilFormatNegotiator() *DepthStencilFormatNegotiator {
	return &DepthStencilFormatNegotiator{}
}

// RegisterFormat adds or updates one format and the purposes it declares.
func (n *DepthStencilFormatNegotiator) RegisterFormat(name string, depthBits, stencilBits, maxSamples int, usages ...string) error {
	return errNotImplemented
}

// Negotiate picks the format for one request and records the result.
func (n *DepthStencilFormatNegotiator) Negotiate(req FormatRequest) (FormatChoice, error) {
	return FormatChoice{}, errNotImplemented
}

// Candidates lists the formats that can take part in a satisfying choice.
func (n *DepthStencilFormatNegotiator) Candidates(req FormatRequest) []string {
	return nil
}

// Select previews the choice for one request without recording it.
func (n *DepthStencilFormatNegotiator) Select(req FormatRequest) (FormatChoice, error) {
	return FormatChoice{}, errNotImplemented
}

// SupportsAspect reports whether the format can serve the aspect.
func (n *DepthStencilFormatNegotiator) SupportsAspect(format, aspect string) bool {
	return false
}

// AspectView binds or reports one aspect of a format.
func (n *DepthStencilFormatNegotiator) AspectView(format, aspect string) (AspectBinding, error) {
	return AspectBinding{}, errNotImplemented
}

// Explain renders one registered format.
func (n *DepthStencilFormatNegotiator) Explain(format string) string {
	return ""
}

// Stats summarizes registered formats, negotiation activity and bound aspects.
func (n *DepthStencilFormatNegotiator) Stats() NegotiatorStats {
	return NegotiatorStats{}
}

// LastChoice reports the most recent successful negotiation.
func (n *DepthStencilFormatNegotiator) LastChoice() (FormatChoice, bool) {
	return FormatChoice{}, false
}

// Snapshot serializes the registered formats, the last negotiation result and
// the bound aspects.
func (n *DepthStencilFormatNegotiator) Snapshot() ([]byte, error) {
	return nil, errNotImplemented
}

// Restore replaces every held format, the last choice and the aspect bindings
// with snapshot data.
func (n *DepthStencilFormatNegotiator) Restore(data []byte) error {
	return errNotImplemented
}
