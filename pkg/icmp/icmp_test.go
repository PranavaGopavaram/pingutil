package icmp

import (
	"testing"
	"time"
)

func TestNewTimer(t *testing.T) {
	timer := NewTimer()
	if timer == nil {
		t.Fatal("NewTimer() returned nil")
	}

	expectedPrecision := 100 * time.Microsecond
	if timer.GetPrecision() != expectedPrecision {
		t.Errorf("Expected precision %v, got %v", expectedPrecision, timer.GetPrecision())
	}
}

func TestTimerElapsed(t *testing.T) {
	timer := NewTimer()
	timer.Start()

	time.Sleep(1 * time.Millisecond)
	elapsed := timer.Elapsed()

	if elapsed < 1*time.Millisecond {
		t.Errorf("Expected elapsed time >= 1ms, got %v", elapsed)
	}

	if elapsed > 10*time.Millisecond {
		t.Errorf("Expected elapsed time < 10ms, got %v", elapsed)
	}
}

func TestNewICMPPacket(t *testing.T) {
	id := uint16(1234)
	seq := uint16(5678)
	data := []byte("test data")

	packet := NewICMPPacket(id, seq, data)

	if packet.Type != ICMPTypeEchoRequest {
		t.Errorf("Expected type %d, got %d", ICMPTypeEchoRequest, packet.Type)
	}

	if packet.ID != id {
		t.Errorf("Expected ID %d, got %d", id, packet.ID)
	}

	if packet.Sequence != seq {
		t.Errorf("Expected sequence %d, got %d", seq, packet.Sequence)
	}

	if string(packet.Data) != string(data) {
		t.Errorf("Expected data %s, got %s", string(data), string(packet.Data))
	}
}

func TestICMPPacketMarshalUnmarshal(t *testing.T) {
	original := NewICMPPacket(1234, 5678, []byte("test data"))

	// Marshal packet
	data, err := original.Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	if len(data) < 8 {
		t.Errorf("Marshaled data too short: %d bytes", len(data))
	}

	// Unmarshal packet
	parsed := &ICMPPacket{}
	err = parsed.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	// Verify fields
	if parsed.Type != original.Type {
		t.Errorf("Type mismatch: expected %d, got %d", original.Type, parsed.Type)
	}

	if parsed.ID != original.ID {
		t.Errorf("ID mismatch: expected %d, got %d", original.ID, parsed.ID)
	}

	if parsed.Sequence != original.Sequence {
		t.Errorf("Sequence mismatch: expected %d, got %d", original.Sequence, parsed.Sequence)
	}

	if string(parsed.Data) != string(original.Data) {
		t.Errorf("Data mismatch: expected %s, got %s", string(original.Data), string(parsed.Data))
	}
}

func TestCalculateChecksum(t *testing.T) {
	// Test with known data
	data := []byte{0x08, 0x00, 0x00, 0x00, 0x12, 0x34, 0x56, 0x78}
	checksum := calculateChecksum(data)

	// Checksum should be non-zero for this data
	if checksum == 0 {
		t.Error("Checksum should not be zero for non-empty data")
	}
}

func TestVerifyChecksum(t *testing.T) {
	packet := NewICMPPacket(1234, 5678, []byte("test"))
	data, err := packet.Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	// Parse the packet back
	parsed := &ICMPPacket{}
	err = parsed.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	// Verify checksum
	if !parsed.VerifyChecksum(data) {
		t.Error("Checksum verification failed")
	}
}

func TestGetPlatformInfo(t *testing.T) {
	info := GetPlatformInfo()
	if info == nil {
		t.Fatal("GetPlatformInfo() returned nil")
	}

	// At least one capability should be available
	if !info.RawSocketSupport && !info.UnprivilegedSupport {
		t.Log("Warning: No ping capabilities available on this platform")
	}

	if info.TimerResolution <= 0 {
		t.Error("Timer resolution should be positive")
	}
}

func BenchmarkTimerStartElapsed(b *testing.B) {
	timer := NewTimer()

	for i := range b.N {
		_ = i
		timer.Start()
		_ = timer.Elapsed()
	}
}

func BenchmarkICMPPacketMarshal(b *testing.B) {
	packet := NewICMPPacket(1234, 1, []byte("benchmark data"))

	for i := range b.N {
		_ = i
		_, err := packet.Marshal()
		if err != nil {
			b.Fatal(err)
		}
	}
}
