// Package sftp puts a file on an SFTP server.
//
// Marketplaces, banks and logistics partners take files by SFTP (556.13). The
// only thing needed is to log in and leave a file in a folder, so this speaks
// just that much of the protocol (version 3) over golang.org/x/crypto/ssh,
// which the server already uses.
package sftp

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"path"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Server is where a file goes and who is asking.
type Server struct {
	Host     string
	Port     int // 0 is 22
	User     string
	Password string
	// PrivateKey is an OpenSSH or PEM key; used instead of, or beside, the password.
	PrivateKey string
	// HostKey is the server's fingerprint ("SHA256:..."), seen once and kept.
	// A server that answers with another one is not given the password.
	HostKey string
}

// DialFunc opens the connection; the caller decides which addresses are allowed.
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// ErrHostKey is a server that is not the one seen before.
var ErrHostKey = errors.New("the server's identity has changed since it was set up, so nothing was sent")

const (
	stepTimeout = 30 * time.Second
	chunk       = 32 * 1024
	window      = 16 // writes on the way at once
	maxPacket   = 256 * 1024
)

func (s Server) addr() string {
	port := s.Port
	if port == 0 {
		port = 22
	}
	return net.JoinHostPort(s.Host, fmt.Sprint(port))
}

// Fingerprint asks a server who it is, without logging in.
func Fingerprint(ctx context.Context, dial DialFunc, s Server) (string, error) {
	seen := ""
	stop := errors.New("seen")
	conn, err := dial(ctx, "tcp", s.addr())
	if err != nil {
		return "", fmt.Errorf("%s did not answer: %w", s.addr(), err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(stepTimeout))
	_, _, _, err = ssh.NewClientConn(conn, s.addr(), &ssh.ClientConfig{
		User: "fingerprint",
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			seen = ssh.FingerprintSHA256(key)
			return stop
		},
	})
	if seen == "" {
		return "", fmt.Errorf("%s is not an SFTP server: %w", s.addr(), err)
	}
	return seen, nil
}

// Client is one open SFTP session.
type Client struct {
	conn net.Conn
	ssh  *ssh.Client
	in   io.WriteCloser
	out  io.Reader
	next uint32
}

// Open logs in.
func Open(ctx context.Context, dial DialFunc, s Server) (*Client, error) {
	if s.HostKey == "" {
		return nil, errors.New("the server has not been checked yet")
	}
	var auth []ssh.AuthMethod
	if strings.TrimSpace(s.PrivateKey) != "" {
		signer, err := ssh.ParsePrivateKey([]byte(strings.TrimSpace(s.PrivateKey) + "\n"))
		if err != nil {
			return nil, errors.New("the private key cannot be read; paste the whole key, without a passphrase")
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}
	if s.Password != "" {
		auth = append(auth, ssh.Password(s.Password), ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for i := range answers {
				answers[i] = s.Password
			}
			return answers, nil
		}))
	}
	if len(auth) == 0 {
		return nil, errors.New("give a password or a private key")
	}
	conn, err := dial(ctx, "tcp", s.addr())
	if err != nil {
		return nil, fmt.Errorf("%s did not answer: %w", s.addr(), err)
	}
	c := &Client{conn: conn}
	c.step()
	changed := false
	sc, chans, reqs, err := ssh.NewClientConn(conn, s.addr(), &ssh.ClientConfig{
		User: s.User, Auth: auth,
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != s.HostKey {
				changed = true
				return ErrHostKey
			}
			return nil
		},
	})
	if err != nil {
		conn.Close()
		if changed {
			return nil, ErrHostKey
		}
		if strings.Contains(err.Error(), "unable to authenticate") {
			return nil, errors.New("the server refused the user name, password or key")
		}
		return nil, fmt.Errorf("could not log in: %w", err)
	}
	c.ssh = ssh.NewClient(sc, chans, reqs)
	if err := c.start(); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) start() error {
	session, err := c.ssh.NewSession()
	if err != nil {
		return fmt.Errorf("could not open a session: %w", err)
	}
	if c.in, err = session.StdinPipe(); err != nil {
		return err
	}
	if c.out, err = session.StdoutPipe(); err != nil {
		return err
	}
	if err := session.RequestSubsystem("sftp"); err != nil {
		return errors.New("this server does not offer SFTP to this user")
	}
	if err := c.send(packetInit, u32(3)); err != nil {
		return err
	}
	kind, _, err := c.receive()
	if err != nil {
		return err
	}
	if kind != packetVersion {
		return errors.New("the server did not answer as an SFTP server")
	}
	return nil
}

// Close ends the session.
func (c *Client) Close() error {
	if c.ssh != nil {
		_ = c.ssh.Close()
	}
	return c.conn.Close()
}

// step gives the next exchange its own time limit, so a large file on a slow
// line is not cut off while it is still moving.
func (c *Client) step() { _ = c.conn.SetDeadline(time.Now().Add(stepTimeout)) }

// CheckFolder says whether the folder is there and can be opened.
func (c *Client) CheckFolder(dir string) error {
	handle, err := c.handle(packetOpenDir, str(folder(dir)))
	if err != nil {
		return fmt.Errorf("folder %s: %w", folder(dir), err)
	}
	return c.command(packetClose, str(handle))
}

