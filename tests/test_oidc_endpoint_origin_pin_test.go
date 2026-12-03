package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-auth-20"
)

const (
	issuerA     = "https://idp-a.example"
	tokenA      = "https://idp-a.example/token"
	jwksA       = "https://idp-a.example/keys"
	issuerB     = "https://idp-b.example"
	tokenB      = "https://idp-b.example/token"
	jwksB       = "https://idp-b.example/keys"
	issuerC     = "https://idp-c.example"
	tokenC      = "https://idp-c.example/token"
	jwksC       = "https://idp-c.example/keys"
	redirectURI = "https://app.example/cb"
)

func newPin(t *testing.T) *impl.OidcEndpointOriginPin {
	t.Helper()
	pin, err := impl.NewOidcEndpointOriginPin(0)
	if err != nil {
		t.Fatalf("NewOidcEndpointOriginPin failed: %v", err)
	}
	if pin == nil {
		t.Fatal("NewOidcEndpointOriginPin returned nil")
	}
	return pin
}

func mustRegister(t *testing.T, pin *impl.OidcEndpointOriginPin, providerID, issuer, tokenOrigin, jwksOrigin string, expiresTick int64) {
	t.Helper()
	if err := pin.Register(providerID, issuer, tokenOrigin, jwksOrigin, expiresTick); err != nil {
		t.Fatalf("Register(%q, %q, %q, %q, %d) failed: %v", providerID, issuer, tokenOrigin, jwksOrigin, expiresTick, err)
	}
}

func mustBegin(t *testing.T, pin *impl.OidcEndpointOriginPin, providerID, state, redirectURI string, tick int64) {
	t.Helper()
	if err := pin.Begin(providerID, state, redirectURI, tick); err != nil {
		t.Fatalf("Begin(%q, %q, %q, %d) failed: %v", providerID, state, redirectURI, tick, err)
	}
}

func mustCallback(t *testing.T, pin *impl.OidcEndpointOriginPin, providerID, issuer, tokenOrigin, code string, tick int64) {
	t.Helper()
	if err := pin.Callback(providerID, issuer, tokenOrigin, code, tick); err != nil {
		t.Fatalf("Callback(%q, %q, %q, %q, %d) failed: %v", providerID, issuer, tokenOrigin, code, tick, err)
	}
}

func TestRegisterStoresProviderBinding(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)

	meta, ok := pin.GetMetadata("prov-a")
	if !ok {
		t.Fatal("GetMetadata(prov-a) reports no registered provider")
	}
	if meta.Issuer != issuerA || meta.TokenOrigin != tokenA || meta.JwksOrigin != jwksA || meta.ExpiresTick != 1000 {
		t.Fatalf("metadata = %+v, want the registered binding with deadline 1000", meta)
	}

	if _, ok := pin.GetMetadata("prov-missing"); ok {
		t.Fatal("GetMetadata(prov-missing) reports a provider that was never registered")
	}

	meta.TokenOrigin = "https://idp-b.example/token"
	again, ok := pin.GetMetadata("prov-a")
	if !ok || again.TokenOrigin != tokenA {
		t.Fatalf("metadata after caller mutation = %+v/%v, want the internal binding %q", again, ok, tokenA)
	}

	stats := pin.Stats()
	if stats.Active != 1 || stats.Expired != 0 || stats.Denied != 0 || stats.States != 0 {
		t.Fatalf("Stats = %+v, want one active provider and no states", stats)
	}
}

