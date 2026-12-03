package task

import (
	"errors"
	"runtime"
	"strconv"
	"sync"
	"testing"

	impl "gsb/batch57-go-safety-net-19"
)

const (
	oldTarget = "sip:alice@edge1.example.net"
)

func newPolicy(t *testing.T) *impl.SipTargetRefreshPolicy {
	t.Helper()
	p := impl.NewSipTargetRefreshPolicy()
	if p == nil {
		t.Fatal("NewSipTargetRefreshPolicy returned nil")
	}
	return p
}

func mustEstablish(t *testing.T, p *impl.SipTargetRefreshPolicy, dialogID, contact string, cseq int64) {
	t.Helper()
	if err := p.Refresh(dialogID, impl.MethodInvite, contact, cseq); err != nil {
		t.Fatalf("Refresh(%q, INVITE, %q, %d) failed: %v", dialogID, contact, cseq, err)
	}
}

func mustConfirm(t *testing.T, p *impl.SipTargetRefreshPolicy, dialogID, target string) {
	t.Helper()
	if err := p.Confirm(dialogID, target); err != nil {
		t.Fatalf("Confirm(%q, %q) failed: %v", dialogID, target, err)
	}
}

func mustTarget(t *testing.T, p *impl.SipTargetRefreshPolicy, dialogID string) string {
	t.Helper()
	target, err := p.Target(dialogID)
	if err != nil {
		t.Fatalf("Target(%q) failed: %v", dialogID, err)
	}
	return target
}

func TestCanRefreshOnlyInviteAndUpdate(t *testing.T) {
	p := newPolicy(t)
	if !p.CanRefresh(impl.MethodInvite) {
		t.Fatal("CanRefresh(INVITE) = false, want true")
	}
	if !p.CanRefresh(impl.MethodUpdate) {
		t.Fatal("CanRefresh(UPDATE) = false, want true")
	}
	for _, method := range []string{"OPTIONS", "MESSAGE", "REGISTER", "CANCEL", ""} {
		if p.CanRefresh(method) {
			t.Fatalf("CanRefresh(%q) = true, want false", method)
		}
	}
}