// Put leaves data in the folder under a name. It is written beside its final
// name first and renamed when whole, so the other side never picks up half a
// file; sending the same name again replaces it.
func (c *Client) Put(ctx context.Context, dir, name string, data []byte) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return fmt.Errorf("%q cannot be a file name", name)
	}
	final := path.Join(folder(dir), name)
	part := path.Join(folder(dir), "."+name+".part")
	handle, err := c.handle(packetOpen, str(part), u32(openWrite|openCreate|openTruncate), u32(0))
	if err != nil {
		return fmt.Errorf("folder %s: %w", folder(dir), err)
	}
	if err := c.write(ctx, handle, data); err != nil {
		_ = c.command(packetClose, str(handle))
		_ = c.command(packetRemove, str(part))
		return err
	}
	if err := c.command(packetClose, str(handle)); err != nil {
		return err
	}
	if err := c.command(packetRename, str(part), str(final)); err != nil {
		// A server of this version does not rename over a file that is there.
		_ = c.command(packetRemove, str(final))
		if err := c.command(packetRename, str(part), str(final)); err != nil {
			_ = c.command(packetRemove, str(part))
			return fmt.Errorf("%s: %w", final, err)
		}
	}
	return nil
}

// write sends the chunks without waiting for each answer, and reads them all.
func (c *Client) write(ctx context.Context, handle string, data []byte) error {
	waiting := 0
	var failed error
	answer := func() {
		kind, body, err := c.receive()
		if err == nil {
			err = status(kind, body)
		}
		waiting--
		if err != nil && failed == nil {
			failed = err
		}
	}
	for at := 0; at < len(data) && failed == nil; at += chunk {
		if err := ctx.Err(); err != nil {
			failed = err
			break
		}
		piece := data[at:min(at+chunk, len(data))]
		c.next++
		if err := c.send(packetWrite, u32(c.next), str(handle), u64(uint64(at)), str(string(piece))); err != nil {
			return err
		}
		if waiting++; waiting == window {
			answer()
		}
	}
	for waiting > 0 {
		answer()
	}
	return failed
}

// folder is the folder as given, or where the server puts this user.
func folder(dir string) string {
	if dir = strings.TrimSpace(dir); dir == "" {
		return "."
	}
	return path.Clean(dir)
}

// ---- the protocol --------------------------------------------------------------

const (
	packetInit    = 1
	packetVersion = 2
	packetOpen    = 3
	packetClose   = 4
	packetWrite   = 6
	packetOpenDir = 11
	packetRemove  = 13
	packetRename  = 18
	packetStatus  = 101
	packetHandle  = 102

	openWrite    = 0x02
	openCreate   = 0x08
	openTruncate = 0x10
)

func u32(n uint32) []byte { return binary.BigEndian.AppendUint32(nil, n) }
func u64(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }
func str(s string) []byte { return append(u32(uint32(len(s))), s...) }

func (c *Client) send(kind byte, parts ...[]byte) error {
	size := 1
	for _, p := range parts {
		size += len(p)
	}
	packet := append(make([]byte, 0, size+4), u32(uint32(size))...)
	packet = append(packet, kind)
	for _, p := range parts {
		packet = append(packet, p...)
	}
	c.step()
	if _, err := c.in.Write(packet); err != nil {
		return fmt.Errorf("the server closed the connection: %w", err)
	}
	return nil
}

func (c *Client) receive() (kind byte, body []byte, err error) {
	c.step()
	var head [4]byte
	if _, err := io.ReadFull(c.out, head[:]); err != nil {
		return 0, nil, fmt.Errorf("the server closed the connection: %w", err)
	}
	size := binary.BigEndian.Uint32(head[:])
	if size < 1 || size > maxPacket {
		return 0, nil, errors.New("the server sent something that is not SFTP")
	}
	body = make([]byte, size)
	if _, err := io.ReadFull(c.out, body); err != nil {
		return 0, nil, fmt.Errorf("the server closed the connection: %w", err)
	}
	return body[0], body[1:], nil
}

// ask sends one command and returns its answer, without the command's number.
func (c *Client) ask(kind byte, parts ...[]byte) (byte, []byte, error) {
	c.next++
	if err := c.send(kind, append([][]byte{u32(c.next)}, parts...)...); err != nil {
		return 0, nil, err
	}
	return c.receive()
}

func (c *Client) command(kind byte, parts ...[]byte) error {
	got, body, err := c.ask(kind, parts...)
	if err != nil {
		return err
	}
	return status(got, body)
}

func (c *Client) handle(kind byte, parts ...[]byte) (string, error) {
	got, body, err := c.ask(kind, parts...)
	if err != nil {
		return "", err
	}
	if got != packetHandle {
		if err := status(got, body); err != nil {
			return "", err
		}
		return "", errors.New("the server did not open it")
	}
	h, _, ok := text(body[min(4, len(body)):])
	if !ok {
		return "", errors.New("the server sent something that is not SFTP")
	}
	return h, nil
}

func text(b []byte) (s string, rest []byte, ok bool) {
	if len(b) < 4 {
		return "", nil, false
	}
	n := binary.BigEndian.Uint32(b)
	if uint64(n) > uint64(len(b)-4) {
		return "", nil, false
	}
	return string(b[4 : 4+n]), b[4+n:], true
}

// status is nil for "done", else what went wrong in plain words.
func status(kind byte, body []byte) error {
	if kind != packetStatus || len(body) < 8 {
		return errors.New("the server sent something that is not SFTP")
	}
	code := binary.BigEndian.Uint32(body[4:])
	switch code {
	case 0:
		return nil
	case 2:
		return errors.New("not found on the server")
	case 3:
		return errors.New("this user may not write there")
	case 8:
		return errors.New("the server does not allow it")
	}
	if msg, _, ok := text(body[8:]); ok && strings.TrimSpace(msg) != "" {
		return fmt.Errorf("the server said: %.200s", msg)
	}
	return fmt.Errorf("the server refused it (code %d)", code)
}
