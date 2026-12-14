package cast

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// maxMessageSize is the largest message the Cast protocol carries.
const maxMessageSize = 64 << 10

// connect opens the TLS connection and the receiver channel, once.
func (c *Chromecast) connect(ctx context.Context) error {
	c.mu.Lock()
	if c.conn != nil {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()
	// Cast devices present self-signed certificates, so there is no
	// chain to verify; the device is the one mDNS found on the local
	// network.
	d := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true}} //nolint:gosec // G402: Cast devices only offer self-signed certificates.
	conn, err := d.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return fmt.Errorf("cast: connect to %s: %w", c.name, err)
	}
	c.mu.Lock()
	// Another caller may have connected while we were dialing.
	if c.conn != nil {
		c.mu.Unlock()
		closeQuietly(conn)
		return nil
	}
	c.conn = conn
	c.w = bufio.NewWriter(conn)
	c.waiters = map[int]chan map[string]any{}
	closed := make(chan struct{})
	c.closed = closed
	c.status.Volume = -1
	c.mu.Unlock()
	go c.readLoop(conn)
	go c.heartbeat(closed)
	if err := c.send(receiverID, nsConnection, map[string]any{keyType: "CONNECT"}); err != nil {
		return errors.Join(err, c.drop(conn))
	}
	return nil
}

// heartbeat pings the device every few seconds, as the protocol asks,
// until the connection closes.
func (c *Chromecast) heartbeat(closed <-chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-closed:
			return
		case <-t.C:
			if c.send(receiverID, nsHeartbeat, map[string]any{keyType: "PING"}) != nil {
				return
			}
		}
	}
}

// readLoop hands each message from the device to handle, until the
// connection fails or closes.
func (c *Chromecast) readLoop(conn net.Conn) {
	// Reading has already failed by the time we return.
	defer func() { _ = c.drop(conn) }()
	r := bufio.NewReader(conn)
	for {
		var size uint32
		if err := binary.Read(r, binary.BigEndian, &size); err != nil || size > maxMessageSize {
			return
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(r, buf); err != nil {
			return
		}
		msg, err := decodeCastMessage(buf)
		if err != nil {
			continue
		}
		var payload map[string]any
		if json.Unmarshal([]byte(msg.payload), &payload) != nil {
			continue
		}
		c.handle(msg, payload)
	}
}

// drop closes the connection, if open, and forgets the media session,
// returning the error closing it gave.
// A late read error on a previous connection must not close its replacement.
func (c *Chromecast) drop(expected net.Conn) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil || (expected != nil && c.conn != expected) {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	c.w = nil
	close(c.closed)
	for id, ch := range c.waiters {
		close(ch)
		delete(c.waiters, id)
	}
	c.waiters = nil
	c.transport, c.session, c.mediaID = "", "", 0
	c.status.State = StateIdle
	return err
}

// send writes one message to dest on namespace ns.
func (c *Chromecast) send(dest, ns string, payload map[string]any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	frame := encodeCastMessage(castMessage{source: senderID, dest: dest, namespace: ns, payload: string(data)})
	size := len(frame)
	if size > maxMessageSize {
		return fmt.Errorf("cast: message to %s too large (%d bytes)", c.name, size)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return errors.New("cast: not connected")
	}
	if err := c.conn.SetWriteDeadline(time.Now().Add(requestTimeout)); err != nil {
		return fmt.Errorf("cast: %s: %w", c.name, err)
	}
	if err := binary.Write(c.w, binary.BigEndian, uint32(size)); err != nil {
		return fmt.Errorf("cast: send to %s: %w", c.name, err)
	}
	if _, err := c.w.Write(frame); err != nil {
		return fmt.Errorf("cast: send to %s: %w", c.name, err)
	}
	if err := c.w.Flush(); err != nil {
		return fmt.Errorf("cast: send to %s: %w", c.name, err)
	}
	return nil
}

// request sends a payload with a fresh requestId and waits for the reply.
func (c *Chromecast) request(ctx context.Context, dest, ns string, payload map[string]any) (map[string]any, error) {
	c.mu.Lock()
	if c.conn == nil {
		c.mu.Unlock()
		return nil, errors.New("cast: not connected")
	}
	c.requestID++
	id := c.requestID
	ch := make(chan map[string]any, 1)
	c.waiters[id] = ch
	c.mu.Unlock()
	payload["requestId"] = id
	if err := c.send(dest, ns, payload); err != nil {
		c.forgetRequest(id)
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	select {
	case reply, ok := <-ch:
		if !ok {
			return nil, errors.New("cast: connection lost")
		}
		if t, _ := reply[keyType].(string); t == "LOAD_FAILED" || t == "LAUNCH_ERROR" || t == "INVALID_REQUEST" {
			reason, _ := reply["reason"].(string)
			if reason == "" {
				reason = t
			}
			return reply, fmt.Errorf("cast: %s refused: %s", c.name, reason)
		}
		return reply, nil
	case <-ctx.Done():
		c.forgetRequest(id)
		return nil, fmt.Errorf("cast: %s did not answer", c.name)
	}
}

// forgetRequest releases the reply channel when a request fails.
func (c *Chromecast) forgetRequest(id int) {
	c.mu.Lock()
	delete(c.waiters, id)
	c.mu.Unlock()
}
