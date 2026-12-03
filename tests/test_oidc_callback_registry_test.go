package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-auth-19"
)

const (
	alphaCallback = "https://idp-alpha.example.com/oidc/alpha/callback"
	betaCallback  = "https://idp-beta.example.com/oidc/beta/callback"
	storeCallback = "https://idp-alpha.example.com:8443/oidc/store/callback"
)

func newRegistry(t *testing.T, maxCallbacks int) *impl.OidcCallbackRegistry {
	t.Helper()
	registry := impl.NewOidcCallbackRegistry(maxCallbacks)
	if registry == nil {
		t.Fatal("NewOidcCallbackRegistry returned nil")
	}
	return registry
}

func mustRegister(t *testing.T, registry *impl.OidcCallbackRegistry, providerID, uri string) {
	t.Helper()
	if err := registry.Register(providerID, uri); err != nil {
		t.Fatalf("Register(%q, %q) failed: %v", providerID, uri, err)
	}
}

func mustBegin(t *testing.T, registry *impl.OidcCallbackRegistry, providerID, uri, state string, tick int) {
	t.Helper()
	if err := registry.Begin(providerID, uri, state, tick); err != nil {
		t.Fatalf("Begin(%q, %q, %q, %d) failed: %v", providerID, uri, state, tick, err)
	}
}

func mustCallback(t *testing.T, registry *impl.OidcCallbackRegistry, providerID, uri, state string, tick int) impl.CallbackResult {
	t.Helper()
	result, err := registry.Callback(providerID, uri, state, tick)
	if err != nil {
		t.Fatalf("Callback(%q, %q, %q, %d) failed: %v", providerID, uri, state, tick, err)
	}
	return result
}

func TestRegisterAndCheckRegistered(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)

	registered, err := registry.CheckRegistered("provider-alpha", alphaCallback)
	if err != nil {
		t.Fatalf("CheckRegistered of a registered callback error = %v, want nil", err)
	}
	if !registered {
		t.Fatal("CheckRegistered reports a registered callback as unknown")
	}

	registered, err = registry.CheckRegistered("provider-alpha", alphaCallback+"/")
	if registered {
		t.Fatal("CheckRegistered accepted a callback whose path gained a trailing slash")
	}
	if !errors.Is(err, impl.ErrCallbackMismatch) {
		t.Fatalf("CheckRegistered of a trailing-slash variant error = %v, want ErrCallbackMismatch", err)
	}

	registered, err = registry.CheckRegistered("provider-alpha", "https://idp-alpha.example.com/oidc/alpha/other")
	if registered || !errors.Is(err, impl.ErrCallbackMismatch) {
		t.Fatalf("CheckRegistered of a sibling path = %v/%v, want false and ErrCallbackMismatch", registered, err)
	}

	registered, err = registry.CheckRegistered("provider-alpha", "https://unrelated.example.net/elsewhere")
	if registered || !errors.Is(err, impl.ErrCallbackUnknown) {
		t.Fatalf("CheckRegistered of an unrelated address = %v/%v, want false and ErrCallbackUnknown", registered, err)
	}

	stats := registry.Stats()
	if stats.Providers != 1 || stats.Callbacks != 1 {
		t.Fatalf("Stats = %+v, want one provider with one callback", stats)
	}
}

func TestRegisterIsIdempotentPerProvider(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustRegister(t, registry, "provider-alpha", alphaCallback)

	views := registry.Registrations("provider-alpha")
	if len(views) != 1 {
		t.Fatalf("Registrations = %d entries, want exactly one after a repeated Register", len(views))
	}
	if views[0].ProviderID != "provider-alpha" || views[0].URI != alphaCallback || views[0].Disabled {
		t.Fatalf("registration view = %+v, want an enabled registration for provider-alpha", views[0])
	}
	if stats := registry.Stats(); stats.Callbacks != 1 {
		t.Fatalf("Stats after a repeated Register = %+v, want one callback", stats)
	}
}

