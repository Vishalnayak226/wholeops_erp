// engines: where a workflow sends records outside the ERP by itself - an SFTP server, a website or a marketplace.

package engines

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/internal/sftp"

	"github.com/lib/pq"
)

// ---- SFTP (556.13) ---------------------------------------------------------------
//
// A marketplace, a bank or a courier gives a server, a user and a folder. The
// server is tried when the workflow is switched on, so a wrong password or
// folder is told on the page and not a week later in the log. Its identity is
// kept then too: a server that answers as another one is given nothing.

// sftpProblem is what is still missing or wrong in the boxes.
func (w Workflow) sftpProblem() *RuleProblem {
	say := func(part, msg string) *RuleProblem { return &RuleProblem{Part: part, Message: msg} }
	switch {
	case strings.TrimSpace(w.Host) == "":
		return say("host", "Write the server's name.")
	case strings.ContainsAny(w.Host, "/\\@ :"):
		return say("host", "Write only the server's name, as sftp.example.com.")
	case w.Port < 0 || w.Port > 65535:
		return say("port", "The port is a number up to 65535; empty is 22.")
	case strings.TrimSpace(w.User) == "":
		return say("user", "Write the user name.")
	case w.Each:
		return say("each", "A file goes once for all the records.")
	case w.File == FileNone:
		return say("file", "Choose the file.")
	}
	return nil
}

func (w Workflow) port() int {
	if w.Port == 0 {
		return 22
	}
	return w.Port
}

// sealLogin keeps the password and the key under the channel credentials' keys.
func sealLogin(password, privateKey string) (string, error) {
	sealed, err := encryptChannelCredential(map[string]string{"password": password, "private_key": privateKey})
	return base64.StdEncoding.EncodeToString(sealed), err
}

// server is the workflow's SFTP server with its login opened.
func (w Workflow) server() (sftp.Server, error) {
	raw, err := base64.StdEncoding.DecodeString(w.Login)
	if err != nil {
		return sftp.Server{}, err
	}
	login, err := decryptChannelCredential(raw)
	if err != nil {
		return sftp.Server{}, errors.New("the saved password cannot be read: type it again")
	}
	return sftp.Server{Host: w.Host, Port: w.port(), User: w.User, Password: login["password"], PrivateKey: login["private_key"], HostKey: w.HostKey}, nil
}

// readyToSend settles what a save keeps of an SFTP server or a channel, and
// tries the server when the workflow is being switched on.
func (w *Workflow) readyToSend(tenantID, schema, role string) error {
	password, key := w.Password, strings.TrimSpace(w.PrivateKey)
	// Never taken from a caller: these two are the server's own.
	w.Password, w.PrivateKey, w.Login, w.HostKey = "", "", "", ""
	if w.Do == DoPublish {
		return workflowMayPublish(tenantID, schema, role, w.Channel)
	}
	if w.Do != DoSFTP {
		return nil
	}
	var old Workflow
	if w.Code != "" {
		all, err := readWorkflows(schema, false)
		if err != nil {
			return err
		}
		for _, o := range all {
			if o.Code == w.Code && o.Do == DoSFTP {
				old = o
			}
		}
	}
	// A saved password goes only where it was typed for: whoever points the
	// workflow at another server must know the password of that one.
	sameServer := strings.EqualFold(old.Host, w.Host) && old.port() == w.port()
	typed := password != "" || key != ""
	switch {
	case typed:
		var err error
		if w.Login, err = sealLogin(password, key); err != nil {
			return err
		}
	case sameServer && old.User == w.User:
		w.Login = old.Login
	}
	if sameServer {
		w.HostKey = old.HostKey
	}
	if w.Status != "Active" {
		return nil
	}
	say := func(part, msg string) error { return &RuleProblem{Part: part, Message: msg} }
	if w.Login == "" {
		return say("password", "Type the password, or paste the key.")
	}
	if mayLeaveTheServer(schema, w.Host) != nil {
		return nil // nothing is sent either; the log says why
	}
	ctx, stop := context.WithTimeout(context.Background(), 60*time.Second)
	defer stop()
	server, err := w.server()
	if err != nil {
		return say("password", sentence(err))
	}
	seen, err := sftp.Fingerprint(ctx, outboundDial, server)
	if err != nil {
		return say("host", sentence(err))
	}
	if w.HostKey != "" && w.HostKey != seen && !typed {
		return say("password", "This server's identity has changed. If its owner says that is right, type the password again.")
	}
	w.HostKey, server.HostKey = seen, seen
	c, err := sftp.Open(ctx, outboundDial, server)
	if err != nil {
		return say("password", sentence(err))
	}
	defer c.Close()
	if err := c.CheckFolder(w.Folder); err != nil {
		return say("folder", sentence(err))
	}
	return nil
}

// sentence is an error as a line on the page.
func sentence(err error) string {
	s := strings.TrimSpace(err.Error())
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + strings.TrimSuffix(s[1:], ".") + "."
}

