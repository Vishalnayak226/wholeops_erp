package sftp

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/ssh"
)

// server is a small SFTP server in memory: one user, one folder called /in.
type server struct {
	t     *testing.T
	ln    net.Listener
	key   ssh.Signer
	mu    sync.Mutex
	files map[string][]byte
	seen  []string // names that were ever open for writing
}

func newSigner(t *testing.T) (ssh.Signer, string) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	return signer, string(pem.EncodeToMemory(block))
}

func startServer(t *testing.T, userKey ssh.PublicKey) *server {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &server{t: t, ln: ln, files: map[string][]byte{}}
	s.key, _ = newSigner(t)
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(conn, userKey)
		}
	}()
	return s
}

func (s *server) to(user, password string) Server {
	a := s.ln.Addr().(*net.TCPAddr)
	return Server{Host: a.IP.String(), Port: a.Port, User: user, Password: password, HostKey: ssh.FingerprintSHA256(s.key.PublicKey())}
}

func (s *server) serve(conn net.Conn, userKey ssh.PublicKey) {
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "shop" && string(pass) == "right" {
				return nil, nil
			}
			return nil, errors.New("no")
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if userKey != nil && bytes.Equal(key.Marshal(), userKey.Marshal()) {
				return nil, nil
			}
			return nil, errors.New("no")
		},
	}
	cfg.AddHostKey(s.key)
	_, chans, reqs, err := ssh.NewServerConn(conn, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, requests, err := nc.Accept()
		if err != nil {
			return
		}
		go func() {
			for r := range requests {
				ok := r.Type == "subsystem" && strings.HasSuffix(string(r.Payload), "sftp")
				_ = r.Reply(ok, nil)
				if ok {
					go s.sftp(ch)
				}
			}
		}()
	}
}

func (s *server) sftp(ch io.ReadWriteCloser) {
	defer ch.Close()
	reply := func(kind byte, parts ...[]byte) {
		body := append([]byte{kind}, bytes.Join(parts, nil)...)
		_, _ = ch.Write(append(u32(uint32(len(body))), body...))
	}
	for {
		var head [4]byte
		if _, err := io.ReadFull(ch, head[:]); err != nil {
			return
		}
		b := make([]byte, binary.BigEndian.Uint32(head[:]))
		if _, err := io.ReadFull(ch, b); err != nil {
			return
		}
		kind, b := b[0], b[1:]
		if kind == packetInit {
			reply(packetVersion, u32(3))
			continue
		}
		id, b := b[:4], b[4:]
		done := func(code uint32) { reply(packetStatus, id, u32(code), str(""), str("")) }
		name, rest, _ := text(b)
		s.mu.Lock()
		switch kind {
		case packetOpenDir:
			if name == "/in" {
				reply(packetHandle, id, str("dir"))
			} else {
				done(2)
			}
		case packetOpen:
			if !strings.HasPrefix(name, "/in/") {
				done(3)
			} else {
				s.files[name] = nil
				s.seen = append(s.seen, name)
				reply(packetHandle, id, str(name))
			}
		case packetWrite:
			at := binary.BigEndian.Uint64(rest)
			data, _, _ := text(rest[8:])
			f := s.files[name]
			if need := int(at) + len(data); need > len(f) {
				f = append(f, make([]byte, need-len(f))...)
			}
			copy(f[at:], data)
			s.files[name] = f
			done(0)
		case packetClose:
			done(0)
		case packetRemove:
			if _, ok := s.files[name]; !ok {
				done(2)
			} else {
				delete(s.files, name)
				done(0)
			}
		case packetRename:
			to, _, _ := text(rest)
			if _, there := s.files[to]; there { // as version 3 servers do
				done(4)
			} else {
				s.files[to] = s.files[name]
				delete(s.files, name)
				done(0)
			}
		default:
			done(8)
		}
		s.mu.Unlock()
	}
}

func dial(ctx context.Context, network, addr string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, network, addr)
}

func TestPutLeavesTheWholeFileUnderItsName(t *testing.T) {
	s := startServer(t, nil)
	c, err := Open(context.Background(), dial, s.to("shop", "right"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.CheckFolder("/in"); err != nil {
		t.Fatal(err)
	}
	big := bytes.Repeat([]byte("sku,price\n"), 150_000) // 1.5 MB: many chunks on the way at once
	for i, data := range [][]byte{big, []byte("second"), nil} {
		if err := c.Put(context.Background(), "/in/", "list.csv", data); err != nil {
			t.Fatalf("put %d: %v", i, err)
		}
		s.mu.Lock()
		got := s.files["/in/list.csv"]
		n := len(s.files)
		s.mu.Unlock()
		if !bytes.Equal(got, data) || n != 1 {
			t.Fatalf("put %d left %d bytes in %d files, want %d bytes in 1", i, len(got), n, len(data))
		}
	}
	for _, name := range s.seen {
		if name == "/in/list.csv" {
			t.Error("the file was written under its final name, so half of it could be picked up")
		}
	}
}

func TestWhatGoesWrongIsSaidInPlainWords(t *testing.T) {
	s := startServer(t, nil)
	for _, c := range []struct {
		name, says string
		do         func() error
	}{
		{"wrong password", "refused the user name", func() error { _, err := Open(context.Background(), dial, s.to("shop", "wrong")); return err }},
		{"no password", "password or a private key", func() error { _, err := Open(context.Background(), dial, s.to("shop", "")); return err }},
		{"a key that is not one", "cannot be read", func() error {
			to := s.to("shop", "")
			to.PrivateKey = "hello"
			_, err := Open(context.Background(), dial, to)
			return err
		}},
		{"never checked", "not been checked", func() error {
			to := s.to("shop", "right")
			to.HostKey = ""
			_, err := Open(context.Background(), dial, to)
			return err
		}},
		{"no such folder", "not found", func() error {
			c, err := Open(context.Background(), dial, s.to("shop", "right"))
			if err != nil {
				return err
			}
			defer c.Close()
			return c.CheckFolder("/other")
		}},
		{"a folder it may not write in", "may not write", func() error {
			c, err := Open(context.Background(), dial, s.to("shop", "right"))
			if err != nil {
				return err
			}
			defer c.Close()
			return c.Put(context.Background(), "/other", "a.csv", []byte("x"))
		}},
		{"a name that leaves the folder", "cannot be a file name", func() error {
			c, err := Open(context.Background(), dial, s.to("shop", "right"))
			if err != nil {
				return err
			}
			defer c.Close()
			return c.Put(context.Background(), "/in", "../a.csv", []byte("x"))
		}},
	} {
		if err := c.do(); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want %q, got %v", c.name, c.says, err)
		}
	}
}

func TestAnotherServerIsNotGivenThePassword(t *testing.T) {
	real, other := startServer(t, nil), startServer(t, nil)
	seen, err := Fingerprint(context.Background(), dial, real.to("shop", ""))
	if err != nil || seen != ssh.FingerprintSHA256(real.key.PublicKey()) {
		t.Fatalf("fingerprint = %q, %v", seen, err)
	}
	to := other.to("shop", "right")
	to.HostKey = seen
	if _, err := Open(context.Background(), dial, to); !errors.Is(err, ErrHostKey) {
		t.Errorf("another server answered and got: %v", err)
	}
}

func TestLogInWithAKey(t *testing.T) {
	signer, pemKey := newSigner(t)
	s := startServer(t, signer.PublicKey())
	to := s.to("shop", "")
	to.PrivateKey = "\r\n" + strings.ReplaceAll(pemKey, "\n", "\r\n") // pasted on Windows
	c, err := Open(context.Background(), dial, to)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}