func TestRegistrationLimitIsHardCeiling(t *testing.T) {
	registry := newRegistry(t, 2)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustRegister(t, registry, "provider-beta", betaCallback)

	gammaCallback := "https://idp-gamma.example.com/oidc/gamma/callback"
	if err := registry.Register("provider-gamma", gammaCallback); !errors.Is(err, impl.ErrLimitExceeded) {
		t.Fatalf("Register past the ceiling error = %v, want ErrLimitExceeded", err)
	}
	if registered, err := registry.CheckRegistered("provider-gamma", gammaCallback); registered || !errors.Is(err, impl.ErrCallbackUnknown) {
		t.Fatalf("CheckRegistered after a rejected Register = %v/%v, want false and ErrCallbackUnknown", registered, err)
	}
	if stats := registry.Stats(); stats.Callbacks != 2 {
		t.Fatalf("Stats after a rejected Register = %+v, want the two existing callbacks", stats)
	}

	blocked := newRegistry(t, 0)
	if err := blocked.Register("provider-alpha", alphaCallback); !errors.Is(err, impl.ErrLimitExceeded) {
		t.Fatalf("Register with a zero ceiling error = %v, want ErrLimitExceeded", err)
	}
	if views := blocked.Registrations(""); len(views) != 0 {
		t.Fatalf("Registrations after a zero-ceiling Register = %d entries, want none", len(views))
	}
}

func TestRegistrationLimitDoesNotConstrainStates(t *testing.T) {
	registry := newRegistry(t, 1)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	for _, state := range []string{"state-0", "state-1", "state-2", "state-3", "state-4"} {
		mustBegin(t, registry, "provider-alpha", alphaCallback, state, 10)
	}
	if stats := registry.Stats(); stats.Pending != 5 {
		t.Fatalf("Stats after five begins = %+v, want five pending state strings", stats)
	}
	result := mustCallback(t, registry, "provider-alpha", alphaCallback, "state-2", 20)
	if result.State != "state-2" || result.ProviderID != "provider-alpha" {
		t.Fatalf("callback result = %+v, want state-2 for provider-alpha", result)
	}
}

func TestBeginRejectsUnknownCallback(t *testing.T) {
	registry := newRegistry(t, 4)
	if err := registry.Begin("provider-alpha", "https://ghost.example.org/oidc/ghost/callback", "state-1", 10); !errors.Is(err, impl.ErrCallbackUnknown) {
		t.Fatalf("Begin on an unregistered callback error = %v, want ErrCallbackUnknown", err)
	}
	if stats := registry.Stats(); stats.Pending != 0 {
		t.Fatalf("Stats after a rejected Begin = %+v, want no pending state strings", stats)
	}

	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-1", 10)
	if stats := registry.Stats(); stats.Pending != 1 {
		t.Fatalf("Stats after Begin = %+v, want one pending state string", stats)
	}
}

func TestBeginRejectsCallbackOwnedByAnotherProvider(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustRegister(t, registry, "provider-beta", betaCallback)

	if err := registry.Begin("provider-alpha", betaCallback, "state-1", 10); !errors.Is(err, impl.ErrCallbackMismatch) {
		t.Fatalf("Begin with another provider's callback error = %v, want ErrCallbackMismatch", err)
	}
	if stats := registry.Stats(); stats.Pending != 0 {
		t.Fatalf("Stats after a cross-provider Begin = %+v, want no pending state strings", stats)
	}

	mustBegin(t, registry, "provider-beta", betaCallback, "state-1", 20)
}