func TestEstablishingInviteCreatesEarlyDialog(t *testing.T) {
	p := newPolicy(t)
	if err := p.Refresh("dlg-1", impl.MethodInvite, oldTarget, 4); err != nil {
		t.Fatalf("the establishing INVITE failed: %v", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != oldTarget {
		t.Fatalf("Target after the establishing INVITE = %q, want %q", target, oldTarget)
	}

	stats := p.Stats()
	if stats.Dialogs != 1 || stats.Early != 1 || stats.Confirmed != 0 || stats.Terminated != 0 {
		t.Fatalf("Stats after the establishing INVITE = %+v, want one early dialog", stats)
	}
	if stats.Refreshes != 1 || stats.Rejections != 0 || stats.Records != 1 {
		t.Fatalf("audit counters after the establishing INVITE = %+v, want one refresh record", stats)
	}

	records, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History failed: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("History after the establishing INVITE = %d records, want 1", len(records))
	}
	first := records[0]
	if first.Kind != impl.AuditRefresh || first.Method != impl.MethodInvite || first.CSeq != 4 || first.Contact != oldTarget {
		t.Fatalf("first audit record = %+v, want an accepted INVITE at cseq 4 for %q", first, oldTarget)
	}
}

func TestEarlyDialogRefusesRefresh(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)

	next := "sip:alice@edge2.example.net"
	if err := p.Refresh("dlg-1", impl.MethodInvite, next, 5); !errors.Is(err, impl.ErrEarlyDialog) {
		t.Fatalf("refresh of an early dialog error = %v, want ErrEarlyDialog", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != oldTarget {
		t.Fatalf("Target after the refused early refresh = %q, want the untouched %q", target, oldTarget)
	}

	stats := p.Stats()
	if stats.Early != 1 || stats.Confirmed != 0 || stats.Refreshes != 1 || stats.Rejections != 1 || stats.Records != 2 {
		t.Fatalf("Stats after the refused early refresh = %+v, want one early dialog and one rejection", stats)
	}
	records, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("History after the refused early refresh = %d records, want 2", len(records))
	}
	second := records[1]
	if second.Kind != impl.AuditRejected || second.Method != impl.MethodInvite || second.CSeq != 5 || second.Contact != next {
		t.Fatalf("second audit record = %+v, want a rejected INVITE at cseq 5 for %q", second, next)
	}
}

func TestConfirmMovesEarlyDialogToConfirmed(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	confirmedTarget := "sip:alice@edge1b.example.net"
	mustConfirm(t, p, "dlg-1", confirmedTarget)

	if target := mustTarget(t, p, "dlg-1"); target != confirmedTarget {
		t.Fatalf("Target after Confirm = %q, want %q", target, confirmedTarget)
	}
	hop, err := p.NextHop("dlg-1")
	if err != nil {
		t.Fatalf("NextHop after Confirm failed: %v", err)
	}
	if hop != confirmedTarget {
		t.Fatalf("NextHop after Confirm = %q, want the confirmed target %q", hop, confirmedTarget)
	}
	routes, err := p.RouteSet("dlg-1")
	if err != nil {
		t.Fatalf("RouteSet after Confirm failed: %v", err)
	}
	if len(routes) != 0 {
		t.Fatalf("RouteSet after Confirm = %v, want no routes", routes)
	}

	stats := p.Stats()
	if stats.Dialogs != 1 || stats.Confirmed != 1 || stats.Early != 0 || stats.Refreshes != 1 {
		t.Fatalf("Stats after Confirm = %+v, want one confirmed dialog and one accepted establishment", stats)
	}

	if err := p.Confirm("dlg-1", "sip:mallory@elsewhere.example.net"); err != nil {
		t.Fatalf("a repeated Confirm of an already confirmed dialog failed: %v", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != confirmedTarget {
		t.Fatalf("Target after a repeated Confirm = %q, want the unchanged %q", target, confirmedTarget)
	}
}

func TestConfirmUnknownDialogRefused(t *testing.T) {
	p := newPolicy(t)
	if err := p.Confirm("dlg-missing", "sip:alice@edge1.example.net"); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("Confirm on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	stats := p.Stats()
	if stats.Dialogs != 0 || stats.Early != 0 || stats.Confirmed != 0 {
		t.Fatalf("Stats after a refused Confirm = %+v, want no dialogs", stats)
	}
}

func TestInviteRefreshReplacesTarget(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	next := "sip:alice@edge2.example.net"
	if err := p.Refresh("dlg-1", impl.MethodInvite, next, 5); err != nil {
		t.Fatalf("refresh of a confirmed dialog failed: %v", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != next {
		t.Fatalf("Target after the accepted refresh = %q, want %q", target, next)
	}

	stats := p.Stats()
	if stats.Refreshes != 2 || stats.Rejections != 0 || stats.Records != 2 {
		t.Fatalf("Stats after the accepted refresh = %+v, want two accepted refreshes", stats)
	}
	records, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("History after the accepted refresh = %d records, want 2", len(records))
	}
	last := records[1]
	if last.Kind != impl.AuditRefresh || last.Method != impl.MethodInvite || last.CSeq != 5 || last.Contact != next {
		t.Fatalf("last audit record = %+v, want an accepted INVITE at cseq 5 for %q", last, next)
	}
}

func TestUpdateRefreshAlsoReplacesTarget(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	second := "sip:alice@edge2.example.net"
	if err := p.Refresh("dlg-1", impl.MethodUpdate, second, 5); err != nil {
		t.Fatalf("UPDATE refresh failed: %v", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != second {
		t.Fatalf("Target after the UPDATE refresh = %q, want %q", target, second)
	}

	third := "sip:alice@edge3.example.net"
	if err := p.Refresh("dlg-1", impl.MethodUpdate, third, 6); err != nil {
		t.Fatalf("second UPDATE refresh failed: %v", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != third {
		t.Fatalf("Target after the second UPDATE refresh = %q, want %q", target, third)
	}
	if stats := p.Stats(); stats.Refreshes != 3 || stats.Rejections != 0 {
		t.Fatalf("Stats after two UPDATE refreshes = %+v, want three accepted refreshes", stats)
	}
}

func TestEmptyContactKeepsPreviousTarget(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	contacts := []string{"", "   ", "\t\n"}
	for i, contact := range contacts {
		cseq := int64(5 + i)
		if err := p.Refresh("dlg-1", impl.MethodInvite, contact, cseq); !errors.Is(err, impl.ErrEmptyContact) {
			t.Fatalf("Refresh with contact %q error = %v, want ErrEmptyContact", contact, err)
		}
		if target := mustTarget(t, p, "dlg-1"); target != oldTarget {
			t.Fatalf("Target after the refused contact %q = %q, want %q", contact, target, oldTarget)
		}
	}

	stats := p.Stats()
	if stats.Refreshes != 1 || stats.Rejections != len(contacts) || stats.Records != 1+len(contacts) {
		t.Fatalf("Stats after the blank contacts = %+v, want one refresh and %d rejections", stats, len(contacts))
	}
	records, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History failed: %v", err)
	}
	if len(records) != 1+len(contacts) {
		t.Fatalf("History after the blank contacts = %d records, want %d", len(records), 1+len(contacts))
	}
	last := records[len(records)-1]
	if last.Kind != impl.AuditRejected || last.Contact != "\t\n" || last.CSeq != 7 {
		t.Fatalf("last audit record = %+v, want a rejected record for the whitespace contact at cseq 7", last)
	}
}

func TestCSeqMustStrictlyAdvance(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	next := "sip:alice@edge2.example.net"
	for _, cseq := range []int64{4, 3} {
		if err := p.Refresh("dlg-1", impl.MethodInvite, next, cseq); !errors.Is(err, impl.ErrCSeqNotAdvanced) {
			t.Fatalf("Refresh at cseq %d error = %v, want ErrCSeqNotAdvanced", cseq, err)
		}
		if target := mustTarget(t, p, "dlg-1"); target != oldTarget {
			t.Fatalf("Target after the refused cseq %d = %q, want %q", cseq, target, oldTarget)
		}
	}

	if err := p.Refresh("dlg-1", impl.MethodInvite, next, 5); err != nil {
		t.Fatalf("Refresh at cseq 5 failed: %v", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != next {
		t.Fatalf("Target after the accepted cseq 5 = %q, want %q", target, next)
	}
	if err := p.Refresh("dlg-1", impl.MethodInvite, "sip:alice@edge3.example.net", 5); !errors.Is(err, impl.ErrCSeqNotAdvanced) {
		t.Fatalf("Refresh repeating cseq 5 error = %v, want ErrCSeqNotAdvanced", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != next {
		t.Fatalf("Target after the repeated cseq = %q, want the unchanged %q", target, next)
	}

	stats := p.Stats()
	if stats.Refreshes != 2 || stats.Rejections != 3 || stats.Records != 5 {
		t.Fatalf("Stats after the cseq checks = %+v, want two refreshes and three rejections", stats)
	}
}

func TestNonWhitelistedMethodCannotRefresh(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	next := "sip:alice@edge2.example.net"
	if err := p.Refresh("dlg-1", "OPTIONS", next, 9); !errors.Is(err, impl.ErrNotTargetRefresh) {
		t.Fatalf("refresh with OPTIONS error = %v, want ErrNotTargetRefresh", err)
	}
	if target := mustTarget(t, p, "dlg-1"); target != oldTarget {
		t.Fatalf("Target after the OPTIONS request = %q, want %q", target, oldTarget)
	}

	stats := p.Stats()
	if stats.Refreshes != 1 || stats.Rejections != 1 {
		t.Fatalf("Stats after the OPTIONS request = %+v, want one refresh and one rejection", stats)
	}
	records, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History failed: %v", err)
	}
	last := records[len(records)-1]
	if last.Kind != impl.AuditRejected || last.Method != "OPTIONS" || last.CSeq != 9 || last.Contact != next {
		t.Fatalf("last audit record = %+v, want a rejected OPTIONS record at cseq 9", last)
	}
}

func TestTerminatedDialogRefusesRefreshAndQueries(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	if err := p.Terminate("dlg-1"); err != nil {
		t.Fatalf("Terminate failed: %v", err)
	}
	if err := p.Refresh("dlg-1", impl.MethodInvite, "sip:alice@edge2.example.net", 5); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("refresh of a terminated dialog error = %v, want ErrDialogTerminated", err)
	}
	if _, err := p.Target("dlg-1"); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("Target on a terminated dialog error = %v, want ErrDialogTerminated", err)
	}
	if _, err := p.NextHop("dlg-1"); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("NextHop on a terminated dialog error = %v, want ErrDialogTerminated", err)
	}
	if _, err := p.RouteSet("dlg-1"); !errors.Is(err, impl.ErrDialogTerminated) {
		t.Fatalf("RouteSet on a terminated dialog error = %v, want ErrDialogTerminated", err)
	}

	records, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History on a terminated dialog failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("History after Terminate = %d records, want 2", len(records))
	}
	last := records[len(records)-1]
	if last.Kind != impl.AuditTerminated {
		t.Fatalf("last audit record kind = %q, want %q", last.Kind, impl.AuditTerminated)
	}

	stats := p.Stats()
	if stats.Dialogs != 1 || stats.Terminated != 1 || stats.Confirmed != 0 || stats.Refreshes != 1 || stats.Records != 2 {
		t.Fatalf("Stats after Terminate = %+v, want one terminated dialog and two records", stats)
	}

	if err := p.Terminate("dlg-1"); err != nil {
		t.Fatalf("a repeated Terminate failed: %v", err)
	}
	again, err := p.History("dlg-1")
	if err != nil {
		t.Fatalf("History after the repeated Terminate failed: %v", err)
	}
	if len(again) != 2 {
		t.Fatalf("History after the repeated Terminate = %d records, want the unchanged 2", len(again))
	}
}

func TestUnknownDialogRefusesQueriesAndUpdate(t *testing.T) {
	p := newPolicy(t)
	if _, err := p.Target("dlg-missing"); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("Target on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	if _, err := p.NextHop("dlg-missing"); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("NextHop on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	if _, err := p.RouteSet("dlg-missing"); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("RouteSet on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	if _, err := p.History("dlg-missing"); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("History on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	if err := p.Refresh("dlg-missing", impl.MethodUpdate, "sip:alice@edge1.example.net", 1); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("UPDATE refresh on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	if err := p.Terminate("dlg-missing"); !errors.Is(err, impl.ErrDialogNotFound) {
		t.Fatalf("Terminate on an unknown dialog error = %v, want ErrDialogNotFound", err)
	}
	if stats := p.Stats(); stats.Dialogs != 0 || stats.Early != 0 || stats.Confirmed != 0 || stats.Terminated != 0 {
		t.Fatalf("Stats after the refused requests = %+v, want no dialogs", stats)
	}
}

func TestRouteSetStaysEmptyAndIsACopy(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	routes, err := p.RouteSet("dlg-1")
	if err != nil {
		t.Fatalf("RouteSet failed: %v", err)
	}
	if len(routes) != 0 {
		t.Fatalf("RouteSet after Confirm = %v, want no routes", routes)
	}
	routes = append(routes, "sip:proxy.example.net")
	again, err := p.RouteSet("dlg-1")
	if err != nil {
		t.Fatalf("RouteSet after mutating the returned slice failed: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("RouteSet after mutating the returned slice = %v, want no routes", again)
	}

	if err := p.Refresh("dlg-1", impl.MethodInvite, "   ", 5); !errors.Is(err, impl.ErrEmptyContact) {
		t.Fatalf("refresh with a blank contact error = %v, want ErrEmptyContact", err)
	}
	third, err := p.RouteSet("dlg-1")
	if err != nil {
		t.Fatalf("RouteSet after the refused refresh failed: %v", err)
	}
	if len(third) != 0 {
		t.Fatalf("RouteSet after the refused refresh = %v, want no routes", third)
	}
}

func TestConcurrentRefreshKeepsWholeTarget(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-1", oldTarget, 4)
	mustConfirm(t, p, "dlg-1", oldTarget)

	type attempt struct {
		contact string
		err     error
	}
	type observed struct {
		target string
		err    error
	}

	const attempts = 8
	const readers = 4
	const readsPerReader = 64

	contacts := make([]string, attempts)
	allowed := map[string]bool{oldTarget: true}
	for i := 0; i < attempts; i++ {
		contact := "sip:alice@edge-" + strconv.Itoa(i) + ".example.net"
		contacts[i] = contact
		allowed[contact] = true
	}

	start := make(chan struct{})
	results := make(chan attempt, attempts)
	var writers sync.WaitGroup
	for i := 0; i < attempts; i++ {
		contact := contacts[i]
		writers.Add(1)
		go func() {
			defer writers.Done()
			<-start
			results <- attempt{contact: contact, err: p.Refresh("dlg-1", impl.MethodInvite, contact, 5)}
		}()
	}

	observations := make(chan observed, readers*readsPerReader)
	var readersWG sync.WaitGroup
	for i := 0; i < readers; i++ {
		readersWG.Add(1)
		go func() {
			defer readersWG.Done()
			<-start
			for j := 0; j < readsPerReader; j++ {
				target, err := p.Target("dlg-1")
				observations <- observed{target: target, err: err}
				runtime.Gosched()
			}
		}()
	}

	close(start)
	writers.Wait()
	readersWG.Wait()
	close(results)
	close(observations)

	accepted := 0
	winner := ""
	for result := range results {
		if result.err == nil {
			accepted++
			winner = result.contact
			continue
		}
		if !errors.Is(result.err, impl.ErrCSeqNotAdvanced) {
			t.Fatalf("concurrent Refresh(%q) error = %v, want nil or ErrCSeqNotAdvanced", result.contact, result.err)
		}
	}
	if accepted != 1 {
		t.Fatalf("concurrent refreshes accepted %d, want exactly 1", accepted)
	}
	if winner == "" {
		t.Fatal("the accepted refresh did not report its contact")
	}
	if target := mustTarget(t, p, "dlg-1"); target != winner {
		t.Fatalf("Target after the concurrent refreshes = %q, want the accepted %q", target, winner)
	}

	for obs := range observations {
		if obs.err != nil {
			t.Fatalf("concurrent Target failed: %v", obs.err)
		}
		if !allowed[obs.target] {
			t.Fatalf("concurrent Target observed an unaccepted value %q", obs.target)
		}
	}

	stats := p.Stats()
	if stats.Refreshes != 2 || stats.Rejections != attempts-1 || stats.Records != attempts+1 {
		t.Fatalf("Stats after the concurrent refreshes = %+v, want one accepted and %d refused refreshes", stats, attempts-1)
	}
}

func TestSnapshotRestoreKeepsEarlyAndConfirmedState(t *testing.T) {
	p := newPolicy(t)
	mustEstablish(t, p, "dlg-early", oldTarget, 4)
	confirmedTarget := "sip:alice@edge2.example.net"
	mustEstablish(t, p, "dlg-confirmed", confirmedTarget, 4)
	mustConfirm(t, p, "dlg-confirmed", confirmedTarget)

	data, err := p.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Snapshot returned an empty payload")
	}

	restored := newPolicy(t)
	if err := restored.Restore(data); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}

	if err := restored.Refresh("dlg-early", impl.MethodInvite, "sip:alice@edge9.example.net", 5); !errors.Is(err, impl.ErrEarlyDialog) {
		t.Fatalf("refresh of the restored early dialog error = %v, want ErrEarlyDialog", err)
	}
	if target := mustTarget(t, restored, "dlg-early"); target != oldTarget {
		t.Fatalf("Target of the restored early dialog = %q, want %q", target, oldTarget)
	}

	nextTarget := "sip:alice@edge3.example.net"
	if err := restored.Refresh("dlg-confirmed", impl.MethodInvite, nextTarget, 4); !errors.Is(err, impl.ErrCSeqNotAdvanced) {
		t.Fatalf("refresh at the restored cseq error = %v, want ErrCSeqNotAdvanced", err)
	}
	if err := restored.Refresh("dlg-confirmed", impl.MethodInvite, nextTarget, 5); err != nil {
		t.Fatalf("refresh after the restored cseq failed: %v", err)
	}
	if target := mustTarget(t, restored, "dlg-confirmed"); target != nextTarget {
		t.Fatalf("Target of the restored confirmed dialog = %q, want %q", target, nextTarget)
	}

	records, err := restored.History("dlg-confirmed")
	if err != nil {
		t.Fatalf("History of the restored dialog failed: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("History of the restored dialog = %d records, want 3", len(records))
	}
	if last := records[len(records)-1]; last.Kind != impl.AuditRefresh || last.CSeq != 5 {
		t.Fatalf("last restored audit record = %+v, want an accepted refresh at cseq 5", last)
	}

	if err := restored.Restore([]byte("{not-json")); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of malformed data error = %v, want ErrInvalidSnapshot", err)
	}
	if err := restored.Restore(data[:len(data)/2]); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of truncated data error = %v, want ErrInvalidSnapshot", err)
	}
	if err := restored.Restore(nil); !errors.Is(err, impl.ErrInvalidSnapshot) {
		t.Fatalf("Restore of empty data error = %v, want ErrInvalidSnapshot", err)
	}
	if target := mustTarget(t, restored, "dlg-confirmed"); target != nextTarget {
		t.Fatalf("Target after the refused restores = %q, want the unchanged %q", target, nextTarget)
	}
	if err := restored.Refresh("dlg-early", impl.MethodInvite, "sip:alice@edge9.example.net", 6); !errors.Is(err, impl.ErrEarlyDialog) {
		t.Fatalf("refresh of the early dialog after the refused restores error = %v, want ErrEarlyDialog", err)
	}
}
