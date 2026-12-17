package engines

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"

	"wholeops_erp/db"

	"golang.org/x/crypto/ssh"
)

// 556.13 and 556.17: a saved SFTP password is sealed, never shown and never
// goes to another server; a channel gets the items that are ready, once. The
// protocol itself is tested in internal/sftp.

// sshDoor answers as an SSH server with one user and no SFTP behind it.
type sshDoor struct {
	addr   string
	logins atomic.Int32
}

func openSSHDoor(t *testing.T, password string) *sshDoor {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	d := &sshDoor{}
	cfg := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		d.logins.Add(1)
		if string(p) != password {
			return nil, errors.New("no")
		}
		return nil, nil
	}}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	d.addr = ln.Addr().String()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				sc, chans, reqs, err := ssh.NewServerConn(conn, cfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go ssh.DiscardRequests(reqs)
				for c := range chans {
					_ = c.Reject(ssh.Prohibited, "no sessions")
				}
			}()
		}
	}()
	return d
}

func (d *sshDoor) port(t *testing.T) int {
	_, p, err := net.SplitHostPort(d.addr)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := json.Unmarshal([]byte(p), &n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestWorkflowSFTPKeepsItsLoginToItself(t *testing.T) {
	w := wfSetup(t)
	flow := Workflow{Name: "Stock to partner", Doctype: "SalesOrder", When: WhenAdded, Do: DoSFTP, Host: "sftp.example.com", User: "erp", Folder: "/in", File: FileList, Columns: []string{"id"}, Password: "hunter-two", Status: "Inactive"}

	for name, c := range map[string]struct {
		change func(*Workflow)
		part   string
	}{
		"no server":         {func(f *Workflow) { f.Host = "" }, "host"},
		"an address":        {func(f *Workflow) { f.Host = "sftp://a@b/c" }, "host"},
		"a port too high":   {func(f *Workflow) { f.Port = 70000 }, "port"},
		"no user":           {func(f *Workflow) { f.User = " " }, "user"},
		"one for each":      {func(f *Workflow) { f.Each = true }, "each"},
		"no file":           {func(f *Workflow) { f.File = "" }, "file"},
		"nothing to log in": {func(f *Workflow) { f.Password = "" }, "password"},
	} {
		f := flow
		f.Status = "Active"
		c.change(&f)
		var p *RuleProblem
		if _, err := SaveWorkflow(w.tenant, "owner", "Super Admin", f); !errors.As(err, &p) || p.Part != c.part {
			t.Errorf("%s: %v, want a problem with %q", name, err, c.part)
		}
	}

	saved, err := SaveWorkflow(w.tenant, "owner", "Super Admin", flow) // off, so the server is not tried
	if err != nil {
		t.Fatal(err)
	}
	row := w.count(`SELECT count(*) FROM $S.documents WHERE doctype = 'Workflow' AND data::text LIKE '%hunter-two%'`)
	if saved.Login != "" || saved.Password != "" || !saved.HasLogin || row != 0 {
		t.Errorf("the password is readable: %+v, %d rows", saved, row)
	}
	login := w.field(saved.Code, "login")
	if s, err := (Workflow{Login: login}).server(); err != nil || s.Password != "hunter-two" {
		t.Errorf("the sealed login opens as %+v %v", s, err)
	}
	list, _ := ListWorkflows(w.tenant)
	if out, _ := json.Marshal(list); strings.Contains(string(out), login) || !strings.Contains(string(out), `"has_login":true`) {
		t.Errorf("the list shows the login: %s", out)
	}
	if hidden, err := HiddenFieldsForRole(w.tenant, "Super Admin", WorkflowDoctype); err != nil || !strings.Contains(strings.Join(hidden, ","), "login") {
		t.Errorf("the record page shows the login: %v %v", hidden, err)
	}

	// Saved again without the password: kept for the same server, not for another.
	again := *saved
	again.Name = "Stock to partner, daily"
	if _, err := SaveWorkflow(w.tenant, "owner", "Super Admin", again); err != nil || w.field(saved.Code, "login") != login {
		t.Errorf("a save without the password lost it: %v", err)
	}
	again.Login, again.HostKey = login, "SHA256:mine" // a caller cannot bring its own
	again.Host = "sftp.elsewhere.example"
	if _, err := SaveWorkflow(w.tenant, "owner", "Super Admin", again); err != nil {
		t.Fatal(err)
	}
	if w.field(saved.Code, "login") != "" || w.field(saved.Code, "host_key") != "" {
		t.Error("the password followed the workflow to another server")
	}
	if n, err := reencryptWorkflowLogins(w.schema); err != nil || n != 0 {
		t.Errorf("sealed again: %d %v", n, err)
	}
}

func TestWorkflowSFTPIsTriedWhenSwitchedOn(t *testing.T) {
	w := wfSetup(t)
	outsideCallsEnv(t, "", "1", "")
	door := openSSHDoor(t, "right")
	flow := Workflow{Name: "To partner", Doctype: "SalesOrder", When: WhenAdded, Do: DoSFTP, Host: "127.0.0.1", Port: door.port(t), User: "erp", File: FileList, Columns: []string{"id"}, Status: "Active"}
	problem := func(f Workflow) *RuleProblem {
		t.Helper()
		var p *RuleProblem
		if _, err := SaveWorkflow(w.tenant, "owner", "Super Admin", f); !errors.As(err, &p) {
			t.Fatalf("saved, or failed without saying where: %v", err)
		}
		return p
	}
	// A server inside the network is refused before anything is said to it.
	old := outboundAllowPrivate
	t.Cleanup(func() { outboundAllowPrivate = old })
	outboundAllowPrivate = false
	flow.Password = "right"
	if p := problem(flow); p.Part != "host" || !strings.Contains(p.Message, "non-public") || door.logins.Load() != 0 {
		t.Errorf("a private address: %+v, %d logins", p, door.logins.Load())
	}
	outboundAllowPrivate = true // the door is on loopback
	flow.Password = "wrong"
	if p := problem(flow); p.Part != "password" {
		t.Errorf("a wrong password: %+v", p)
	}
	flow.Password = "right"
	if p := problem(flow); p.Part != "password" || !strings.Contains(p.Message, "SFTP") && !strings.Contains(p.Message, "session") {
		t.Errorf("a server with no SFTP: %+v", p)
	}

	// One that answers as somebody else is not given the saved password.
	off := flow
	off.Status = "Inactive"
	saved, err := SaveWorkflow(w.tenant, "owner", "Super Admin", off)
	if err != nil {
		t.Fatal(err)
	}
	w.exec(`UPDATE $S.documents SET data = data || '{"host_key":"SHA256:another"}' WHERE id = $1`, saved.Code)
	before := door.logins.Load()
	saved.Status = "Active"
	if p := problem(*saved); p.Part != "password" || !strings.Contains(p.Message, "identity") || door.logins.Load() != before {
		t.Errorf("another server behind the name: %+v, %d logins", p, door.logins.Load()-before)
	}
	// Nor at the moment of sending.
	w.order("SO-1", "New")
	if _, err := TryWorkflow(context.Background(), w.tenant, "owner", "Super Admin", saved.Code); err != nil {
		t.Fatal(err)
	}
	w.jobs()
	w.wantCount("not sent", 1, `SELECT count(*) FROM $S.workflow_runs WHERE status = 'Not sent' AND note LIKE '%identity%'`)
	if door.logins.Load() != before {
		t.Error("the password went to a server with another identity")
	}
}

func TestWorkflowPublishesToAChannel(t *testing.T) {
	w := wfSetup(t)
	w.insert("WEB", "Channel", "Active", map[string]interface{}{"code": "WEB", "name": "Our website", "channel_type": "Website", "platform": "Generic", "enabled": "Yes"})
	w.insert("OLD", "Channel", "Active", map[string]interface{}{"code": "OLD", "name": "Closed shop", "enabled": "No"})
	flow := Workflow{Name: "New items to the website", Doctype: "Item", When: WhenAdded, Do: DoPublish, Channel: "WEB"}
	for part, change := range map[string]func(*Workflow){
		"do":      func(f *Workflow) { f.Doctype = "SalesOrder" },
		"channel": func(f *Workflow) { f.Channel = "OLD" },
	} {
		f := flow
		change(&f)
		var p *RuleProblem
		if _, err := SaveWorkflow(w.tenant, "owner", "Super Admin", f); !errors.As(err, &p) || p.Part != part {
			t.Errorf("%v, want a problem with %q", err, part)
		}
	}
	if help, err := LoadWorkflowHelp(w.tenant, "owner", "Super Admin", "Item"); err != nil || len(help.Channels) != 1 || help.Channels[0].Code != "WEB" {
		t.Errorf("the page offers %+v %v", help.Channels, err)
	}
	w.saveFlow(flow)
	queued := `SELECT count(*) FROM $S.pim_publish_queue WHERE channel_code = 'WEB'`
	// One in a category the channel does not know is left out, and the log says so.
	w.insert("RING", "Item", "Active", map[string]interface{}{"code": "RING", "name": "Ring", "category": "Rings"})
	w.minute()
	w.wantCount("an item not ready, queued", 0, queued)
	w.wantCount("and said why", 1, `SELECT count(*) FROM $S.workflow_runs WHERE status = 'Not sent' AND note LIKE 'not ready for WEB: RING (%category mapping%'`)
	// A ready one goes once, through the Publish button's own queue.
	w.insert("LAMPS-WEB", "ChannelCategoryMap", "Active", map[string]interface{}{"channel": "WEB", "erp_category": "Lamps", "channel_category": "Lighting"})
	w.insert("LAMPS", "ProductFamily", "Active", map[string]interface{}{"code": "LAMPS", "name": "Lamps"})
	w.insert("LAMP::en", "ProductContent", "Approved", map[string]interface{}{"product_id": "LAMP", "language": "en", "title": "Brass lamp", "short_desc": "Lamp", "long_desc": "A brass lamp"})
	w.insert("LAMP", "Item", "Active", map[string]interface{}{"code": "LAMP", "name": "Lamp", "family": "LAMPS", "category": "Lamps", "barcode": "8901234567894", "hsn_code": "9405", "gst_rate": 18.0, "sale_price": 900.0, "mrp": 1000.0})
	w.minute()
	w.minute()
	w.wantCount("a ready item queued", 1, queued)
	if t.Failed() {
		var why string
		_ = db.DB.QueryRow(`SELECT COALESCE(string_agg(status || ' ' || COALESCE(note, ''), ' / '), '') FROM ` + w.schema + `.workflow_runs`).Scan(&why)
		t.Log(why)
	}
	w.wantCount("done", 1, `SELECT count(*) FROM $S.workflow_runs WHERE status = 'Done' AND note = '1 to WEB'`)
}
