// engines: hands one email to the operator's mail server - every email goes through here.

package engines

import (
	"crypto/tls"
	"errors"
	"net"
	"net/smtp"
	"net/textproto"
	"time"
)

// mailTimeout bounds one whole conversation with the mail server, so a server
// that stops answering never holds a worker.
const mailTimeout = 2 * time.Minute

// errMailUnconfirmed (578.13) says the whole email went out and no answer came
// back: it may have been delivered, so nobody sends it again by itself.
var errMailUnconfirmed = errors.New("the mail server did not confirm it: check with the recipient before sending again")

// sendMail is smtp.SendMail with an honest outcome. That one reports an email
// the server has taken as failed when only the goodbye is lost, so a retry sent
// it twice; here nil means taken. An answer that never came is
// errMailUnconfirmed; any other error means it was not sent.
func sendMail(host, port string, auth smtp.Auth, from string, to []string, msg []byte) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 20*time.Second)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(mailTimeout))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if auth != nil {
		if ok, _ := c.Extension("AUTH"); !ok {
			return errors.New("smtp: server doesn't support AUTH")
		}
		if err := c.Auth(auth); err != nil {
			return err
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, addr := range to {
		if err := c.Rcpt(addr); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err // cut off before the end mark: the server drops it
	}
	if err := w.Close(); err != nil {
		var refused *textproto.Error
		if errors.As(err, &refused) {
			return err
		}
		return errMailUnconfirmed
	}
	_ = c.Quit()
	return nil
}