func TestCallbackRejectsForeignProviderState(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustRegister(t, registry, "provider-beta", betaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-alpha", 10)

	if _, err := registry.Callback("provider-beta", betaCallback, "state-alpha", 20); !errors.Is(err, impl.ErrCallbackMismatch) {
		t.Fatalf("Callback under another provider error = %v, want ErrCallbackMismatch", err)
	}
	if stats := registry.Stats(); stats.Pending != 1 {
		t.Fatalf("Stats after a cross-provider Callback = %+v, want the state string to stay pending", stats)
	}

	result := mustCallback(t, registry, "provider-alpha", alphaCallback, "state-alpha", 21)
	if result.ProviderID != "provider-alpha" || result.URI != alphaCallback {
		t.Fatalf("accepted callback result = %+v, want provider-alpha and its callback", result)
	}
	if result.State != "state-alpha" || result.IssuedAt != 10 || result.AcceptedAt != 21 {
		t.Fatalf("accepted callback timing = %+v, want state-alpha issued at 10 and accepted at 21", result)
	}
}

func TestCallbackConsumesStateOnce(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-1", 10)

	mustCallback(t, registry, "provider-alpha", alphaCallback, "state-1", 20)
	if _, err := registry.Callback("provider-alpha", alphaCallback, "state-1", 21); !errors.Is(err, impl.ErrStateUnknown) {
		t.Fatalf("second Callback for the same state error = %v, want ErrStateUnknown", err)
	}
	stats := registry.Stats()
	if stats.Accepted != 1 || stats.Pending != 0 {
		t.Fatalf("Stats after a consumed state = %+v, want one accepted and no pending", stats)
	}
}

func TestCallbackRejectsUnknownState(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-1", 10)

	if _, err := registry.Callback("provider-alpha", alphaCallback, "state-never", 20); !errors.Is(err, impl.ErrStateUnknown) {
		t.Fatalf("Callback with an unknown state error = %v, want ErrStateUnknown", err)
	}
	if stats := registry.Stats(); stats.Pending != 1 {
		t.Fatalf("Stats after a rejected Callback = %+v, want the begun state to stay pending", stats)
	}

	result := mustCallback(t, registry, "provider-alpha", alphaCallback, "state-1", 21)
	if result.State != "state-1" {
		t.Fatalf("callback result state = %q, want state-1", result.State)
	}
}

func TestCallbackRequiresExactCallbackSegments(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", storeCallback)
	mustBegin(t, registry, "provider-alpha", storeCallback, "state-1", 10)

	variants := []string{
		"https://idp-alpha.example.com:8443/oidc/store/callback/",
		"HTTPS://IDP-ALPHA.EXAMPLE.COM:8443/oidc/store/callback",
		"https://idp-alpha.example.com/oidc/store/callback",
	}
	for _, variant := range variants {
		if _, err := registry.Callback("provider-alpha", variant, "state-1", 20); !errors.Is(err, impl.ErrCallbackMismatch) {
			t.Fatalf("Callback with variant %q error = %v, want ErrCallbackMismatch", variant, err)
		}
	}
	if stats := registry.Stats(); stats.Pending != 1 {
		t.Fatalf("Stats after mismatched callbacks = %+v, want the state to stay pending", stats)
	}

	result := mustCallback(t, registry, "provider-alpha", storeCallback, "state-1", 21)
	if result.URI != storeCallback || result.AcceptedAt != 21 {
		t.Fatalf("callback result = %+v, want the registered callback accepted at 21", result)
	}
}

func TestDisableMarksRegistrationAndBlocksBegin(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	if err := registry.Disable("provider-alpha", alphaCallback); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}

	registered, err := registry.CheckRegistered("provider-alpha", alphaCallback)
	if err != nil || !registered {
		t.Fatalf("CheckRegistered after Disable = %v/%v, want the registration to remain", registered, err)
	}
	views := registry.Registrations("provider-alpha")
	if len(views) != 1 || !views[0].Disabled {
		t.Fatalf("Registrations after Disable = %+v, want one disabled registration", views)
	}
	if stats := registry.Stats(); stats.Disabled != 1 || stats.Callbacks != 1 {
		t.Fatalf("Stats after Disable = %+v, want one disabled callback", stats)
	}
	if err := registry.Begin("provider-alpha", alphaCallback, "state-1", 10); !errors.Is(err, impl.ErrCallbackDisabled) {
		t.Fatalf("Begin on a disabled callback error = %v, want ErrCallbackDisabled", err)
	}
	if err := registry.Disable("provider-alpha", "https://ghost.example.org/oidc/ghost/callback"); !errors.Is(err, impl.ErrCallbackUnknown) {
		t.Fatalf("Disable of an unregistered callback error = %v, want ErrCallbackUnknown", err)
	}
}

func TestReRegisterRestoresDisabledCallback(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-1", 10)
	if err := registry.Disable("provider-alpha", alphaCallback); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}

	mustRegister(t, registry, "provider-alpha", alphaCallback)
	views := registry.Registrations("provider-alpha")
	if len(views) != 1 || views[0].Disabled {
		t.Fatalf("Registrations after re-registering = %+v, want one enabled registration", views)
	}

	result := mustCallback(t, registry, "provider-alpha", alphaCallback, "state-1", 20)
	if result.State != "state-1" || result.ProviderID != "provider-alpha" {
		t.Fatalf("callback result after re-registering = %+v, want state-1 accepted", result)
	}
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-2", 30)
}

