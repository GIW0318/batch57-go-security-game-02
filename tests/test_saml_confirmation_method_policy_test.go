package task

import (
	"errors"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-auth-21"
)

const (
	testRecipient = "https://sp-a.example/acs"
	holderMethod  = "holder-of-key"
	bearerMethod  = "bearer"
	x509Method    = "x509"
)

func mustRegister(t *testing.T, p *impl.SamlConfirmationMethodPolicy, spID, operation string, methods []string) {
	t.Helper()
	if err := p.SetPolicy(spID, operation, methods); err != nil {
		t.Fatalf("SetPolicy(%q, %q, %v) failed: %v", spID, operation, methods, err)
	}
}

func holderConfirmation(recipient string, notOnOrAfter int64) impl.ConfirmationMethod {
	return impl.ConfirmationMethod{Method: holderMethod, Recipient: recipient, NotOnOrAfter: notOnOrAfter}
}

func TestUnknownPolicyPairIsRejected(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})

	if _, err := p.GetPolicy("sp-a", "logout"); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("GetPolicy for an unregistered operation = %v, want ErrPolicyUnknown", err)
	}
	if _, err := p.GetPolicy("sp-b", "login"); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("GetPolicy for an unregistered service provider = %v, want ErrPolicyUnknown", err)
	}
	if err := p.DisablePolicy("sp-b", "login"); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("DisablePolicy for an unregistered pair = %v, want ErrPolicyUnknown", err)
	}
	if err := p.Validate("sp-b", "login", "a-1", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 10); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("Validate for an unregistered pair = %v, want ErrPolicyUnknown", err)
	}
	if stats := p.Stats(); stats.Accepted != 0 {
		t.Fatalf("Stats after rejected calls = %+v, want no accepted assertion", stats)
	}
}

func TestEmptyMethodSetIsNotRegistered(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	if err := p.SetPolicy("sp-a", "login", nil); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("SetPolicy with no methods = %v, want ErrPolicyUnknown", err)
	}
	if err := p.SetPolicy("sp-a", "login", []string{}); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("SetPolicy with an empty method set = %v, want ErrPolicyUnknown", err)
	}
	if _, err := p.GetPolicy("sp-a", "login"); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("GetPolicy after an empty registration = %v, want ErrPolicyUnknown", err)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 10); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("Validate against an empty registration = %v, want ErrPolicyUnknown", err)
	}
}

func TestGetPolicyReturnsRegisteredSet(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod, x509Method})

	got, err := p.GetPolicy("sp-a", "login")
	if err != nil {
		t.Fatalf("GetPolicy failed: %v", err)
	}
	if got.SPID != "sp-a" || got.Operation != "login" {
		t.Fatalf("GetPolicy identity = %+v, want sp-a/login", got)
	}
	if got.Disabled {
		t.Fatal("a newly registered policy reports Disabled")
	}
	if len(got.Methods) != 2 || got.Methods[0] != holderMethod || got.Methods[1] != x509Method {
		t.Fatalf("GetPolicy methods = %v, want %v", got.Methods, []string{holderMethod, x509Method})
	}
	got.Methods[0] = "mutated"
	again, err := p.GetPolicy("sp-a", "login")
	if err != nil {
		t.Fatalf("second GetPolicy failed: %v", err)
	}
	if again.Methods[0] != holderMethod {
		t.Fatalf("GetPolicy exposes the stored method slice: %v", again.Methods)
	}
}

func TestRepeatedRegistrationReplacesMethodSet(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(8)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 10); err != nil {
		t.Fatalf("Validate under the first method set failed: %v", err)
	}

	mustRegister(t, p, "sp-a", "login", []string{x509Method})

	got, err := p.GetPolicy("sp-a", "login")
	if err != nil {
		t.Fatalf("GetPolicy after re-registration failed: %v", err)
	}
	if len(got.Methods) != 1 || got.Methods[0] != x509Method {
		t.Fatalf("methods after re-registration = %v, want only %q", got.Methods, x509Method)
	}
	if err := p.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 11); !errors.Is(err, impl.ErrMethodNotAllowed) {
		t.Fatalf("Validate with the replaced method = %v, want ErrMethodNotAllowed", err)
	}
	x509 := impl.ConfirmationMethod{Method: x509Method, Recipient: testRecipient, NotOnOrAfter: 100}
	if err := p.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{x509}, testRecipient, 11); err != nil {
		t.Fatalf("Validate with the new method failed: %v", err)
	}
	if stats := p.Stats(); stats.Accepted != 2 {
		t.Fatalf("Stats after re-registration = %+v, want both accepted assertions kept", stats)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{x509}, testRecipient, 12); !errors.Is(err, impl.ErrAssertionReused) {
		t.Fatalf("re-validation of a-1 = %v, want ErrAssertionReused", err)
	}
}

