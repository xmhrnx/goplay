package cast

import (
	"encoding/binary"
	"errors"
)

// CastMessage protobuf encoding. Only the fields goplay uses:
// 1 protocol_version (varint), 2 source_id, 3 destination_id,
// 4 namespace, 5 payload_type (varint, 0 = string), 6 payload_utf8.

// Protobuf wire types.
const (
	wireVarint = 0
	wireBytes  = 2
)

type castMessage struct {
	source, dest, namespace, payload string
}

func encodeCastMessage(m castMessage) []byte {
	var b []byte
	b = appendVarintField(b, 1, 0)
	b = appendStringField(b, 2, m.source)
	b = appendStringField(b, 3, m.dest)
	b = appendStringField(b, 4, m.namespace)
	b = appendVarintField(b, 5, 0)
	b = appendStringField(b, 6, m.payload)
	return b
}

func appendVarintField(b []byte, field, v uint64) []byte {
	b = binary.AppendUvarint(b, field<<3|wireVarint)
	return binary.AppendUvarint(b, v)
}

func appendStringField(b []byte, field uint64, s string) []byte {
	b = binary.AppendUvarint(b, field<<3|wireBytes)
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}

func decodeCastMessage(b []byte) (castMessage, error) {
	var m castMessage
	for len(b) > 0 {
		key, n := binary.Uvarint(b)
		if n <= 0 {
			return m, errors.New("cast: bad message")
		}
		b = b[n:]
		field, wire := key>>3, key&7
		switch wire {
		case wireVarint:
			_, n := binary.Uvarint(b)
			if n <= 0 {
				return m, errors.New("cast: bad varint")
			}
			b = b[n:]
		case wireBytes:
			l, n := binary.Uvarint(b)
			if n <= 0 {
				return m, errors.New("cast: bad length")
			}
			rest := b[n:]
			if l > uint64(len(rest)) {
				return m, errors.New("cast: bad length")
			}
			v := string(rest[:l])
			b = rest[l:]
			switch field {
			case 2:
				m.source = v
			case 3:
				m.dest = v
			case 4:
				m.namespace = v
			case 6:
				m.payload = v
			}
		default:
			return m, errors.New("cast: unexpected wire type")
		}
	}
	return m, nil
}
