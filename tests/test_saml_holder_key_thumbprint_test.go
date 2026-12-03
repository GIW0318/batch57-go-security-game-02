package task

import (
	"errors"
	"strings"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-auth-22"
)

var (
	thumbA = strings.Repeat("a1", 32)
	thumbB = strings.Repeat("b2", 32)
	thumbC = strings.Repeat("c3", 32)
	thumbD = strings.Repeat("d4", 32)
)

func newHolder(t *testing.T, maxProofs int) *impl.SamlHolderKeyThumbprint {
	t.Helper()
	h := impl.NewSamlHolderKeyThumbprint(maxProofs)
	if h == nil {
		t.Fatal("NewSamlHolderKeyThumbprint returned nil")
	}
	return h
}

func mustRegister(t *testing.T, h *impl.SamlHolderKeyThumbprint, spID, thumbprint string) {
	t.Helper()
	if err := h.RegisterTrustedThumbprint(spID, thumbprint); err != nil {
		t.Fatalf("RegisterTrustedThumbprint(%q, %q) failed: %v", spID, thumbprint, err)
	}
}

func materialOf(id, chain, thumbprint string) impl.HolderKeyMaterial {
	return impl.HolderKeyMaterial{ID: id, Chain: chain, Thumbprint: thumbprint}
}

func TestRegisterTrustedThumbprintCountsActiveEntries(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mustRegister(t, h, "idp-a", thumbA)
	mustRegister(t, h, "idp-a", thumbB)
	mustRegister(t, h, "idp-b", thumbC)
	stats := h.Stats()
	if stats.Trusted != 3 || stats.Revoked != 0 {
		t.Fatalf("Stats after registrations = %+v, want three trusted entries and no revocation", stats)
	}
}

func TestRegisterRejectsMalformedThumbprint(t *testing.T) {
	h := newHolder(t, 4)
	for _, bad := range []string{"", "abc", "zz11", "aa:bb:zz"} {
		if err := h.RegisterTrustedThumbprint("idp-a", bad); !errors.Is(err, impl.ErrThumbprintMalformed) {
			t.Fatalf("RegisterTrustedThumbprint(%q) error = %v, want ErrThumbprintMalformed", bad, err)
		}
	}
	if stats := h.Stats(); stats.Trusted != 0 || stats.Revoked != 0 {
		t.Fatalf("Stats after rejected registrations = %+v, want an empty registry", stats)
	}
}

func TestValidateAcceptsExactMaterialThumbprint(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mat := materialOf("mat-1", "chain-a", thumbA)
	if err := h.Validate("idp-a", "assert-1", []impl.HolderKeyMaterial{mat}, thumbA, "proof-1", 10); err != nil {
		t.Fatalf("Validate with a matching material failed: %v", err)
	}
	if stats := h.Stats(); stats.Accepted != 1 || stats.Rejected != 0 {
		t.Fatalf("Stats after accepted validation = %+v, want one accepted result", stats)
	}
	got, err := h.GetMaterial("assert-1")
	if err != nil {
		t.Fatalf("GetMaterial(assert-1) failed: %v", err)
	}
	if got != mat {
		t.Fatalf("GetMaterial(assert-1) = %+v, want %+v", got, mat)
	}
}

func TestValidateFailsClosedWithoutMaterials(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	if err := h.Validate("idp-a", "assert-1", nil, thumbA, "proof-1", 10); !errors.Is(err, impl.ErrMaterialMissing) {
		t.Fatalf("Validate with nil materials error = %v, want ErrMaterialMissing", err)
	}
	if err := h.Validate("idp-a", "assert-1", []impl.HolderKeyMaterial{}, thumbA, "proof-1", 11); !errors.Is(err, impl.ErrMaterialMissing) {
		t.Fatalf("Validate with an empty material list error = %v, want ErrMaterialMissing", err)
	}
	stats := h.Stats()
	if stats.Accepted != 0 || stats.Rejected != 0 {
		t.Fatalf("Stats after material-less validations = %+v, want no recorded result", stats)
	}
	if _, err := h.GetMaterial("assert-1"); !errors.Is(err, impl.ErrMaterialMissing) {
		t.Fatalf("GetMaterial(assert-1) error = %v, want ErrMaterialMissing", err)
	}
	mat := materialOf("mat-1", "chain-a", thumbA)
	if err := h.Validate("idp-a", "assert-1", []impl.HolderKeyMaterial{mat}, thumbA, "proof-1", 12); err != nil {
		t.Fatalf("Validate after material-less attempts failed: %v", err)
	}
}