func TestDisableIsImmediateAndRepeatable(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	if err := p.DisablePolicy("sp-a", "login"); err != nil {
		t.Fatalf("DisablePolicy failed: %v", err)
	}
	conf := holderConfirmation(testRecipient, 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 10); !errors.Is(err, impl.ErrPolicyDisabled) {
		t.Fatalf("Validate after DisablePolicy = %v, want ErrPolicyDisabled", err)
	}
	got, err := p.GetPolicy("sp-a", "login")
	if err != nil {
		t.Fatalf("GetPolicy after DisablePolicy failed: %v", err)
	}
	if !got.Disabled {
		t.Fatal("GetPolicy does not report the disabled marker")
	}
	if len(got.Methods) != 1 || got.Methods[0] != holderMethod {
		t.Fatalf("methods after DisablePolicy = %v, want the registered set kept", got.Methods)
	}
	before := p.Stats()
	if err := p.DisablePolicy("sp-a", "login"); err != nil {
		t.Fatalf("repeated DisablePolicy failed: %v", err)
	}
	if after := p.Stats(); after != before {
		t.Fatalf("Stats changed after a repeated disable: before=%+v after=%+v", before, after)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 10); !errors.Is(err, impl.ErrPolicyDisabled) {
		t.Fatalf("Validate after repeated DisablePolicy = %v, want ErrPolicyDisabled", err)
	}
}

func TestValidationWithoutConfirmationIsRejected(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	if err := p.Validate("sp-a", "login", "a-1", nil, testRecipient, 10); !errors.Is(err, impl.ErrMethodMissing) {
		t.Fatalf("Validate with nil confirmations = %v, want ErrMethodMissing", err)
	}
	if err := p.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{}, testRecipient, 10); !errors.Is(err, impl.ErrMethodMissing) {
		t.Fatalf("Validate with an empty confirmation slice = %v, want ErrMethodMissing", err)
	}
	if stats := p.Stats(); stats.Accepted != 0 {
		t.Fatalf("Stats after empty validations = %+v, want no accepted assertion", stats)
	}
}

func TestUnknownConfirmationMethodFailsClosed(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	unknown := impl.ConfirmationMethod{Method: x509Method, Recipient: testRecipient, NotOnOrAfter: 100}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{unknown}, testRecipient, 10); !errors.Is(err, impl.ErrMethodNotAllowed) {
		t.Fatalf("Validate with an unregistered method = %v, want ErrMethodNotAllowed", err)
	}
	blank := impl.ConfirmationMethod{Method: "", Recipient: testRecipient, NotOnOrAfter: 100}
	if err := p.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{blank}, testRecipient, 10); !errors.Is(err, impl.ErrMethodNotAllowed) {
		t.Fatalf("Validate with a blank method = %v, want ErrMethodNotAllowed", err)
	}
	if stats := p.Stats(); stats.Accepted != 0 {
		t.Fatalf("Stats after fail-closed validations = %+v, want no accepted assertion", stats)
	}
}

func TestBearerNotAllowedForHolderKeyOperation(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	bearer := impl.ConfirmationMethod{Method: bearerMethod, Recipient: testRecipient, NotOnOrAfter: 100}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{bearer}, testRecipient, 10); !errors.Is(err, impl.ErrMethodNotAllowed) {
		t.Fatalf("bearer confirmation for a holder-of-key operation = %v, want ErrMethodNotAllowed", err)
	}
	if stats := p.Stats(); stats.Accepted != 0 {
		t.Fatalf("bearer confirmation created an accepted record: %+v", stats)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 10); err != nil {
		t.Fatalf("the same assertion with a holder-of-key confirmation failed: %v", err)
	}
}

