package fit

import (
	"testing"
)

func TestCRCCalculator(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected uint16
	}{
		{
			name:     "empty data",
			data:     []byte{},
			expected: 0x0000,
		},
		{
			name:     "single byte zero",
			data:     []byte{0x00},
			expected: 0x0000, // CRC of zero byte is zero
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateCRC(tt.data)
			if result != tt.expected {
				t.Errorf("CalculateCRC(%v) = 0x%04X, want 0x%04X", tt.data, result, tt.expected)
			}
		})
	}

	// Verify CRC is consistent
	t.Run("CRC consistency", func(t *testing.T) {
		data := []byte{'.', 'F', 'I', 'T'}
		crc1 := CalculateCRC(data)
		crc2 := CalculateCRC(data)
		if crc1 != crc2 {
			t.Errorf("CRC not consistent: 0x%04X vs 0x%04X", crc1, crc2)
		}
	})
}

func TestCRCCalculatorAddByte(t *testing.T) {
	calc := NewCRCCalculator()

	// Add bytes one at a time
	data := []byte{'.', 'F', 'I', 'T'}
	for _, b := range data {
		calc.AddByte(b)
	}

	result := calc.Get()
	expected := CalculateCRC(data)

	if result != expected {
		t.Errorf("AddByte result = 0x%04X, want 0x%04X", result, expected)
	}
}

func TestCRCCalculatorAddBytes(t *testing.T) {
	calc := NewCRCCalculator()

	data := []byte{0x0E, 0x20, 0x8B, 0x08}
	calc.AddBytes(data)

	result := calc.Get()
	expected := CalculateCRC(data)

	if result != expected {
		t.Errorf("AddBytes result = 0x%04X, want 0x%04X", result, expected)
	}
}

func TestCRCCalculatorReset(t *testing.T) {
	calc := NewCRCCalculator()

	calc.AddBytes([]byte{0x01, 0x02, 0x03})
	if calc.Get() == 0 {
		t.Error("CRC should not be 0 after adding non-zero bytes")
	}

	calc.Reset()
	if calc.Get() != 0 {
		t.Errorf("CRC after reset = 0x%04X, want 0x0000", calc.Get())
	}
}