func TestValidateRejectsMismatchedThumbprint(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mat := materialOf("mat-1", "chain-a", thumbB)
	if err := h.Validate("idp-a", "assert-2", []impl.HolderKeyMaterial{mat}, thumbA, "proof-2", 20); !errors.Is(err, impl.ErrThumbprintMismatch) {
		t.Fatalf("Validate with a different material thumbprint error = %v, want ErrThumbprintMismatch", err)
	}
	if stats := h.Stats(); stats.Accepted != 0 || stats.Rejected != 1 {
		t.Fatalf("Stats after mismatch = %+v, want one rejected result", stats)
	}
	if _, err := h.GetMaterial("assert-2"); !errors.Is(err, impl.ErrMaterialMissing) {
		t.Fatalf("GetMaterial(assert-2) error = %v, want ErrMaterialMissing", err)
	}
	if err := h.Validate("idp-a", "assert-2", []impl.HolderKeyMaterial{mat}, thumbA, "proof-2", 21); !errors.Is(err, impl.ErrThumbprintMismatch) {
		t.Fatalf("repeated mismatched validation error = %v, want the first result", err)
	}
}

func TestValidateRejectsMalformedMaterialThumbprint(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mat := materialOf("mat-1", "chain-a", "xyz")
	if err := h.Validate("idp-a", "assert-3", []impl.HolderKeyMaterial{mat}, thumbA, "proof-3", 30); !errors.Is(err, impl.ErrThumbprintMalformed) {
		t.Fatalf("Validate with a malformed material thumbprint error = %v, want ErrThumbprintMalformed", err)
	}
	if stats := h.Stats(); stats.Accepted != 0 || stats.Rejected != 1 {
		t.Fatalf("Stats after malformed material = %+v, want one rejected result", stats)
	}
}

func TestValidateRequiresProviderTrust(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-b", thumbA)
	mat := materialOf("mat-1", "chain-a", thumbA)
	if err := h.Validate("idp-a", "assert-4", []impl.HolderKeyMaterial{mat}, thumbA, "proof-4", 40); !errors.Is(err, impl.ErrChainUntrusted) {
		t.Fatalf("Validate for an unregistered provider error = %v, want ErrChainUntrusted", err)
	}
	if stats := h.Stats(); stats.Trusted != 1 || stats.Rejected != 1 {
		t.Fatalf("Stats after untrusted provider = %+v, want one trusted entry and one rejection", stats)
	}
}

func TestRevokedThumbprintIsRejectedImmediately(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mustRegister(t, h, "idp-a", thumbB)
	if err := h.RevokeThumbprint("idp-a", thumbA); err != nil {
		t.Fatalf("RevokeThumbprint failed: %v", err)
	}
	stats := h.Stats()
	if stats.Trusted != 1 || stats.Revoked != 1 {
		t.Fatalf("Stats after revocation = %+v, want one active and one revoked entry", stats)
	}
	mat := materialOf("mat-1", "chain-a", thumbA)
	if err := h.Validate("idp-a", "assert-5", []impl.HolderKeyMaterial{mat}, thumbA, "proof-5", 50); !errors.Is(err, impl.ErrThumbprintRevoked) {
		t.Fatalf("Validate with a revoked thumbprint error = %v, want ErrThumbprintRevoked", err)
	}
}

func TestValidateAcceptsWhenAnyMaterialMatches(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbB)
	materials := []impl.HolderKeyMaterial{
		materialOf("mat-1", "chain-a", thumbB),
		materialOf("mat-2", "chain-b", thumbC),
	}
	if err := h.Validate("idp-a", "assert-6", materials, thumbB, "proof-6", 60); err != nil {
		t.Fatalf("Validate with a matching first material failed: %v", err)
	}
	got, err := h.GetMaterial("assert-6")
	if err != nil {
		t.Fatalf("GetMaterial(assert-6) failed: %v", err)
	}
	if got.ID != "mat-1" {
		t.Fatalf("GetMaterial(assert-6) = %+v, want the matching mat-1", got)
	}
}