func TestRegisterRejectsBlankFields(t *testing.T) {
	pin := newPin(t)
	if err := pin.Register("prov-a", "", tokenA, jwksA, 1000); !errors.Is(err, impl.ErrIssuerMismatch) {
		t.Fatalf("Register with a blank issuer error = %v, want ErrIssuerMismatch", err)
	}
	if err := pin.Register("prov-a", issuerA, "", jwksA, 1000); !errors.Is(err, impl.ErrOriginMismatch) {
		t.Fatalf("Register with a blank token origin error = %v, want ErrOriginMismatch", err)
	}
	if err := pin.Register("prov-a", issuerA, tokenA, "", 1000); !errors.Is(err, impl.ErrOriginMismatch) {
		t.Fatalf("Register with a blank jwks origin error = %v, want ErrOriginMismatch", err)
	}
	if _, ok := pin.GetMetadata("prov-a"); ok {
		t.Fatal("a rejected Register created a provider binding")
	}
}

func TestRepeatedRegisterNeverMovesExpiryBack(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)

	mustRegister(t, pin, "prov-a", issuerA, "https://idp-a.example/v2/token", "https://idp-a.example/v2/keys", 1500)
	meta, ok := pin.GetMetadata("prov-a")
	if !ok || meta.ExpiresTick != 1500 || meta.TokenOrigin != "https://idp-a.example/v2/token" {
		t.Fatalf("metadata after refresh = %+v/%v, want the refreshed binding with deadline 1500", meta, ok)
	}
	if stats := pin.Stats(); stats.Active != 1 {
		t.Fatalf("Stats after refresh = %+v, want one active provider", stats)
	}

	if err := pin.Register("prov-a", issuerA, tokenA, jwksA, 1200); err == nil {
		t.Fatal("Register with an earlier deadline succeeded, want a refusal")
	}
	meta, ok = pin.GetMetadata("prov-a")
	if !ok || meta.ExpiresTick != 1500 || meta.TokenOrigin != "https://idp-a.example/v2/token" {
		t.Fatalf("metadata after refused refresh = %+v/%v, want the previous binding untouched", meta, ok)
	}
}

func TestOriginComparisonIgnoresPathAndDefaultPort(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)

	if err := pin.Callback("prov-a", issuerA, "http://idp-a.example/token", "code-1", 20); !errors.Is(err, impl.ErrOriginMismatch) {
		t.Fatalf("Callback with a different scheme error = %v, want ErrOriginMismatch", err)
	}
	if err := pin.Callback("prov-a", issuerA, "https://idp-b.example/token", "code-1", 21); !errors.Is(err, impl.ErrOriginMismatch) {
		t.Fatalf("Callback with a different host error = %v, want ErrOriginMismatch", err)
	}
	if err := pin.Callback("prov-a", issuerA, "https://idp-a.example:443/other/token", "code-1", 22); err != nil {
		t.Fatalf("Callback with the same scheme, host and default port but another path failed: %v", err)
	}
}

func TestBeginRejectsUnknownProvider(t *testing.T) {
	pin := newPin(t)
	if err := pin.Begin("prov-missing", "st-1", redirectURI, 10); !errors.Is(err, impl.ErrProviderUnknown) {
		t.Fatalf("Begin on an unknown provider error = %v, want ErrProviderUnknown", err)
	}
	if stats := pin.Stats(); stats.States != 0 {
		t.Fatalf("Stats after rejected Begin = %+v, want no states", stats)
	}

	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)
	if stats := pin.Stats(); stats.States != 1 {
		t.Fatalf("Stats after Begin = %+v, want one state", stats)
	}
}

func TestBeginDuplicateStateVoidsOldBinding(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-dup", redirectURI, 10)

	if err := pin.Begin("prov-a", "st-dup", "https://app.example/other", 11); !errors.Is(err, impl.ErrStateUnknown) {
		t.Fatalf("a second Begin with the same state error = %v, want ErrStateUnknown", err)
	}
	if err := pin.Callback("prov-a", issuerA, tokenA, "code-1", 20); !errors.Is(err, impl.ErrStateUnknown) {
		t.Fatalf("Callback after the state was voided error = %v, want ErrStateUnknown", err)
	}
	if stats := pin.Stats(); stats.States != 0 {
		t.Fatalf("Stats after the duplicate Begin = %+v, want no state left", stats)
	}
}