func TestExpireSweepsOnlyExpiredPendingStates(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-early", 100)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-late", 800)
	mustCallback(t, registry, "provider-alpha", alphaCallback, "state-early", 200)

	if _, err := registry.Callback("provider-alpha", alphaCallback, "state-late", 1401); !errors.Is(err, impl.ErrStateExpired) {
		t.Fatalf("Callback past the lifetime error = %v, want ErrStateExpired", err)
	}
	if stats := registry.Stats(); stats.Pending != 1 {
		t.Fatalf("Stats after an expired Callback = %+v, want the state to stay pending until swept", stats)
	}
	if removed := registry.Expire(1000); removed != 0 {
		t.Fatalf("Expire before the lifetime end = %d, want 0", removed)
	}
	if removed := registry.Expire(1400); removed != 1 {
		t.Fatalf("Expire at the lifetime end = %d, want 1", removed)
	}
	stats := registry.Stats()
	if stats.Pending != 0 || stats.Expired != 1 || stats.Accepted != 1 {
		t.Fatalf("Stats after Expire = %+v, want no pending, one expired and one accepted", stats)
	}
}

func TestSnapshotRestoreKeepsRegistrationsAndStates(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustRegister(t, registry, "provider-beta", betaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-alpha", 10)
	mustBegin(t, registry, "provider-beta", betaCallback, "state-beta", 20)
	if err := registry.Disable("provider-beta", betaCallback); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}

	data, err := registry.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}

	restored := newRegistry(t, 1)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	if registered, err := restored.CheckRegistered("provider-alpha", alphaCallback); err != nil || !registered {
		t.Fatalf("restored alpha registration = %v/%v, want registered", registered, err)
	}
	if registered, err := restored.CheckRegistered("provider-beta", betaCallback); err != nil || !registered {
		t.Fatalf("restored beta registration = %v/%v, want registered", registered, err)
	}
	views := restored.Registrations("provider-beta")
	if len(views) != 1 || !views[0].Disabled {
		t.Fatalf("restored beta views = %+v, want one disabled registration", views)
	}
	if err := restored.Begin("provider-beta", betaCallback, "state-new", 30); !errors.Is(err, impl.ErrCallbackDisabled) {
		t.Fatalf("Begin on the restored disabled callback error = %v, want ErrCallbackDisabled", err)
	}

	result := mustCallback(t, restored, "provider-alpha", alphaCallback, "state-alpha", 40)
	if result.State != "state-alpha" || result.IssuedAt != 10 {
		t.Fatalf("restored callback result = %+v, want state-alpha issued at 10", result)
	}

	if err := restored.Restore([]byte("{not-json")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	if registered, err := restored.CheckRegistered("provider-alpha", alphaCallback); err != nil || !registered {
		t.Fatalf("registration after a rejected Restore = %v/%v, want the live registry unchanged", registered, err)
	}
	if views := restored.Registrations(""); len(views) != 2 {
		t.Fatalf("Registrations after a rejected Restore = %d entries, want the two live registrations", len(views))
	}
	mustBegin(t, restored, "provider-alpha", alphaCallback, "state-after", 50)
}

func TestConcurrentCallbacksConsumeStateOnce(t *testing.T) {
	registry := newRegistry(t, 4)
	mustRegister(t, registry, "provider-alpha", alphaCallback)
	mustBegin(t, registry, "provider-alpha", alphaCallback, "state-1", 10)

	const callers = 8
	start := make(chan struct{})
	errs := make(chan error, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := registry.Callback("provider-alpha", alphaCallback, "state-1", 20)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)

	accepted := 0
	unknown := 0
	for err := range errs {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, impl.ErrStateUnknown):
			unknown++
		default:
			t.Fatalf("concurrent Callback returned an unexpected error: %v", err)
		}
	}
	if accepted != 1 || unknown != callers-1 {
		t.Fatalf("concurrent results: %d accepted and %d unknown, want 1 accepted and %d unknown", accepted, unknown, callers-1)
	}
	stats := registry.Stats()
	if stats.Accepted != 1 || stats.Pending != 0 {
		t.Fatalf("Stats after concurrent callbacks = %+v, want one accepted and no pending", stats)
	}
}