func TestRecipientMismatchIsRejected(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	wrong := holderConfirmation("https://other.example/acs", 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{wrong}, testRecipient, 10); !errors.Is(err, impl.ErrRecipientMismatch) {
		t.Fatalf("Validate for another recipient = %v, want ErrRecipientMismatch", err)
	}
	if stats := p.Stats(); stats.Accepted != 0 {
		t.Fatalf("Stats after a recipient mismatch = %+v, want no accepted assertion", stats)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 10); err != nil {
		t.Fatalf("the same assertion at the right recipient failed: %v", err)
	}
}

func TestExpiryEndIsClosedInterval(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	conf := holderConfirmation(testRecipient, 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 100); !errors.Is(err, impl.ErrAssertionExpired) {
		t.Fatalf("Validate at the expiry tick = %v, want ErrAssertionExpired", err)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 101); !errors.Is(err, impl.ErrAssertionExpired) {
		t.Fatalf("Validate past the expiry tick = %v, want ErrAssertionExpired", err)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 99); err != nil {
		t.Fatalf("Validate one tick before expiry failed: %v", err)
	}
}

func TestAcceptedAssertionCannotBeValidatedAgain(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	conf := holderConfirmation(testRecipient, 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 10); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 11); !errors.Is(err, impl.ErrAssertionReused) {
		t.Fatalf("second Validate of the same assertion = %v, want ErrAssertionReused", err)
	}
	if stats := p.Stats(); stats.Accepted != 1 {
		t.Fatalf("Stats after a repeated assertion = %+v, want one record", stats)
	}
}

func TestExpireReleasesAssertionIdentifier(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	conf := holderConfirmation(testRecipient, 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 10); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	if removed := p.Expire(99); removed != 0 {
		t.Fatalf("Expire one tick before the end = %d, want 0", removed)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 99); !errors.Is(err, impl.ErrAssertionReused) {
		t.Fatalf("Validate before Expire released the record = %v, want ErrAssertionReused", err)
	}
	if removed := p.Expire(100); removed != 1 {
		t.Fatalf("Expire at the end tick = %d, want 1", removed)
	}
	if stats := p.Stats(); stats.Accepted != 0 || stats.Expired != 1 {
		t.Fatalf("Stats after Expire = %+v, want no record and one expired", stats)
	}
	fresh := holderConfirmation(testRecipient, 200)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{fresh}, testRecipient, 101); err != nil {
		t.Fatalf("Validate after the record expired failed: %v", err)
	}
	if stats := p.Stats(); stats.Accepted != 1 {
		t.Fatalf("Stats after re-accepting the identifier = %+v, want one record", stats)
	}
}

func TestAcceptedRecordLimitIsHard(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(1)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	first := holderConfirmation(testRecipient, 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{first}, testRecipient, 10); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	second := holderConfirmation(testRecipient, 200)
	if err := p.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{second}, testRecipient, 20); err == nil {
		t.Fatal("Validate past the accepted record limit succeeded")
	}
	if stats := p.Stats(); stats.Accepted != 1 {
		t.Fatalf("Stats after reaching the limit = %+v, want the existing record kept", stats)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{first}, testRecipient, 21); !errors.Is(err, impl.ErrAssertionReused) {
		t.Fatalf("Validate of the recorded assertion = %v, want ErrAssertionReused; the valid record must not be evicted", err)
	}
	if removed := p.Expire(150); removed != 1 {
		t.Fatalf("Expire = %d, want the expired record removed", removed)
	}
	if err := p.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{second}, testRecipient, 151); err != nil {
		t.Fatalf("Validate after capacity was released failed: %v", err)
	}

	closed := impl.NewSamlConfirmationMethodPolicy(0)
	mustRegister(t, closed, "sp-a", "login", []string{holderMethod})
	if err := closed.Validate("sp-a", "login", "z-1", []impl.ConfirmationMethod{holderConfirmation(testRecipient, 100)}, testRecipient, 10); err == nil {
		t.Fatal("a policy constructed with a zero record budget accepted an assertion")
	}
	if stats := closed.Stats(); stats.Accepted != 0 {
		t.Fatalf("Stats for the zero-budget policy = %+v, want no record", stats)
	}
}

