package cast

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"sync"
)

// Google Cast: devices are found by mDNS (_googlecast._tcp) and spoken to
// over TLS on port 8009 with length-prefixed protobuf CastMessages whose
// payloads are JSON. goplay launches the Default Media Receiver, which
// plays a URL it fetches itself.

// Chromecast is a Google Cast device.
type Chromecast struct {
	id, name, model, addr string

	mu        sync.Mutex
	conn      net.Conn
	w         *bufio.Writer
	requestID int
	waiters   map[int]chan map[string]any
	transport string // the media app's transport ID
	session   string // the media app's session ID
	mediaID   int    // media session ID
	status    Status
	closed    chan struct{}
}

const (
	nsConnection = "urn:x-cast:com.google.cast.tp.connection"
	nsHeartbeat  = "urn:x-cast:com.google.cast.tp.heartbeat"
	nsReceiver   = "urn:x-cast:com.google.cast.receiver"
	nsMedia      = "urn:x-cast:com.google.cast.media"

	defaultReceiverApp = "CC1AD845"
	senderID           = "sender-goplay"
	receiverID         = "receiver-0"

	// keyType is the message type's key in every payload.
	keyType = "type"
)

// discoverChromecasts browses for Google Cast devices until ctx ends,
// reporting each one found. It returns the error that kept the search
// from starting, if any.
func discoverChromecasts(ctx context.Context, report func(Device)) error {
	return browse(ctx, "_googlecast._tcp.local.", func(s service) {
		name := s.TXT["fn"]
		if name == "" {
			name = s.Instance
		}
		id := s.TXT["id"]
		if id == "" {
			id = s.Instance
		}
		report(&Chromecast{
			id:    "cast:" + id,
			name:  name,
			model: s.TXT["md"],
			addr:  net.JoinHostPort(s.Addr.String(), strconv.Itoa(s.Port)),
		})
	})
}

// ID identifies the device across searches: "cast:" and its Cast ID.
func (c *Chromecast) ID() string { return c.id }

// Name is the name the device was given when it was set up.
func (c *Chromecast) Name() string { return c.name }

// Kind is "Chromecast".
func (c *Chromecast) Kind() string { return "Chromecast" }

// Model is the hardware model the device announces, or "".
func (c *Chromecast) Model() string { return c.model }

// Addr is the device's network address, for the media server.
func (c *Chromecast) Addr() string { return c.addr }