func TestValidateRejectsWhenNoMaterialMatches(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	materials := []impl.HolderKeyMaterial{
		materialOf("mat-1", "chain-a", thumbC),
		materialOf("mat-2", "chain-b", thumbD),
	}
	if err := h.Validate("idp-a", "assert-7", materials, thumbA, "proof-7", 70); !errors.Is(err, impl.ErrThumbprintMismatch) {
		t.Fatalf("Validate with no matching material error = %v, want ErrThumbprintMismatch", err)
	}
	if stats := h.Stats(); stats.Accepted != 0 || stats.Rejected != 1 {
		t.Fatalf("Stats after unmatched materials = %+v, want one rejected result", stats)
	}
}

func TestProofNumbersAreSingleUse(t *testing.T) {
	h := newHolder(t, 8)
	mustRegister(t, h, "idp-a", thumbA)
	first := []impl.HolderKeyMaterial{materialOf("mat-1", "chain-a", thumbA)}
	if err := h.Validate("idp-a", "assert-8", first, thumbA, "proof-8", 80); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	second := []impl.HolderKeyMaterial{materialOf("mat-2", "chain-a", thumbA)}
	if err := h.Validate("idp-a", "assert-9", second, thumbA, "proof-8", 81); !errors.Is(err, impl.ErrProofReused) {
		t.Fatalf("Validate reusing a proof error = %v, want ErrProofReused", err)
	}
	if err := h.ConsumeProof("proof-8"); !errors.Is(err, impl.ErrProofReused) {
		t.Fatalf("ConsumeProof on a used proof error = %v, want ErrProofReused", err)
	}
	if err := h.ConsumeProof("proof-9"); err != nil {
		t.Fatalf("ConsumeProof on a fresh proof failed: %v", err)
	}
	if err := h.ConsumeProof("proof-9"); !errors.Is(err, impl.ErrProofReused) {
		t.Fatalf("second ConsumeProof error = %v, want ErrProofReused", err)
	}
	if stats := h.Stats(); stats.Reused != 3 {
		t.Fatalf("Stats after proof reuse = %+v, want three reuse rejections", stats)
	}
	if err := h.Validate("idp-a", "assert-8", first, thumbA, "proof-8", 82); err != nil {
		t.Fatalf("repeated accepted assertion failed: %v", err)
	}
}

func TestAssertionRepeatIsIdempotent(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mustRegister(t, h, "idp-a", thumbB)
	first := []impl.HolderKeyMaterial{materialOf("mat-1", "chain-a", thumbA)}
	if err := h.Validate("idp-a", "assert-10", first, thumbA, "proof-10", 100); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	if err := h.Validate("idp-a", "assert-10", first, thumbA, "proof-10", 101); err != nil {
		t.Fatalf("repeated Validate with the same content failed: %v", err)
	}
	if stats := h.Stats(); stats.Accepted != 1 || stats.Rejected != 0 {
		t.Fatalf("Stats after idempotent repeat = %+v, want one accepted result", stats)
	}
	conflict := []impl.HolderKeyMaterial{materialOf("mat-2", "chain-b", thumbB)}
	if err := h.Validate("idp-a", "assert-10", conflict, thumbB, "proof-11", 102); !errors.Is(err, impl.ErrAssertionRejected) {
		t.Fatalf("Validate with different content error = %v, want ErrAssertionRejected", err)
	}
	got, err := h.GetMaterial("assert-10")
	if err != nil {
		t.Fatalf("GetMaterial(assert-10) failed: %v", err)
	}
	if got.ID != "mat-1" {
		t.Fatalf("GetMaterial(assert-10) = %+v, want the originally bound mat-1", got)
	}
	if stats := h.Stats(); stats.Accepted != 1 || stats.Rejected != 0 {
		t.Fatalf("Stats after conflicting repeat = %+v, want the original result unchanged", stats)
	}
	if err := h.Validate("idp-a", "assert-10", first, thumbA, "proof-10", 103); err != nil {
		t.Fatalf("Validate with the original content failed: %v", err)
	}
}