func TestSnapshotRestoreKeepsPoliciesAndAcceptedIDs(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(2)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	mustRegister(t, p, "sp-a", "refresh", []string{bearerMethod})
	if err := p.DisablePolicy("sp-a", "refresh"); err != nil {
		t.Fatalf("DisablePolicy failed: %v", err)
	}
	conf := holderConfirmation(testRecipient, 100)
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 10); err != nil {
		t.Fatalf("Validate before the snapshot failed: %v", err)
	}
	data, err := p.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}
	if err := p.Restore([]byte("{not-json")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data = %v, want ErrInvalidSnapshot", err)
	}
	refresh, err := p.GetPolicy("sp-a", "refresh")
	if err != nil || !refresh.Disabled || len(refresh.Methods) != 1 || refresh.Methods[0] != bearerMethod {
		t.Fatalf("policy after a rejected Restore = %+v (err %v), want the disabled bearer pair kept", refresh, err)
	}
	if err := p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 11); !errors.Is(err, impl.ErrAssertionReused) {
		t.Fatalf("accepted identifier after a rejected Restore = %v, want ErrAssertionReused", err)
	}

	restored := impl.NewSamlConfirmationMethodPolicy(1)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	login, err := restored.GetPolicy("sp-a", "login")
	if err != nil || len(login.Methods) != 1 || login.Methods[0] != holderMethod || login.Disabled {
		t.Fatalf("restored login policy = %+v (err %v)", login, err)
	}
	refresh, err = restored.GetPolicy("sp-a", "refresh")
	if err != nil || !refresh.Disabled || len(refresh.Methods) != 1 || refresh.Methods[0] != bearerMethod {
		t.Fatalf("restored refresh policy = %+v (err %v), want a disabled bearer pair", refresh, err)
	}
	if err := restored.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 12); !errors.Is(err, impl.ErrAssertionReused) {
		t.Fatalf("restored accepted identifier = %v, want ErrAssertionReused", err)
	}
	if err := restored.Validate("sp-a", "login", "a-2", []impl.ConfirmationMethod{conf}, testRecipient, 13); err == nil {
		t.Fatal("restored policy accepted a second assertion past the record budget")
	}
	if err := restored.Validate("sp-a", "refresh", "r-1", []impl.ConfirmationMethod{{Method: bearerMethod, Recipient: testRecipient, NotOnOrAfter: 100}}, testRecipient, 14); !errors.Is(err, impl.ErrPolicyDisabled) {
		t.Fatalf("Validate on the restored disabled pair = %v, want ErrPolicyDisabled", err)
	}

	conflicted := impl.NewSamlConfirmationMethodPolicy(0)
	if err := conflicted.Restore(data); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of a snapshot holding records into a zero-budget policy = %v, want ErrInvalidSnapshot", err)
	}
	if _, err := conflicted.GetPolicy("sp-a", "login"); !errors.Is(err, impl.ErrPolicyUnknown) {
		t.Fatalf("policy after a contradictory Restore = %v, want ErrPolicyUnknown", err)
	}
}

func TestConcurrentValidationAcceptsExactlyOne(t *testing.T) {
	p := impl.NewSamlConfirmationMethodPolicy(4)
	mustRegister(t, p, "sp-a", "login", []string{holderMethod})
	conf := holderConfirmation(testRecipient, 100)

	const workers = 8
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- p.Validate("sp-a", "login", "a-1", []impl.ConfirmationMethod{conf}, testRecipient, 10)
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	accepted := 0
	reused := 0
	for err := range results {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, impl.ErrAssertionReused):
			reused++
		default:
			t.Fatalf("concurrent Validate returned an unexpected error: %v", err)
		}
	}
	if accepted != 1 {
		t.Fatalf("concurrent validation accepted %d times, want exactly 1", accepted)
	}
	if reused != workers-1 {
		t.Fatalf("concurrent validation reported %d reused assertions, want %d", reused, workers-1)
	}
	if stats := p.Stats(); stats.Accepted != 1 {
		t.Fatalf("Stats after concurrent validation = %+v, want one record", stats)
	}
}
