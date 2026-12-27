package ssh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/internal/limiter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/goleak"
	"golang.org/x/crypto/ssh"
)

// Unit test suite for all SSH functions.
type SSHUnitTestSuite struct {
	suite.Suite
}

func TestSSHUnitTestSuite(t *testing.T) {
	suite.Run(t, &SSHUnitTestSuite{})
}

func (suite *SSHUnitTestSuite) TestNewConnectionDoesNotMutateConfig() {
	// Port 1 on localhost is closed, so the dial fails fast after defaults() ran.
	config := &Config{Host: "127.0.0.1", Port: 1, Username: "u", Password: "p", Insecure: true}
	want := *config

	_, err := NewConnection(config)
	suite.Require().Error(err)
	suite.Equal(want, *config)
}

func (suite *SSHUnitTestSuite) TestNewConnectionNilConfig() {
	_, err := NewConnection(nil)
	suite.Error(err)
}

// newTestServer starts an in-process SSH server that handles these exec commands:
//   - "ok":   writes "out" to stdout, "err" to stderr and exits with 0
//   - "fail": writes "boom" to stderr and exits with 3
//   - "hang": blocks until the client closes the session
//   - "reject": refuses the exec request
//
// The first rejectSessions sessions are rejected like Windows OpenSSH does it at MaxSessions.
// It returns a connected *Connection. Everything is cleaned up with t.Cleanup.
func newTestServer(t *testing.T, rejectSessions ...int) *Connection {
	t.Helper()

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	signer, err := ssh.NewSignerFromKey(priv)
	require.NoError(t, err)

	serverConfig := &ssh.ServerConfig{NoClientAuth: true}
	serverConfig.AddHostKey(signer)

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		nc, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = nc.Close() }()

		_, chans, reqs, err := ssh.NewServerConn(nc, serverConfig)
		if err != nil {
			return
		}
		go ssh.DiscardRequests(reqs)

		rejected := 0
		for nch := range chans {
			if len(rejectSessions) > 0 && rejected < rejectSessions[0] {
				rejected++
				_ = nch.Reject(ssh.ConnectionFailed, "open failed")
				continue
			}

			ch, chReqs, err := nch.Accept()
			if err != nil {
				return
			}
			go handleSession(ch, chReqs)
		}
	}()

	client, err := ssh.Dial("tcp", l.Addr().String(), &ssh.ClientConfig{
		User:            "test",
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), //nolint:gosec // test server
		Timeout:         5 * time.Second,
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = client.Close()
		_ = l.Close()
		<-serverDone
	})

	return &Connection{Client: client}
}

func handleSession(ch ssh.Channel, reqs <-chan *ssh.Request) {
	defer func() { _ = ch.Close() }()

	exit := func(code uint32) {
		payload := make([]byte, 4)
		binary.BigEndian.PutUint32(payload, code)
		_, _ = ch.SendRequest("exit-status", false, payload)
	}

	for req := range reqs {
		if req.Type != "exec" {
			_ = req.Reply(false, nil)
			continue
		}
		// Payload is a uint32 length-prefixed string.
		cmd := string(req.Payload[4:])
		_ = req.Reply(cmd != "reject", nil)

		switch cmd {
		case "ok":
			_, _ = ch.Write([]byte("out"))
			_, _ = ch.Stderr().Write([]byte("err"))
			exit(0)
			return
		case "fail":
			_, _ = ch.Stderr().Write([]byte("boom"))
			exit(3)
			return
		case "hang":
			// Keep draining requests until the client closes the channel.
		}
	}
}

func TestRun(t *testing.T) {
	// Registered first, so it runs after the server cleanup.
	t.Cleanup(func() { goleak.VerifyNone(t) })

	c := newTestServer(t)

	t.Run("returns stdout, stderr and exit code 0", func(t *testing.T) {
		r, err := c.Run(context.Background(), "ok")
		require.NoError(t, err)
		assert.Equal(t, "out", r.StdOut)
		assert.Equal(t, "err", r.StdErr)
		assert.Equal(t, 0, r.ExitCode)
	})

	t.Run("returns non-zero exit code without error", func(t *testing.T) {
		r, err := c.Run(context.Background(), "fail")
		require.NoError(t, err)
		assert.Equal(t, "boom", r.StdErr)
		assert.Equal(t, 3, r.ExitCode)
	})

	t.Run("returns on context cancellation without leaking goroutines", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		_, err := c.Run(ctx, "hang")
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})
}

func TestRunRetriesRejectedSession(t *testing.T) {
	t.Run("succeeds if the rejection is temporary", func(t *testing.T) {
		r, err := newTestServer(t, 2).Run(context.Background(), "ok")
		require.NoError(t, err)
		assert.Equal(t, "out", r.StdOut)
	})

	t.Run("gives up if the context is done", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		_, err := newTestServer(t, sessionAttempts).Run(ctx, "ok")
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})
}

