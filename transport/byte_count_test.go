package transport

import (
	"context"
	"net"
	"testing"
	"time"
)

// CountBytes counts each connection's wire bytes, TLS included, survives a
// rebuild of the transports, and leaves the socket reachable underneath.
func TestCountBytesCountsTheWire(t *testing.T) {
	s := startH2Server(t, h2Config{})
	tr := retryTransport(t)

	if tr.ByteCount() != nil {
		t.Fatal("a transport counts bytes before CountBytes")
	}
	count := tr.CountBytes()
	if tr.CountBytes() != count {
		t.Fatal("a second CountBytes started another count")
	}
	// SetProxy rebuilds the H1/H2 transports; the count carries over.
	tr.SetProxy(nil)

	do := func() {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resp, err := tr.Do(ctx, &Request{Method: "GET", URL: s.url("/")})
		if err != nil {
			t.Fatalf("GET: %v\n%s", err, s.dump())
		}
		if resp.StatusCode != 200 {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
	}

	do()
	read, written := count.Read(), count.Written()
	// A TLS handshake alone is well over a kilobyte from the server and a few
	// hundred bytes from the client.
	if read < 1000 || written < 200 {
		t.Fatalf("after one request read %d, wrote %d; want the handshake and the request counted", read, written)
	}

	do()
	if count.Read() <= read || count.Written() <= written {
		t.Fatalf("a second request on the same connection counted nothing: read %d, wrote %d", count.Read(), count.Written())
	}

	host, port, _ := net.SplitHostPort(s.addr)
	if path, ok := tr.ConnPath(host, port); !ok || path.SocketRTT <= 0 {
		t.Fatalf("path = %+v, %v; the counted connection must still expose its socket", path, ok)
	}
}

// Without CountBytes nothing wraps the connection.
func TestNoCountLeavesTheConnAlone(t *testing.T) {
	var count *ByteCount
	c, _ := net.Pipe()
	defer c.Close()
	if count.wrap(c) != c {
		t.Fatal("a nil count wrapped the connection")
	}
}
