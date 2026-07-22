package fit

import (
	"testing"
)

func TestBaseTypeConstants(t *testing.T) {
	tests := []struct {
		baseType BaseType
		expected uint8
	}{
		{BaseTypeEnum, 0x00},
		{BaseTypeSint8, 0x01},
		{BaseTypeUint8, 0x02},
		{BaseTypeSint16, 0x83},
		{BaseTypeUint16, 0x84},
		{BaseTypeSint32, 0x85},
		{BaseTypeUint32, 0x86},
		{BaseTypeString, 0x07},
		{BaseTypeFloat32, 0x88},
		{BaseTypeFloat64, 0x89},
		{BaseTypeUint8z, 0x0A},
		{BaseTypeUint16z, 0x8B},
		{BaseTypeUint32z, 0x8C},
		{BaseTypeByte, 0x0D},
		{BaseTypeSint64, 0x8E},
		{BaseTypeUint64, 0x8F},
		{BaseTypeUint64z, 0x90},
	}

	for _, tt := range tests {
		if tt.baseType != BaseType(tt.expected) {
			t.Errorf("BaseType constant mismatch: got 0x%02X, want 0x%02X", tt.baseType, tt.expected)
		}
	}
}

func TestBaseTypeInfo(t *testing.T) {
	// Test that BaseTypes map contains expected entries
	tests := []struct {
		baseType    BaseType
		size        uint8
		invalidMask uint64
	}{
		{BaseTypeUint8, 1, 0xFF},
		{BaseTypeUint16, 2, 0xFFFF},
		{BaseTypeUint32, 4, 0xFFFFFFFF},
		{BaseTypeSint8, 1, 0x7F},
		{BaseTypeSint16, 2, 0x7FFF},
		{BaseTypeSint32, 4, 0x7FFFFFFF},
		{BaseTypeString, 1, 0x00},
	}

	for _, tt := range tests {
		// Map keys use masked base type values
		maskedType := tt.baseType & BaseTypeNumMask
		info, ok := BaseTypes[maskedType]
		if !ok {
			t.Errorf("BaseTypes[0x%02X] not found", maskedType)
			continue
		}
		if info.Size != tt.size {
			t.Errorf("BaseTypes[0x%02X].Size = %d, want %d", maskedType, info.Size, tt.size)
		}
		if info.Invalid != tt.invalidMask {
			t.Errorf("BaseTypes[0x%02X].Invalid = 0x%X, want 0x%X",
				maskedType, info.Invalid, tt.invalidMask)
		}
	}
}

func TestProtocolVersionConstants(t *testing.T) {
	// Protocol version 1.0
	major := (ProtocolVersion10 >> ProtocolVersionMajorShift) & 0x0F
	if major != 1 {
		t.Errorf("ProtocolVersion10 major = %d, want 1", major)
	}

	// Protocol version 2.0
	major = (ProtocolVersion20 >> ProtocolVersionMajorShift) & 0x0F
	if major != 2 {
		t.Errorf("ProtocolVersion20 major = %d, want 2", major)
	}
}

func TestProfileVersion(t *testing.T) {
	// Profile version 21.188
	major := ProfileVersionMajor
	minor := ProfileVersionMinor

	if major != 21 {
		t.Errorf("ProfileVersionMajor = %d, want 21", major)
	}
	if minor != 188 {
		t.Errorf("ProfileVersionMinor = %d, want 188", minor)
	}

	// ProfileVersion should be major * 1000 + minor (ProfileVersionScale = 1000)
	expected := uint16(21*ProfileVersionScale + 188)
	if ProfileVersion != expected {
		t.Errorf("ProfileVersion = %d, want %d", ProfileVersion, expected)
	}
}

func TestFileHeaderConstants(t *testing.T) {
	if FileHeaderSize != 14 {
		t.Errorf("FileHeaderSize = %d, want 14", FileHeaderSize)
	}
}

func TestHeaderConstants(t *testing.T) {
	// Test header type mask
	if HeaderTypeMask != 0x0F {
		t.Errorf("HeaderTypeMask = 0x%02X, want 0x0F", HeaderTypeMask)
	}

	// Test definition bit
	if HeaderTypeDefBit != 0x40 {
		t.Errorf("HeaderTypeDefBit = 0x%02X, want 0x40", HeaderTypeDefBit)
	}
}

func TestMaxLocalMesgs(t *testing.T) {
	if MaxLocalMesgs != 16 {
		t.Errorf("MaxLocalMesgs = %d, want 16", MaxLocalMesgs)
	}
}

func TestEndianness(t *testing.T) {
	if LittleEndian != 0 {
		t.Errorf("LittleEndian = %d, want 0", LittleEndian)
	}
	if BigEndian != 1 {
		t.Errorf("BigEndian = %d, want 1", BigEndian)
	}
}
