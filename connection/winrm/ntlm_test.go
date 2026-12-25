package winrm

import (
	"encoding/base64"
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/masterzen/winrm"
	"github.com/masterzen/winrm/soap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Like WinRM, the fake server accepts an NTLM authenticate message only on the TCP connection
// that received the challenge.
func TestNTLMTransportConcurrentRequests(t *testing.T) {
	// Minimal NTLM challenge message: signature, type 2 and the flags unicode and NTLM.
	challenge := make([]byte, 48)
	copy(challenge, "NTLMSSP\x00")
	binary.LittleEndian.PutUint32(challenge[8:], 2)
	binary.LittleEndian.PutUint32(challenge[20:], 0x00080201)

	var challenged sync.Map // remote address -> challenge sent
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(r.Header.Get("Authorization"), "Negotiate "))
		header := "Negotiate"

		if len(token) > 8 {
			switch token[8] {
			case 1: // negotiate message
				challenged.Store(r.RemoteAddr, true)
				header += " " + base64.StdEncoding.EncodeToString(challenge)
				time.Sleep(time.Millisecond) // let other requests interleave
			case 3: // authenticate message
				if _, ok := challenged.LoadAndDelete(r.RemoteAddr); ok {
					w.Header().Set("Content-Type", "application/soap+xml")
					return
				}
			}
		}

		w.Header().Set("WWW-Authenticate", header)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	host, port, err := net.SplitHostPort(server.Listener.Addr().String())
	require.NoError(t, err)
	p, err := strconv.Atoi(port)
	require.NoError(t, err)

	conn, err := NewConnection(&Config{Host: host, Port: p, Username: "u", Password: "p", UseNTLM: true, AllowUnencrypted: true})
	require.NoError(t, err)

	// Post directly, a full command would need a fake of the whole WinRM protocol.
	transport := &ntlmTransport{}
	require.NoError(t, transport.Transport(winrm.NewEndpoint(host, p, false, false, nil, nil, nil, 0)))

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				_, err := transport.Post(conn.Client, soap.NewMessage())
				assert.NoError(t, err)
			}
		}()
	}
	wg.Wait()
}
