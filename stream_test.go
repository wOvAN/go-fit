package fit

import (
	"bytes"
	"testing"
)

func TestStreamReaderReadUint8(t *testing.T) {
	data := []byte{0x42, 0xFF, 0x00}
	reader := NewStreamReader(bytes.NewReader(data))

	tests := []struct {
		expected uint8
	}{
		{0x42},
		{0xFF},
		{0x00},
	}

	for i, tt := range tests {
		result, err := reader.ReadUint8()
		if err != nil {
			t.Fatalf("ReadUint8 %d failed: %v", i, err)
		}
		if result != tt.expected {
			t.Errorf("ReadUint8 %d = 0x%02X, want 0x%02X", i, result, tt.expected)
		}
	}
}

func TestStreamReaderReadUint16LittleEndian(t *testing.T) {
	// Little endian: low byte first
	data := []byte{0x34, 0x12} // 0x1234 in little endian
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(LittleEndian)

	result, err := reader.ReadUint16()
	if err != nil {
		t.Fatalf("ReadUint16 failed: %v", err)
	}
	if result != 0x1234 {
		t.Errorf("ReadUint16 = 0x%04X, want 0x1234", result)
	}
}

func TestStreamReaderReadUint16BigEndian(t *testing.T) {
	// Big endian: high byte first
	data := []byte{0x12, 0x34} // 0x1234 in big endian
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(BigEndian)

	result, err := reader.ReadUint16()
	if err != nil {
		t.Fatalf("ReadUint16 failed: %v", err)
	}
	if result != 0x1234 {
		t.Errorf("ReadUint16 = 0x%04X, want 0x1234", result)
	}
}

func TestStreamReaderReadUint32LittleEndian(t *testing.T) {
	data := []byte{0x78, 0x56, 0x34, 0x12} // 0x12345678 in little endian
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(LittleEndian)

	result, err := reader.ReadUint32()
	if err != nil {
		t.Fatalf("ReadUint32 failed: %v", err)
	}
	if result != 0x12345678 {
		t.Errorf("ReadUint32 = 0x%08X, want 0x12345678", result)
	}
}

func TestStreamReaderReadUint32BigEndian(t *testing.T) {
	data := []byte{0x12, 0x34, 0x56, 0x78} // 0x12345678 in big endian
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(BigEndian)

	result, err := reader.ReadUint32()
	if err != nil {
		t.Fatalf("ReadUint32 failed: %v", err)
	}
	if result != 0x12345678 {
		t.Errorf("ReadUint32 = 0x%08X, want 0x12345678", result)
	}
}

func TestStreamReaderReadInt8(t *testing.T) {
	data := []byte{0xFF, 0x7F, 0x80} // -1, 127, -128
	reader := NewStreamReader(bytes.NewReader(data))

	tests := []int8{-1, 127, -128}

	for i, expected := range tests {
		result, err := reader.ReadInt8()
		if err != nil {
			t.Fatalf("ReadInt8 %d failed: %v", i, err)
		}
		if result != expected {
			t.Errorf("ReadInt8 %d = %d, want %d", i, result, expected)
		}
	}
}

func TestStreamReaderReadInt16(t *testing.T) {
	// -1 in little endian
	data := []byte{0xFF, 0xFF}
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(LittleEndian)

	result, err := reader.ReadInt16()
	if err != nil {
		t.Fatalf("ReadInt16 failed: %v", err)
	}
	if result != -1 {
		t.Errorf("ReadInt16 = %d, want -1", result)
	}
}

func TestStreamReaderReadFloat32(t *testing.T) {
	// 1.0 as IEEE 754 float in little endian
	data := []byte{0x00, 0x00, 0x80, 0x3F}
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(LittleEndian)

	result, err := reader.ReadFloat32()
	if err != nil {
		t.Fatalf("ReadFloat32 failed: %v", err)
	}
	if result != 1.0 {
		t.Errorf("ReadFloat32 = %f, want 1.0", result)
	}
}

func TestStreamReaderReadBytes(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05}
	reader := NewStreamReader(bytes.NewReader(data))

	result, err := reader.ReadBytes(3)
	if err != nil {
		t.Fatalf("ReadBytes failed: %v", err)
	}

	expected := []byte{0x01, 0x02, 0x03}
	if !bytes.Equal(result, expected) {
		t.Errorf("ReadBytes = %v, want %v", result, expected)
	}
}

func TestStreamReaderReadString(t *testing.T) {
	// Null-terminated string
	data := []byte{'H', 'e', 'l', 'l', 'o', 0x00, 0x00, 0x00}
	reader := NewStreamReader(bytes.NewReader(data))

	result, err := reader.ReadString(8)
	if err != nil {
		t.Fatalf("ReadString failed: %v", err)
	}
	if result != "Hello" {
		t.Errorf("ReadString = %q, want %q", result, "Hello")
	}
}

func TestStreamReaderPosition(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04}
	reader := NewStreamReader(bytes.NewReader(data))

	if reader.Position() != 0 {
		t.Errorf("Initial position = %d, want 0", reader.Position())
	}

	_, _ = reader.ReadUint8()
	if reader.Position() != 1 {
		t.Errorf("Position after ReadUint8 = %d, want 1", reader.Position())
	}

	_, _ = reader.ReadUint16()
	if reader.Position() != 3 {
		t.Errorf("Position after ReadUint16 = %d, want 3", reader.Position())
	}
}

func TestStreamReaderCRC(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04}
	reader := NewStreamReader(bytes.NewReader(data))

	calc := NewCRCCalculator()
	reader.SetCRCCalculator(calc)

	_, _ = reader.ReadBytes(4)

	// CRC should match what we'd get from calculating directly
	expected := CalculateCRC(data)
	if calc.Get() != expected {
		t.Errorf("CRC = 0x%04X, want 0x%04X", calc.Get(), expected)
	}
}

func TestStreamReaderReadValue(t *testing.T) {
	// Test reading different base types
	data := []byte{
		0x42,       // uint8: 66
		0x34, 0x12, // uint16 LE: 0x1234
		0x78, 0x56, 0x34, 0x12, // uint32 LE: 0x12345678
	}
	reader := NewStreamReader(bytes.NewReader(data))
	reader.SetEndianness(LittleEndian)

	// Read uint8
	val1, err := reader.ReadValue(BaseTypeUint8, 1)
	if err != nil {
		t.Fatalf("ReadValue uint8 failed: %v", err)
	}
	if val1.(uint8) != 0x42 {
		t.Errorf("ReadValue uint8 = %v, want 0x42", val1)
	}

	// Read uint16
	val2, err := reader.ReadValue(BaseTypeUint16, 2)
	if err != nil {
		t.Fatalf("ReadValue uint16 failed: %v", err)
	}
	if val2.(uint16) != 0x1234 {
		t.Errorf("ReadValue uint16 = %v, want 0x1234", val2)
	}

	// Read uint32
	val3, err := reader.ReadValue(BaseTypeUint32, 4)
	if err != nil {
		t.Fatalf("ReadValue uint32 failed: %v", err)
	}
	if val3.(uint32) != 0x12345678 {
		t.Errorf("ReadValue uint32 = %v, want 0x12345678", val3)
	}
}
