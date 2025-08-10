package icmp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

// ICMP packet types
const (
	ICMPTypeEchoRequest = 8
	ICMPTypeEchoReply   = 0
)

// ICMPPacket represents an ICMP packet structure per RFC 792
type ICMPPacket struct {
	Type     uint8
	Code     uint8
	Checksum uint16
	ID       uint16
	Sequence uint16
	Data     []byte
}

// Timer provides high-precision timing capabilities
type Timer struct {
	startTime time.Time
	precision time.Duration
}

// NewTimer creates a new high-precision timer
func NewTimer() *Timer {
	return &Timer{
		precision: 100 * time.Microsecond, // Target ±0.1ms precision
	}
}

// Start records the start time with high precision
func (t *Timer) Start() {
	t.startTime = time.Now()
}

// Elapsed returns the elapsed time since Start() was called
func (t *Timer) Elapsed() time.Duration {
	return time.Since(t.startTime)
}

// GetPrecision returns the timer's target precision
func (t *Timer) GetPrecision() time.Duration {
	return t.precision
}

// NewICMPPacket creates a new ICMP Echo Request packet
func NewICMPPacket(id, sequence uint16, data []byte) *ICMPPacket {
	return &ICMPPacket{
		Type:     ICMPTypeEchoRequest,
		Code:     0,
		Checksum: 0, // Will be calculated
		ID:       id,
		Sequence: sequence,
		Data:     data,
	}
}

// Marshal serializes the ICMP packet to bytes
func (p *ICMPPacket) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)

	// Write packet fields
	if err := binary.Write(buf, binary.BigEndian, p.Type); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.BigEndian, p.Code); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.BigEndian, p.Checksum); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.BigEndian, p.ID); err != nil {
		return nil, err
	}
	if err := binary.Write(buf, binary.BigEndian, p.Sequence); err != nil {
		return nil, err
	}

	// Write data
	if _, err := buf.Write(p.Data); err != nil {
		return nil, err
	}

	data := buf.Bytes()

	// Calculate checksum
	checksum := calculateChecksum(data)
	binary.BigEndian.PutUint16(data[2:4], checksum)

	return data, nil
}

// Unmarshal deserializes bytes to an ICMP packet
func (p *ICMPPacket) Unmarshal(data []byte) error {
	if len(data) < 8 {
		return fmt.Errorf("packet too short: %d bytes", len(data))
	}

	p.Type = data[0]
	p.Code = data[1]
	p.Checksum = binary.BigEndian.Uint16(data[2:4])
	p.ID = binary.BigEndian.Uint16(data[4:6])
	p.Sequence = binary.BigEndian.Uint16(data[6:8])

	if len(data) > 8 {
		p.Data = make([]byte, len(data)-8)
		copy(p.Data, data[8:])
	}

	return nil
}

// calculateChecksum computes the Internet checksum
func calculateChecksum(data []byte) uint16 {
	var sum uint32

	// Make a copy and clear checksum field
	b := make([]byte, len(data))
	copy(b, data)
	b[2] = 0
	b[3] = 0

	// Sum 16-bit words
	for i := 0; i < len(b)-1; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(b[i : i+2]))
	}

	// Add odd byte if present
	if len(b)%2 == 1 {
		sum += uint32(b[len(b)-1]) << 8
	}

	// Add carry
	for sum>>16 > 0 {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}

	return uint16(^sum)
}

// VerifyChecksum verifies the packet checksum
func (p *ICMPPacket) VerifyChecksum(data []byte) bool {
	expectedChecksum := calculateChecksum(data)
	return p.Checksum == expectedChecksum
}

// PlatformInfo represents platform-specific information
type PlatformInfo struct {
	RequiresPrivileges  bool
	RawSocketSupport    bool
	UnprivilegedSupport bool
	TimerResolution     time.Duration
}

// GetPlatformInfo returns platform-specific capabilities
func GetPlatformInfo() *PlatformInfo {
	info := &PlatformInfo{
		TimerResolution: time.Microsecond, // Default resolution
	}

	// Test raw socket creation (requires privileges)
	conn, err := net.Dial("ip4:icmp", "127.0.0.1")
	if err == nil {
		conn.Close()
		info.RawSocketSupport = true
	} else {
		info.RequiresPrivileges = true
	}

	// Test unprivileged UDP socket (for fallback)
	udpConn, err := net.Dial("udp", "127.0.0.1:0")
	if err == nil {
		udpConn.Close()
		info.UnprivilegedSupport = true
	}

	return info
}