func TestProofCapacityAndExpire(t *testing.T) {
	h := newHolder(t, 2)
	mustRegister(t, h, "idp-a", thumbA)
	mustRegister(t, h, "idp-a", thumbB)
	mustRegister(t, h, "idp-a", thumbC)
	if err := h.Validate("idp-a", "assert-11", []impl.HolderKeyMaterial{materialOf("mat-1", "chain-a", thumbA)}, thumbA, "proof-12", 200); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	if err := h.Validate("idp-a", "assert-12", []impl.HolderKeyMaterial{materialOf("mat-2", "chain-a", thumbB)}, thumbB, "proof-13", 200); err != nil {
		t.Fatalf("second Validate failed: %v", err)
	}
	if err := h.Validate("idp-a", "assert-13", []impl.HolderKeyMaterial{materialOf("mat-3", "chain-a", thumbC)}, thumbC, "proof-14", 200); !errors.Is(err, impl.ErrAssertionRejected) {
		t.Fatalf("Validate past the proof capacity error = %v, want ErrAssertionRejected", err)
	}
	if released := h.Expire(200); released != 0 {
		t.Fatalf("Expire at the recording tick released %d proof numbers, want 0", released)
	}
	if released := h.Expire(1 << 40); released != 2 {
		t.Fatalf("Expire past the liveness window released %d proof numbers, want 2", released)
	}
	if err := h.Validate("idp-a", "assert-14", []impl.HolderKeyMaterial{materialOf("mat-3", "chain-a", thumbC)}, thumbC, "proof-14", 1<<40); err != nil {
		t.Fatalf("Validate after proof release failed: %v", err)
	}
	if stats := h.Stats(); stats.Accepted != 3 || stats.Rejected != 1 {
		t.Fatalf("Stats after capacity cycle = %+v, want three accepted and one rejected", stats)
	}

	blocked := newHolder(t, 0)
	mustRegister(t, blocked, "idp-a", thumbA)
	if err := blocked.Validate("idp-a", "assert-15", []impl.HolderKeyMaterial{materialOf("mat-1", "chain-a", thumbA)}, thumbA, "proof-15", 10); !errors.Is(err, impl.ErrAssertionRejected) {
		t.Fatalf("Validate with a zero proof capacity error = %v, want ErrAssertionRejected", err)
	}
}

func TestSnapshotRestoreKeepsTrustedProofsAndResults(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	mustRegister(t, h, "idp-a", thumbB)
	mustRegister(t, h, "idp-b", thumbC)
	if err := h.RevokeThumbprint("idp-a", thumbB); err != nil {
		t.Fatalf("RevokeThumbprint failed: %v", err)
	}
	mat := materialOf("mat-1", "chain-a", thumbA)
	if err := h.Validate("idp-a", "assert-16", []impl.HolderKeyMaterial{mat}, thumbA, "proof-16", 300); err != nil {
		t.Fatalf("Validate before Snapshot failed: %v", err)
	}
	snapshot, err := h.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	before := h.Stats()
	if err := h.Restore(impl.Snapshot{}); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an empty snapshot error = %v, want ErrInvalidSnapshot", err)
	}
	if after := h.Stats(); after != before {
		t.Fatalf("Stats after rejected Restore = %+v, want %+v", after, before)
	}

	restored := newHolder(t, 1)
	if err := restored.Restore(snapshot); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if err := restored.Restore(snapshot); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	if got := restored.Stats(); got != before {
		t.Fatalf("Stats after Restore = %+v, want %+v", got, before)
	}
	if err := restored.Validate("idp-a", "assert-17", []impl.HolderKeyMaterial{materialOf("mat-2", "chain-a", thumbB)}, thumbB, "proof-17", 301); !errors.Is(err, impl.ErrThumbprintRevoked) {
		t.Fatalf("Validate with the restored revoked thumbprint error = %v, want ErrThumbprintRevoked", err)
	}
	if err := restored.Validate("idp-a", "assert-18", []impl.HolderKeyMaterial{mat}, thumbA, "proof-18", 302); err != nil {
		t.Fatalf("Validate with a restored trusted thumbprint failed: %v", err)
	}
	if err := restored.Validate("idp-a", "assert-19", []impl.HolderKeyMaterial{mat}, thumbA, "proof-16", 303); !errors.Is(err, impl.ErrProofReused) {
		t.Fatalf("Validate with a restored used proof error = %v, want ErrProofReused", err)
	}
}

func TestConcurrentValidateSameAssertion(t *testing.T) {
	h := newHolder(t, 4)
	mustRegister(t, h, "idp-a", thumbA)
	materials := []impl.HolderKeyMaterial{materialOf("mat-1", "chain-a", thumbA)}
	const workers = 8
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			<-start
			errs <- h.Validate("idp-a", "assert-20", materials, thumbA, "proof-19", int64(400+offset))
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Validate failed: %v", err)
		}
	}
	if stats := h.Stats(); stats.Accepted != 1 {
		t.Fatalf("Stats after concurrent Validate = %+v, want exactly one accepted result", stats)
	}
	if released := h.Expire(1 << 40); released != 1 {
		t.Fatalf("Expire released %d proof numbers, want the single proof used by the accepted result", released)
	}
}