func TestCallbackRejectsUnknownState(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	if err := pin.Callback("prov-a", issuerA, tokenA, "code-1", 20); !errors.Is(err, impl.ErrStateUnknown) {
		t.Fatalf("Callback without a Begin error = %v, want ErrStateUnknown", err)
	}
	if stats := pin.Stats(); stats.States != 0 {
		t.Fatalf("Stats after rejected Callback = %+v, want no states", stats)
	}
}

func TestCallbackIssuerMismatchKeepsState(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)

	if err := pin.Callback("prov-a", issuerA+"/", tokenA, "code-1", 20); !errors.Is(err, impl.ErrIssuerMismatch) {
		t.Fatalf("Callback with a trailing slash in the issuer error = %v, want ErrIssuerMismatch", err)
	}
	if err := pin.Callback("prov-a", "https://IDP-A.example", tokenA, "code-1", 21); !errors.Is(err, impl.ErrIssuerMismatch) {
		t.Fatalf("Callback with a differently cased issuer error = %v, want ErrIssuerMismatch", err)
	}
	if err := pin.Callback("prov-a", issuerA, "https://idp-a.example:443/token", "code-1", 22); err != nil {
		t.Fatalf("Callback after rejected issuers failed: %v", err)
	}

	grant, err := pin.Exchange("prov-a", "code-1", 30)
	if err != nil {
		t.Fatalf("Exchange after the accepted callback failed: %v", err)
	}
	if grant.Provider != "prov-a" || grant.Code != "code-1" || grant.IssuedTick != 30 {
		t.Fatalf("grant = %+v, want prov-a/code-1 issued at 30", grant)
	}
}

func TestExchangeIssuesOneGrantPerState(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)
	mustCallback(t, pin, "prov-a", issuerA, tokenA, "code-1", 20)

	first, err := pin.Exchange("prov-a", "code-1", 30)
	if err != nil {
		t.Fatalf("first Exchange failed: %v", err)
	}
	if first.Provider != "prov-a" || first.Code != "code-1" || first.IssuedTick != 30 {
		t.Fatalf("first grant = %+v, want prov-a/code-1 issued at 30", first)
	}

	second, err := pin.Exchange("prov-a", "code-1", 31)
	if !errors.Is(err, impl.ErrExchangeDenied) {
		t.Fatalf("second Exchange error = %v, want ErrExchangeDenied", err)
	}
	if second != (impl.Grant{}) {
		t.Fatalf("second Exchange grant = %+v, want the zero grant", second)
	}
	if _, err := pin.Exchange("prov-a", "code-missing", 32); !errors.Is(err, impl.ErrExchangeDenied) {
		t.Fatalf("Exchange with an unknown code error = %v, want ErrExchangeDenied", err)
	}

	stats := pin.Stats()
	if stats.Active != 1 || stats.Denied != 2 || stats.States != 1 {
		t.Fatalf("Stats = %+v, want one active provider, two denials and one state", stats)
	}
}

func TestExchangeDeniedWhenProviderBindingDrifts(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)
	mustCallback(t, pin, "prov-a", issuerA, tokenA, "code-1", 20)

	mustRegister(t, pin, "prov-a", "https://idp-b.example", "https://idp-b.example/token", "https://idp-b.example/keys", 2000)
	grant, err := pin.Exchange("prov-a", "code-1", 30)
	if !errors.Is(err, impl.ErrExchangeDenied) {
		t.Fatalf("Exchange after the provider binding moved error = %v, want ErrExchangeDenied", err)
	}
	if grant != (impl.Grant{}) {
		t.Fatalf("denied Exchange grant = %+v, want the zero grant", grant)
	}
	if stats := pin.Stats(); stats.Denied != 1 {
		t.Fatalf("Stats after the denied Exchange = %+v, want one denial", stats)
	}
}

