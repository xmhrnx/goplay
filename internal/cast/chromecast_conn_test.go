package cast

import (
	"bufio"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestOversizedCastFrame(t *testing.T) {
	conn, remote := net.Pipe()
	defer closeQuietly(remote)
	c := &Chromecast{conn: conn, closed: make(chan struct{})}
	go c.readLoop(conn)

	// A bad length must close the connection without waiting for a body.
	if err := binary.Write(remote, binary.BigEndian, uint32(maxMessageSize+1)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-c.closed:
	case <-time.After(time.Second):
		t.Fatal("still waiting for an oversized frame")
	}
}

func TestFailedCastRequestReleasesWaiter(t *testing.T) {
	conn, remote := net.Pipe()
	defer closeQuietly(conn)
	closeQuietly(remote)
	c := &Chromecast{
		conn:    conn,
		w:       bufio.NewWriter(conn),
		waiters: make(map[int]chan map[string]any),
	}
	if _, err := c.request(t.Context(), receiverID, nsMedia, map[string]any{}); err == nil {
		t.Fatal("request on disconnected device succeeded")
	}
	if len(c.waiters) != 0 {
		t.Error("failed request left a waiter")
	}
}

func TestLateReadFailureAfterReconnect(t *testing.T) {
	previous, peer := net.Pipe()
	closeQuietly(previous)
	closeQuietly(peer)
	current, remote := net.Pipe()
	defer closeQuietly(remote)
	defer closeQuietly(current)
	c := &Chromecast{conn: current, closed: make(chan struct{})}
	c.readLoop(previous)
	if c.conn != current {
		t.Error("old reader dropped the new connection")
	}
}