func TestRunCallsCommandHook(t *testing.T) {
	c := newTestServer(t)

	var got []connection.CommandInfo
	c.onCommand = func(_ context.Context, info connection.CommandInfo) { got = append(got, info) }

	_, err := c.Run(context.Background(), "fail")
	require.NoError(t, err)

	// The rejected command must not show up in the error.
	_, err = c.Run(context.Background(), "reject")
	require.EqualError(t, err, "ssh: server rejected the command")

	require.Len(t, got, 2)
	assert.Equal(t, 3, got[0].ExitCode)
	assert.NoError(t, got[0].Err)
	assert.Positive(t, got[0].Duration)
	assert.Equal(t, err, got[1].Err)
}

func TestKeepAliveStopsOnClose(t *testing.T) {
	defer goleak.VerifyNone(t)

	c := newTestServer(t)
	done := make(chan struct{})
	go func() { keepAlive(c.Client, time.Hour); close(done) }()
	require.NoError(t, c.Close())

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("keepAlive did not return")
	}
}

func (suite *SSHUnitTestSuite) TestRunMaxConcurrentCommands() {
	c := newTestServer(suite.T())
	c.limiter = limiter.New(1)

	// Occupy the only slot.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := c.Run(ctx, "hang")
		done <- err
	}()
	suite.Require().Eventually(func() bool { return len(c.limiter) == 1 }, time.Second, time.Millisecond)

	waitCtx, waitCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer waitCancel()
	_, err := c.Run(waitCtx, "ok")
	suite.ErrorIs(err, context.DeadlineExceeded)

	// A canceled command frees its slot.
	cancel()
	suite.ErrorIs(<-done, context.Canceled)
	r, err := c.Run(context.Background(), "ok")
	suite.Require().NoError(err)
	suite.Equal("out", r.StdOut)
}

func (suite *SSHUnitTestSuite) TestNewConnectionNegativeMaxConcurrentCommands() {
	_, err := NewConnection(&Config{Host: "localhost", Username: "u", Password: "p", MaxConcurrentCommands: -1})
	suite.ErrorContains(err, "MaxConcurrentCommands")
}

// listen accepts one connection and passes it to handle.
func (suite *SSHUnitTestSuite) listen(address string, handle func(net.Conn)) *net.TCPAddr {
	l, err := net.Listen("tcp", address)
	if err != nil {
		suite.T().Skipf("listen on %s: %v", address, err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		nc, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = nc.Close() }()
		handle(nc)
	}()

	suite.T().Cleanup(func() {
		_ = l.Close()
		<-done
	})

	return l.Addr().(*net.TCPAddr)
}

// handshake runs the server side of the handshake and waits until the client disconnects.
// Global requests like keepalives are never answered.
func (suite *SSHUnitTestSuite) handshake() func(net.Conn) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	suite.Require().NoError(err)
	signer, err := ssh.NewSignerFromKey(priv)
	suite.Require().NoError(err)

	config := &ssh.ServerConfig{
		PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return nil, nil },
	}
	config.AddHostKey(signer)

	return func(nc net.Conn) {
		_, _, reqs, err := ssh.NewServerConn(nc, config)
		if err != nil {
			return
		}
		for range reqs {
		}
	}
}

func (suite *SSHUnitTestSuite) TestNewConnectionIPv6() {
	suite.Run("should connect to an IPv6 address with and without brackets", func() {
		for _, host := range []string{"::1", "[::1]"} {
			addr := suite.listen("[::1]:0", suite.handshake())

			c, err := NewConnection(&Config{Host: host, Port: addr.Port, Username: "u", Password: "p", Insecure: true})
			suite.Require().NoError(err)
			suite.NoError(c.Close())
		}
	})
}

func (suite *SSHUnitTestSuite) TestNewConnectionHandshakeTimeout() {
	suite.Run("should time out if the server is silent", func() {
		addr := suite.listen("127.0.0.1:0", func(nc net.Conn) { _, _ = io.Copy(io.Discard, nc) })

		_, err := NewConnection(&Config{Host: "127.0.0.1", Port: addr.Port, Username: "u", Password: "p", Insecure: true, Timeout: 200 * time.Millisecond})
		suite.ErrorIs(err, os.ErrDeadlineExceeded)
	})
}

func (suite *SSHUnitTestSuite) TestKeepAliveWithoutReply() {
	suite.Run("should close the connection", func() {
		addr := suite.listen("127.0.0.1:0", suite.handshake())

		c, err := NewConnection(&Config{Host: "127.0.0.1", Port: addr.Port, Username: "u", Password: "p", Insecure: true, KeepAliveInterval: 100 * time.Millisecond})
		suite.Require().NoError(err)
		defer func() { _ = c.Close() }()

		closed := make(chan struct{})
		go func() {
			_ = c.Client.Wait()
			close(closed)
		}()

		select {
		case <-closed:
		case <-time.After(5 * time.Second):
			suite.Fail("connection is still open")
		}
	})
}

func (suite *SSHUnitTestSuite) TestNewConnectionInvalidTimeoutAndPort() {
	suite.Run("should reject a negative timeout and invalid ports", func() {
		for _, config := range []Config{{Timeout: -time.Second}, {Port: -1}, {Port: 65536}} {
			_, err := NewConnection(&config)
			suite.ErrorContains(err, "Config parameter")
			suite.Regexp("Timeout|Port", err.Error())
		}
	})
}