func TestExchangeRefusesRedirectAndKeepsState(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)
	mustCallback(t, pin, "prov-a", issuerA, tokenA, "code-1", 20)

	grant, err := pin.Exchange("prov-a", "https://idp-b.example/authorize", 30)
	if !errors.Is(err, impl.ErrRedirectRefused) {
		t.Fatalf("Exchange against a redirect value error = %v, want ErrRedirectRefused", err)
	}
	if grant != (impl.Grant{}) {
		t.Fatalf("refused Exchange grant = %+v, want the zero grant", grant)
	}

	ok, err := pin.Exchange("prov-a", "code-1", 31)
	if err != nil {
		t.Fatalf("Exchange after the refused redirect failed: %v", err)
	}
	if ok.Code != "code-1" || ok.IssuedTick != 31 {
		t.Fatalf("grant after the refused redirect = %+v, want code-1 issued at 31", ok)
	}
}

func TestExpiredMetadataFailsClosed(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 100)
	mustRegister(t, pin, "prov-b", issuerB, tokenB, jwksB, 100)
	mustBegin(t, pin, "prov-a", "st-a", redirectURI, 10)
	mustCallback(t, pin, "prov-a", issuerA, tokenA, "code-a", 20)

	if n := pin.Expire(101); n != 2 {
		t.Fatalf("Expire(101) = %d, want 2 providers marked expired", n)
	}
	if n := pin.Expire(101); n != 0 {
		t.Fatalf("second Expire(101) = %d, want 0 providers changed", n)
	}
	if _, err := pin.Exchange("prov-a", "code-a", 102); !errors.Is(err, impl.ErrMetadataExpired) {
		t.Fatalf("Exchange after expiry error = %v, want ErrMetadataExpired", err)
	}

	mustRegister(t, pin, "prov-c", issuerC, tokenC, jwksC, 100)
	if _, err := pin.Exchange("prov-c", "code-missing", 150); !errors.Is(err, impl.ErrMetadataExpired) {
		t.Fatalf("Exchange of a provider past its deadline error = %v, want ErrMetadataExpired", err)
	}

	const workers = 8
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := pin.Exchange("prov-a", "code-a", 102)
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	for err := range results {
		if !errors.Is(err, impl.ErrMetadataExpired) {
			t.Fatalf("a concurrent Exchange on an expired provider returned %v, want ErrMetadataExpired", err)
		}
	}

	stats := pin.Stats()
	if stats.Active != 0 || stats.Expired != 3 {
		t.Fatalf("Stats = %+v, want three expired providers", stats)
	}
}

func TestRefreshMetadataOnlyPushesExpiryForward(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)

	if err := pin.RefreshMetadata("prov-missing", 2000, 10); !errors.Is(err, impl.ErrProviderUnknown) {
		t.Fatalf("RefreshMetadata on an unknown provider error = %v, want ErrProviderUnknown", err)
	}
	if err := pin.RefreshMetadata("prov-a", 1500, 10); err != nil {
		t.Fatalf("RefreshMetadata forward failed: %v", err)
	}
	meta, ok := pin.GetMetadata("prov-a")
	if !ok || meta.ExpiresTick != 1500 {
		t.Fatalf("metadata after refresh = %+v/%v, want deadline 1500", meta, ok)
	}

	if err := pin.RefreshMetadata("prov-a", 1200, 20); err == nil {
		t.Fatal("RefreshMetadata with an earlier deadline succeeded, want a refusal")
	}
	meta, ok = pin.GetMetadata("prov-a")
	if !ok || meta.ExpiresTick != 1500 {
		t.Fatalf("metadata after refused refresh = %+v/%v, want deadline 1500 untouched", meta, ok)
	}

	if n := pin.Expire(1501); n != 1 {
		t.Fatalf("Expire(1501) = %d, want 1", n)
	}
	if err := pin.RefreshMetadata("prov-a", 5000, 1502); !errors.Is(err, impl.ErrMetadataExpired) {
		t.Fatalf("RefreshMetadata on an expired provider error = %v, want ErrMetadataExpired", err)
	}
	meta, ok = pin.GetMetadata("prov-a")
	if !ok || meta.ExpiresTick != 1500 {
		t.Fatalf("metadata after the refused refresh = %+v/%v, want deadline 1500", meta, ok)
	}
}

