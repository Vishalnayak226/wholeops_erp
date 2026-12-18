package engines

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
	"wholeops_erp/db"
)

// 578.13: one business outcome after a failover. Each case stops a worker at
// the worst moment - its lease gone, the mail server silent, two servers on
// one tick - and counts what came out.

// A worker whose lease ran out, and whose job another worker now has, can
// neither finish it, report on it nor start it.
func TestJobWorkerThatLostItsLeaseWritesNothing(t *testing.T) {
	schema := replica4711Setup(t)
	id := replica4711Enqueue(t, schema, 1, "lease")[0]
	claim := func() Job {
		t.Helper()
		jobs, err := claimJobs(schema, 5)
		if err != nil || len(jobs) != 1 {
			t.Fatalf("claim: %d jobs, %v", len(jobs), err)
		}
		return jobs[0]
	}
	old := claim()
	if !renewJobLease(schema, old) {
		t.Fatal("the claim that holds the job may start it")
	}

	// The old worker runs the job while its lease runs out.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	watching := make(chan struct{})
	go watchJobCancellation(ctx, schema, old, cancel, watching)
	if _, err := db.DB.Exec(`UPDATE `+schema+`.async_jobs SET leased_until = CURRENT_TIMESTAMP - INTERVAL '1 second' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	now := claim()
	select {
	case <-watching:
	case <-time.After(4 * time.Second):
		t.Fatal("the old worker is still running 4 s after its job went to another")
	}
	if renewJobLease(schema, old) {
		t.Fatal("a job waiting in an old batch must not start once another worker has it")
	}
	key := runningJobKey{schema: schema, id: id}
	runningJobs.Lock()
	runningJobs.byKey[key] = runningJob{cancel: cancel, lease: old.lease}
	runningJobs.Unlock()
	err := ReportJobProgress(schema, id, 5, 10)
	runningJobs.Lock()
	delete(runningJobs.byKey, key)
	runningJobs.Unlock()
	if err != ErrJobLeaseLost {
		t.Fatalf("progress from the old worker: %v, want ErrJobLeaseLost", err)
	}
	state := func() string {
		var status, result string
		var attempts, done int
		if err := db.DB.QueryRow(`SELECT status, attempts, progress_done, COALESCE(result->>'by', '') FROM `+schema+`.async_jobs WHERE id = $1`, id).
			Scan(&status, &attempts, &done, &result); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%s %d %d %s", status, attempts, done, result)
	}
	for _, end := range []error{nil, fmt.Errorf("failed"), ErrJobYield, JobStopError{fmt.Errorf("stop")}} {
		finishJob(schema, old, map[string]interface{}{"by": "old"}, end)
		if got := state(); got != "Leased 0 0 " {
			t.Fatalf("the old worker ended the job (%v): %q", end, got)
		}
	}
	finishJob(schema, now, map[string]interface{}{"by": "new"}, nil)
	finishJob(schema, old, map[string]interface{}{"by": "old"}, nil)
	if got := state(); got != "Succeeded 0 0 new" {
		t.Fatalf("outcome %q, want the new worker's", got)
	}
}

// failoverMailServer takes each message and then answers as told:
// "ok", "refuse", "silent" (drops the line with no answer) or "no goodbye"
// (takes it, then drops the line before QUIT is answered).
type failoverMailServer struct {
	sync.Mutex
	answer string
	got    map[string]int // subject -> times taken in whole
}

func startFailoverMailServer(t *testing.T) *failoverMailServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("SMTP_PORT", port)
	t.Setenv("SMTP_USER", "")
	t.Setenv("ERP_ENABLE_EXTERNAL_SIDE_EFFECTS", "1")
	s := &failoverMailServer{answer: "ok", got: map[string]int{}}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

func (s *failoverMailServer) serve(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	fmt.Fprint(c, "220 test\r\n")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
		case strings.HasPrefix(cmd, "DATA"):
			fmt.Fprint(c, "354 go\r\n")
			subject := ""
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if strings.HasPrefix(l, "Subject: ") {
					subject = strings.TrimSpace(l[9:])
				}
				if l == ".\r\n" {
					break
				}
			}
			s.Lock()
			s.got[subject]++
			answer := s.answer
			s.Unlock()
			switch answer {
			case "silent":
				return
			case "refuse":
				fmt.Fprint(c, "550 no\r\n")
			case "no goodbye":
				fmt.Fprint(c, "250 taken\r\n")
				return
			default:
				fmt.Fprint(c, "250 taken\r\n")
			}
		case strings.HasPrefix(cmd, "QUIT"):
			fmt.Fprint(c, "221 bye\r\n")
			return
		default:
			fmt.Fprint(c, "250 ok\r\n")
		}
	}
}

func (s *failoverMailServer) set(answer string) { s.Lock(); s.answer = answer; s.Unlock() }
func (s *failoverMailServer) times(subject string) int {
	s.Lock()
	defer s.Unlock()
	return s.got[subject]
}

// An email event is sent once whatever is lost on the way: the goodbye, the
// answer, the server itself, or the lead while another server has the same list.
func TestOutboxEmailGoesOutOnceAcrossAFailover(t *testing.T) {
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	mail := startFailoverMailServer(t)
	if ok, why := OutsideCallsAllowedForTenant("default"); !ok {
		t.Skipf("outside calls are off for the default client: %s", why)
	}
	run := fmt.Sprintf("t578-%x", time.Now().UnixNano())
	var ids []string
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = db.DB.Exec(`DELETE FROM `+schema+`.integration_event_log WHERE event_id = $1`, id)
			_, _ = db.DB.Exec(`DELETE FROM `+schema+`.integration_event_outbox WHERE id = $1`, id)
		}
	})
	// Dated first, so a tick takes these before anything another test left.
	add := func(event, subject, status string, claimedAgo string) string {
		t.Helper()
		var id string
		if err := db.DB.QueryRow(`INSERT INTO `+schema+`.integration_event_outbox (event_name, payload, status, created_at, claimed_at)
			VALUES ($1, jsonb_build_object('to', 'a@example.test', 'subject', $2::text, 'body', 'x'), $3, '2001-01-01', CURRENT_TIMESTAMP - $4::interval) RETURNING id`,
			event, subject, status, claimedAgo).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		return id
	}
	status := func(id string) string {
		t.Helper()
		var s, logged string
		if err := db.DB.QueryRow(`SELECT o.status, COALESCE((SELECT string_agg(l.status, ',' ORDER BY l.created_at) FROM `+schema+`.integration_event_log l WHERE l.event_id = o.id), '')
			FROM `+schema+`.integration_event_outbox o WHERE o.id = $1`, id).Scan(&s, &logged); err != nil {
			t.Fatal(err)
		}
		return s + " / " + logged
	}
	expect := func(what, id, want, subject string, sent int) {
		t.Helper()
		if got := status(id); got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
		if got := mail.times(subject); got != sent {
			t.Errorf("%s: the mail server took it %d times, want %d", what, got, sent)
		}
	}

	mail.set("no goodbye")
	a := add("email.send", run+"-goodbye", "Pending", "0")
	processOutbox(schema)
	processOutbox(schema)
	expect("taken, goodbye lost", a, "Dispatched / Sent", run+"-goodbye", 1)

	mail.set("silent")
	b := add("email.send", run+"-silent", "Pending", "0")
	processOutbox(schema)
	processOutbox(schema)
	expect("taken, answer lost", b, "Unconfirmed / Unconfirmed", run+"-silent", 1)

	mail.set("refuse")
	c := add("email.send", run+"-refused", "Pending", "0")
	processOutbox(schema)
	mail.set("ok")
	processOutbox(schema)
	expect("refused, then taken", c, "Dispatched / Failed,Sent", run+"-refused", 2)

	// The server stopped after it claimed these.
	d := add("email.send", run+"-stopped", "Sending", "20 minutes")
	e := add("t578.other", run+"-other", "Sending", "20 minutes")
	f := add("email.send", run+"-busy", "Sending", "1 minute")
	processOutbox(schema)
	processOutbox(schema)
	expect("server stopped while sending", d, "Unconfirmed / Unconfirmed", run+"-stopped", 0)
	expect("an event that only queues deliveries", e, "Dispatched / Failed,Success", run+"-other", 0)
	expect("another server is sending it now", f, "Sending / ", run+"-busy", 0)
	if err := RetryIntegrationEvent("default", f); err == nil {
		t.Error("Retry must refuse an event that is being sent now")
	}

	// A person checked with the recipient and sends the held one again.
	if err := RetryIntegrationEvent("default", b); err != nil {
		t.Fatal(err)
	}
	processOutbox(schema)
	expect("held, then sent again by a person", b, "Dispatched / Unconfirmed,Sent", run+"-silent", 2)

	// Two servers both lead for a moment, with the same list.
	var many []string
	for i := 0; i < 6; i++ {
		many = append(many, add("email.send", fmt.Sprintf("%s-both-%d", run, i), "Pending", "0"))
	}
	together(4, func(int) { processOutbox(schema) })
	processOutbox(schema)
	for i, id := range many {
		expect("two leaders", id, "Dispatched / Sent", fmt.Sprintf("%s-both-%d", run, i), 1)
	}
}

// together runs f n times at the same moment, as n servers would.
func together(n int, f func(i int)) {
	var ready, done sync.WaitGroup
	ready.Add(1)
	for i := 0; i < n; i++ {
		done.Add(1)
		go func(i int) {
			defer done.Done()
			ready.Wait()
			f(i)
		}(i)
	}
	ready.Done()
	done.Wait()
}

// Two servers on one tick make a recurring journal's voucher once and expire
// a customer's points once.
func TestScheduledMoneySweepsTwoServersOnce(t *testing.T) {
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	stamp := fmt.Sprintf("%x", time.Now().UnixNano())
	tag, customer := "TEST-578 rent "+stamp, "TEST578-"+stamp
	t.Cleanup(func() {
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.documents WHERE doctype = 'JournalVoucher' AND data->>'narration' = $1`, tag)
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.loyalty_point_ledger WHERE customer_id = $1`, customer)
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.gl_postings WHERE document_id LIKE $1`, customer+":%")
	})
	due := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	template, err := CreateRecurringJournalTemplate("default", tag, "Monthly", due,
		[]JournalVoucherLine{{AccountCode: "5100", Debit: 100}, {AccountCode: "1100", Credit: 100}}, "system", JournalVoucherOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB.Exec(`INSERT INTO `+schema+`.loyalty_point_ledger (customer_id, transaction_type, points, expires_at)
		VALUES ($1, 'Earn', 70, CURRENT_TIMESTAMP - INTERVAL '1 day'), ($1, 'Earn', 30, CURRENT_TIMESTAMP + INTERVAL '30 days')`, customer); err != nil {
		t.Fatal(err)
	}

	together(5, func(int) {
		runRecurringJournalsForSchema(schema)
		sweepLoyaltyExpiryForSchema(schema)
	})

	var vouchers int
	var next string
	if err := db.DB.QueryRow(`SELECT (SELECT COUNT(*) FROM `+schema+`.documents WHERE doctype = 'JournalVoucher' AND status = 'Draft' AND data->>'narration' = $1),
		data->>'next_run_date' FROM `+schema+`.documents WHERE id = $2`, tag, template).Scan(&vouchers, &next); err != nil {
		t.Fatal(err)
	}
	if want, _ := advanceRecurringDate(due, "Monthly"); vouchers != 1 || next != want {
		t.Errorf("recurring journal: %d vouchers and next run %s, want 1 and %s", vouchers, next, want)
	}
	var burns, balance int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FILTER (WHERE transaction_type = 'Burn'), SUM(CASE WHEN transaction_type = 'Earn' THEN points ELSE -points END)
		FROM `+schema+`.loyalty_point_ledger WHERE customer_id = $1`, customer).Scan(&burns, &balance); err != nil {
		t.Fatal(err)
	}
	if burns != 1 || balance != 30 {
		t.Errorf("points expiry: %d burns leave %d points, want 1 and 30", burns, balance)
	}
}
