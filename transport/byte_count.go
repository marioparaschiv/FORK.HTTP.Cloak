package transport

import (
	"net"
	"sync/atomic"
)

// ByteCount is the bytes a transport's TCP connections read and wrote, counted
// on each connection's socket side of TLS: what goes over the wire to the
// proxy, or to the origin without one, TLS records and HTTP framing included.
// It does not count the proxy CONNECT exchange made before the connection is
// handed to TLS, nor HTTP/3's UDP datagrams.
type ByteCount struct {
	read    atomic.Uint64
	written atomic.Uint64
}

// Read is the bytes read so far, across every connection.
func (c *ByteCount) Read() uint64 { return c.read.Load() }

// Written is the bytes written so far, across every connection.
func (c *ByteCount) Written() uint64 { return c.written.Load() }

// wrap counts conn's traffic into c; a nil c leaves conn as it is.
func (c *ByteCount) wrap(conn net.Conn) net.Conn {
	if c == nil || conn == nil {
		return conn
	}
	return &countingConn{Conn: conn, count: c}
}

// countingConn adds every byte read and written to its count. It wraps the
// dialled connection after the TCP options are set, so the dial's own type
// assertions still see the socket; innermostTCP unwraps it.
type countingConn struct {
	net.Conn
	count *ByteCount
}

func (c *countingConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if n > 0 {
		c.count.read.Add(uint64(n))
	}
	return n, err
}

func (c *countingConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	if n > 0 {
		c.count.written.Add(uint64(n))
	}
	return n, err
}
