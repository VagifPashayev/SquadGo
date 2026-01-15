package squad

import (
	"encoding/binary"
	"errors"
)

// Source RCON packet type constants.
const (
	serverDataResponse = 0x00
	serverDataServer   = 0x01
	serverDataCommand  = 0x02
	serverDataAuth     = 0x03

	emptyPacketID = 100
	authPacketID  = 101
)

// sentinelPacket is the SOH sentinel Squad uses to delimit multi-packet responses.
var sentinelPacket = []byte{0, 1, 0, 0, 0, 0, 0}

type packet struct {
	id   int32
	kind int32
	body string
}

// encodePacket builds a Source RCON wire packet.
func encodePacket(kind, id int32, body string) []byte {
	size := len(body) + 14
	buf := make([]byte, size)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(size-4))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(id))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(kind))
	copy(buf[12:size-2], []byte(body))
	binary.LittleEndian.PutUint16(buf[size-2:size], 0)
	return buf
}

// decodePacket reads the first complete packet from buffer.
// Returns (packet, remaining bytes, ok=true) when a full packet is available,
// or (_, buffer, false, nil) when more data is needed.
func decodePacket(buffer []byte) (current packet, rest []byte, ok bool, err error) {
	// Check for Squad's SOH sentinel before normal packet framing.
	if len(buffer) >= len(sentinelPacket) {
		matches := true
		for i := range sentinelPacket {
			if buffer[i] != sentinelPacket[i] {
				matches = false
				break
			}
		}
		if matches {
			return packet{id: 0, kind: serverDataResponse, body: "\x01"},
				buffer[len(sentinelPacket):], true, nil
		}
	}

	if len(buffer) < 12 {
		return packet{}, buffer, false, nil
	}

	size := int32(binary.LittleEndian.Uint32(buffer[0:4]))
	if size > 8192 || size < 10 {
		return packet{}, nil, false, errors.New("bad packet size")
	}

	total := int(size) + 4
	if len(buffer) < total {
		return packet{}, buffer, false, nil
	}

	if buffer[int(size)+2] != 0 || buffer[int(size)+3] != 0 {
		return packet{}, nil, false, errors.New("bad packet terminator")
	}

	id := int32(binary.LittleEndian.Uint32(buffer[4:8]))
	kind := int32(binary.LittleEndian.Uint32(buffer[8:12]))
	if kind < 0 || kind > 5 {
		return packet{}, nil, false, errors.New("bad packet type")
	}

	return packet{
		id:   id,
		kind: kind,
		body: string(buffer[12 : int(size)+2]),
	}, buffer[total:], true, nil
}