func TestSnapshotRestoreKeepsBindingsAndExpiry(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustRegister(t, pin, "prov-b", issuerB, tokenB, jwksB, 100)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)
	mustCallback(t, pin, "prov-a", issuerA, tokenA, "code-1", 20)
	if n := pin.Expire(150); n != 1 {
		t.Fatalf("Expire(150) = %d, want 1", n)
	}

	snap, err := pin.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Providers) != 2 || len(snap.States) != 1 || len(snap.Expired) != 1 {
		t.Fatalf("snapshot = %+v, want two providers, one state and one expired binding", snap)
	}

	restored := newPin(t)
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if err := restored.Restore(snap); err != nil {
		t.Fatalf("repeated Restore failed: %v", err)
	}
	meta, ok := restored.GetMetadata("prov-a")
	if !ok || meta.Issuer != issuerA || meta.TokenOrigin != tokenA || meta.JwksOrigin != jwksA || meta.ExpiresTick != 1000 {
		t.Fatalf("restored metadata = %+v/%v, want the original binding", meta, ok)
	}
	grant, err := restored.Exchange("prov-a", "code-1", 30)
	if err != nil {
		t.Fatalf("Exchange after Restore failed: %v", err)
	}
	if grant.Code != "code-1" || grant.IssuedTick != 30 {
		t.Fatalf("grant after Restore = %+v, want code-1 issued at 30", grant)
	}
	if _, err := restored.Exchange("prov-b", "", 40); !errors.Is(err, impl.ErrMetadataExpired) {
		t.Fatalf("Exchange on the restored expired binding error = %v, want ErrMetadataExpired", err)
	}
	stats := restored.Stats()
	if stats.Active != 1 || stats.Expired != 1 {
		t.Fatalf("Stats after Restore = %+v, want one active and one expired provider", stats)
	}

	bad := impl.Snapshot{Providers: []impl.ProviderBinding{{ProviderID: "prov-x", TokenOrigin: tokenA, JwksOrigin: jwksA, ExpiresTick: 5}}}
	if err := restored.Restore(bad); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of an invalid snapshot error = %v, want ErrInvalidSnapshot", err)
	}
	if _, ok := restored.GetMetadata("prov-x"); ok {
		t.Fatal("an invalid Restore created a provider binding")
	}
	if _, err := restored.Exchange("prov-a", "code-1", 31); !errors.Is(err, impl.ErrExchangeDenied) {
		t.Fatalf("Exchange after the invalid Restore error = %v, want ErrExchangeDenied", err)
	}
}

func TestConcurrentExchangeSameCodeIsAtomic(t *testing.T) {
	pin := newPin(t)
	mustRegister(t, pin, "prov-a", issuerA, tokenA, jwksA, 1000)
	mustBegin(t, pin, "prov-a", "st-1", redirectURI, 10)
	mustCallback(t, pin, "prov-a", issuerA, tokenA, "code-1", 20)

	const workers = 16
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := pin.Exchange("prov-a", "code-1", 30)
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	granted := 0
	denied := 0
	failed := 0
	for err := range results {
		switch {
		case err == nil:
			granted++
		case errors.Is(err, impl.ErrExchangeDenied):
			denied++
		default:
			failed++
		}
	}
	if granted != 1 || denied != workers-1 || failed != 0 {
		t.Fatalf("concurrent exchanges granted=%d denied=%d failed=%d, want 1/%d/0", granted, denied, failed, workers-1)
	}
	stats := pin.Stats()
	if stats.Denied != workers-1 {
		t.Fatalf("Stats after concurrent exchanges = %+v, want %d denials", stats, workers-1)
	}
}
