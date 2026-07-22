package fit

import (
	"math"
	"testing"
	"time"
)

func TestDateTime(t *testing.T) {
	// Test known timestamp conversion
	// FIT timestamp 1 second after epoch = December 31, 1989 00:00:01 UTC
	dt := DateTime(1)
	expected := time.Date(1989, 12, 31, 0, 0, 1, 0, time.UTC)

	result := dt.Time()
	if !result.Equal(expected) {
		t.Errorf("DateTime(1).Time() = %v, want %v", result, expected)
	}
}

func TestNewDateTime(t *testing.T) {
	// Create a DateTime from a Go time
	goTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	dt := NewDateTime(goTime)

	// Convert back and verify
	result := dt.Time()
	if !result.Equal(goTime) {
		t.Errorf("NewDateTime round-trip failed: got %v, want %v", result, goTime)
	}
}

func TestDateTimeInvalid(t *testing.T) {
	dt := DateTimeInvalid
	result := dt.Time()

	if !result.IsZero() {
		t.Errorf("DateTimeInvalid.Time() should return zero time, got %v", result)
	}

	if dt.IsValid() {
		t.Error("DateTimeInvalid.IsValid() should return false")
	}
}

func TestDateTimeZero(t *testing.T) {
	dt := DateTime(0)
	result := dt.Time()

	// DateTime(0) is treated as invalid (returns zero time)
	if !result.IsZero() {
		t.Error("DateTime(0).Time() should return zero time")
	}

	// DateTime(0) should be considered invalid
	if dt.IsValid() {
		t.Error("DateTime(0).IsValid() should return false")
	}
}

func TestNewDateTimeZero(t *testing.T) {
	dt := NewDateTime(time.Time{})
	if dt != DateTimeInvalid {
		t.Errorf("NewDateTime(zero) = %d, want %d", dt, DateTimeInvalid)
	}
}

func TestSemicirclesToDegrees(t *testing.T) {
	tests := []struct {
		name        string
		semicircles int32
		expected    float64
		tolerance   float64
	}{
		{"zero", 0, 0.0, 0.0001},
		{"90 degrees", 1073741824, 90.0, 0.0001},    // 2^30 = 90 degrees
		{"-90 degrees", -1073741824, -90.0, 0.0001}, // -2^30 = -90 degrees
		{"180 degrees", 2147483647, 180.0, 0.0001},  // Max positive
		// Test with a known value - verify round trip
		{"positive value", 450478827, 37.7587, 0.001},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SemicirclesToDegrees(tt.semicircles)
			if math.Abs(result-tt.expected) > tt.tolerance {
				t.Errorf("SemicirclesToDegrees(%d) = %f, want %f", tt.semicircles, result, tt.expected)
			}
		})
	}
}

func TestDegreesToSemicircles(t *testing.T) {
	tests := []struct {
		name     string
		degrees  float64
		expected int32
	}{
		{"zero", 0.0, 0},
		{"90 degrees", 90.0, 1073741824},
		{"-90 degrees", -90.0, -1073741824},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DegreesToSemicircles(tt.degrees)
			if result != tt.expected {
				t.Errorf("DegreesToSemicircles(%f) = %d, want %d", tt.degrees, result, tt.expected)
			}
		})
	}
}

func TestSemicirclesRoundTrip(t *testing.T) {
	// Test that converting to degrees and back gives the same result
	original := int32(451435770) // San Francisco latitude

	degrees := SemicirclesToDegrees(original)
	result := DegreesToSemicircles(degrees)

	// Allow small tolerance due to floating point
	diff := original - result
	if diff < -1 || diff > 1 {
		t.Errorf("Round trip failed: %d -> %f -> %d (diff: %d)", original, degrees, result, diff)
	}
}

func TestApplyScaleOffset(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		scale    float64
		offset   float64
		expected float64
	}{
		{"uint16 speed", uint16(8333), 1000.0, 0.0, 8.333},
		{"uint32 distance", uint32(100000), 100.0, 0.0, 1000.0},
		{"uint16 altitude", uint16(3500), 5.0, 500.0, 200.0}, // (3500/5) - 500 = 200
		{"int8 temperature", int8(-10), 1.0, 0.0, -10.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyScaleOffset(tt.value, tt.scale, tt.offset)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("ApplyScaleOffset(%v, %f, %f) = %f, want %f",
					tt.value, tt.scale, tt.offset, result, tt.expected)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		seconds  float64
		expected string
	}{
		{"zero", 0, "0:00"},
		{"30 seconds", 30, "0:30"},
		{"1 minute", 60, "1:00"},
		{"1:30", 90, "1:30"},
		{"1 hour", 3600, "1:00:00"},
		{"1:30:45", 5445, "1:30:45"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDuration(tt.seconds)
			if result != tt.expected {
				t.Errorf("FormatDuration(%f) = %s, want %s", tt.seconds, result, tt.expected)
			}
		})
	}
}

func TestFormatPace(t *testing.T) {
	tests := []struct {
		name         string
		metersPerSec float64
		expected     string
	}{
		{"zero", 0, "--:--"},
		{"5 min/km pace", 3.333, "5:00"},
		{"4 min/km pace", 4.166, "4:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPace(tt.metersPerSec, true) // metric=true for min/km
			if result != tt.expected {
				t.Errorf("FormatPace(%f, true) = %s, want %s", tt.metersPerSec, result, tt.expected)
			}
		})
	}
}

func TestIsInvalidFunctions(t *testing.T) {
	t.Run("IsInvalidUint8", func(t *testing.T) {
		if !IsInvalidUint8(0xFF) {
			t.Error("0xFF should be invalid")
		}
		if IsInvalidUint8(0x00) {
			t.Error("0x00 should be valid")
		}
	})

	t.Run("IsInvalidUint16", func(t *testing.T) {
		if !IsInvalidUint16(0xFFFF) {
			t.Error("0xFFFF should be invalid")
		}
		if IsInvalidUint16(0x0000) {
			t.Error("0x0000 should be valid")
		}
	})

	t.Run("IsInvalidUint32", func(t *testing.T) {
		if !IsInvalidUint32(0xFFFFFFFF) {
			t.Error("0xFFFFFFFF should be invalid")
		}
		if IsInvalidUint32(0x00000000) {
			t.Error("0x00000000 should be valid")
		}
	})

	t.Run("IsInvalidInt32", func(t *testing.T) {
		if !IsInvalidInt32(0x7FFFFFFF) {
			t.Error("0x7FFFFFFF should be invalid")
		}
		if IsInvalidInt32(0) {
			t.Error("0 should be valid")
		}
	})
}