// sftp leaves the workflow's file in its folder. The name goes by when the run
// was made, so one tried again replaces its own file and no other.
func (w *compiledWorkflow) sftp(ctx context.Context, tenantID, schema, runID string, l *workflowLookup, docs []changedDoc) (string, error) {
	if err := mayLeaveTheServer(schema, w.Host); err != nil {
		return "", err
	}
	if w.HostKey == "" || w.Login == "" {
		return "", errNotSent{"the server is not checked yet: save the workflow turned on"}
	}
	f, err := w.file(tenantID, l, docs)
	if err != nil {
		return "", err
	}
	server, err := w.server()
	if err != nil {
		return "", errNotSent{err.Error()}
	}
	var made float64
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXTRACT(EPOCH FROM created_at AT TIME ZONE current_setting('TimeZone')) FROM %s.workflow_runs WHERE id = $1`, schema), runID).Scan(&made); err != nil {
		return "", err
	}
	name := workflowFileName(w.Name, f.ext, time.Unix(int64(made), 0))
	c, err := sftp.Open(ctx, outboundDial, server)
	if errors.Is(err, sftp.ErrHostKey) {
		return "", errNotSent{err.Error()}
	}
	if err != nil {
		return "", err
	}
	defer c.Close()
	if err := c.Put(ctx, w.Folder, name, f.data); err != nil {
		return "", err
	}
	LogAuditEvent(tenantID, "Workflow", "DATA_EXPORT", "SUCCESS", fmt.Sprintf("%s %s: %d records to %s as %s", w.Code, runID, len(docs), w.Host, name))
	note := fmt.Sprintf("%s to %s", name, w.Host)
	if n := len(f.left); n > 0 {
		note += fmt.Sprintf(" · %d left out: %s", n, skippedList(f.left))
	}
	return note, nil
}

// reencryptWorkflowLogins seals every saved login again under the newest key
// (tenantctl reencrypt-channel-credentials, after a key change).
func reencryptWorkflowLogins(schema string) (int, error) {
	all, err := readWorkflows(schema, false)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, w := range all {
		if w.Login == "" {
			continue
		}
		s, err := w.server()
		if err != nil {
			return done, fmt.Errorf("workflow %q: %v", w.Code, err)
		}
		sealed, err := sealLogin(s.Password, s.PrivateKey)
		if err != nil {
			return done, err
		}
		if _, err := execAsActor("Workflow", fmt.Sprintf(`
			UPDATE %s.documents SET data = data || jsonb_build_object('login', $3::text) WHERE id = $1 AND doctype = $2 AND data->>'login' = $4`, schema),
			w.Code, WorkflowDoctype, sealed, w.Login); err != nil {
			return done, err
		}
		done++
	}
	return done, nil
}

// ---- a channel (556.17) ------------------------------------------------------------

// workflowChannels is the websites and marketplaces in use.
func workflowChannels(schema string) ([]WorkflowTemplate, error) {
	var out []WorkflowTemplate
	err := scanRows(db.DB, fmt.Sprintf(`
		SELECT id, COALESCE(NULLIF(data->>'name', ''), id) FROM %s.documents
		 WHERE doctype = 'Channel' AND deleted_at IS NULL AND COALESCE(status, '') <> 'Inactive' AND COALESCE(data->>'enabled', '') <> 'No' ORDER BY 2`, schema), func(scan func(...interface{}) error) error {
		var t WorkflowTemplate
		err := scan(&t.Code, &t.Name)
		out = append(out, t)
		return err
	})
	return out, err
}

// workflowMayPublish is nil when the channel is in use and this role may see it.
func workflowMayPublish(tenantID, schema, role, channel string) error {
	if ok, err := RoleMayOnDoctype(tenantID, role, "Channel", "read"); err != nil {
		return err
	} else if !ok {
		return &RuleProblem{Part: "channel", Message: "Your role may not use the channels."}
	}
	channels, err := workflowChannels(schema)
	if err != nil {
		return err
	}
	for _, c := range channels {
		if c.Code == channel {
			return nil
		}
	}
	return &RuleProblem{Part: "channel", Message: "This channel is not in use."}
}

// publish puts each item in the channel's queue, as the Publish button does:
// the same checks, and one that has not changed since is not sent again.
func (w *compiledWorkflow) publish(tenantID string, docs []changedDoc) (string, error) {
	seen := map[string]bool{}
	queued, same := 0, 0
	var left []PIMExportSkip
	for _, d := range docs {
		item := workflowItemOf(d)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		_, already, err := QueuePublish(tenantID, item, w.Channel, "Workflow")
		var broken *pq.Error
		switch {
		case errors.As(err, &broken):
			return "", err // the database, not the item: the run is tried again
		case err != nil:
			left = append(left, PIMExportSkip{Item: item, Reason: strings.TrimPrefix(err.Error(), "item is not ready to publish to "+w.Channel+": ")})
		case already:
			same++
		default:
			queued++
		}
	}
	if queued+same == 0 {
		if len(left) == 0 {
			return "", errNotSent{"the records name no item"}
		}
		return "", errNotSent{"not ready for " + w.Channel + ": " + skippedList(left)}
	}
	note := fmt.Sprintf("%d to %s", queued, w.Channel)
	if same > 0 {
		note += fmt.Sprintf(" · %d already there", same)
	}
	if n := len(left); n > 0 {
		note += fmt.Sprintf(" · %d left out: %s", n, skippedList(left))
	}
	return note, nil
}
