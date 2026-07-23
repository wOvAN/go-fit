package fit

import (
	"fmt"
	"time"
)

// FitEpochSeconds is the number of seconds from Unix epoch to FIT epoch
const FitEpochSeconds int64 = 631065600

// Semicircles conversion constants
const (
	SemicirclesPerDegree = float64(1<<31) / 180.0
	DegreesPerSemicircle = 180.0 / float64(1<<31)
)

// DateTime represents a FIT datetime value
type DateTime uint32

// NewDateTime creates a DateTime from a Go time.Time
func NewDateTime(t time.Time) DateTime {
	if t.IsZero() {
		return DateTimeInvalid
	}
	return DateTime(t.Unix() - FitEpochSeconds)
}

// Time converts the FIT DateTime to a Go time.Time
func (dt DateTime) Time() time.Time {
	if dt == DateTimeInvalid || dt == 0 {
		return time.Time{}
	}
	return time.Unix(int64(dt)+FitEpochSeconds, 0).UTC()
}

// IsValid returns true if the DateTime is valid
func (dt DateTime) IsValid() bool {
	return dt != DateTimeInvalid && dt != 0
}

// DateTimeInvalid represents an invalid DateTime value
const DateTimeInvalid DateTime = 0xFFFFFFFF

// DateTimeMin is the minimum valid DateTime (system time if < this value)
const DateTimeMin DateTime = 0x10000000

// LocalDateTime represents a FIT local datetime value
type LocalDateTime uint32

// Time converts the FIT LocalDateTime to a Go time.Time
func (dt LocalDateTime) Time() time.Time {
	if dt == LocalDateTimeInvalid || dt == 0 {
		return time.Time{}
	}
	return time.Unix(int64(dt)+FitEpochSeconds, 0)
}

// LocalDateTimeInvalid represents an invalid LocalDateTime value
const LocalDateTimeInvalid LocalDateTime = 0xFFFFFFFF

// SemicirclesToDegrees converts semicircles to degrees
func SemicirclesToDegrees(semicircles int32) float64 {
	return float64(semicircles) * DegreesPerSemicircle
}

// DegreesToSemicircles converts degrees to semicircles
func DegreesToSemicircles(degrees float64) int32 {
	return int32(degrees * SemicirclesPerDegree)
}

// ToMetersPerSecond converts speed in mm/s to m/s
func ToMetersPerSecond(speed uint16, scale float64) float64 {
	if scale == 0 {
		scale = 1000.0
	}
	return float64(speed) / scale
}

// ToKilometersPerHour converts m/s to km/h
func ToKilometersPerHour(mps float64) float64 {
	return mps * 3.6
}

// ToMilesPerHour converts m/s to mph
func ToMilesPerHour(mps float64) float64 {
	return mps * 2.23694
}

// ToMeters converts distance in centimeters to meters
func ToMeters(distance uint32, scale float64) float64 {
	if scale == 0 {
		scale = 100.0
	}
	return float64(distance) / scale
}

// ToKilometers converts meters to kilometers
func ToKilometers(meters float64) float64 {
	return meters / 1000.0
}

// ToMiles converts meters to miles
func ToMiles(meters float64) float64 {
	return meters / 1609.344
}

// ApplyScaleOffset applies scale and offset to a raw value
// value = (raw / scale) - offset
func ApplyScaleOffset(raw any, scale, offset float64) float64 {
	var rawValue float64
	switch v := raw.(type) {
	case int8:
		rawValue = float64(v)
	case uint8:
		rawValue = float64(v)
	case int16:
		rawValue = float64(v)
	case uint16:
		rawValue = float64(v)
	case int32:
		rawValue = float64(v)
	case uint32:
		rawValue = float64(v)
	case int64:
		rawValue = float64(v)
	case uint64:
		rawValue = float64(v)
	case float32:
		rawValue = float64(v)
	case float64:
		rawValue = v
	default:
		return 0
	}

	if scale == 0 {
		scale = 1
	}
	return (rawValue / scale) - offset
}

// ReverseScaleOffset converts a scaled value back to raw
// raw = (value + offset) * scale
func ReverseScaleOffset(value, scale, offset float64) int64 {
	if scale == 0 {
		scale = 1
	}
	return int64((value + offset) * scale)
}

// ScaleOffsetInt applies scale and offset to an integer raw value.
// Formula: result = (float64(raw) / scale) - offset
func ScaleOffsetInt(raw int64, scale, offset float64) float64 {
	if scale == 0 {
		scale = 1
	}
	return (float64(raw) / scale) - offset
}

// FormatDuration formats a duration in seconds to HH:MM:SS
func FormatDuration(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, secs)
	}
	return fmt.Sprintf("%d:%02d", minutes, secs)
}

// FormatPace formats speed (m/s) as pace (min/km or min/mi)
func FormatPace(metersPerSecond float64, metric bool) string {
	if metersPerSecond <= 0 {
		return "--:--"
	}

	var paceSeconds float64
	if metric {
		paceSeconds = 1000.0 / metersPerSecond
	} else {
		paceSeconds = 1609.344 / metersPerSecond
	}

	minutes := int(paceSeconds) / 60
	seconds := int(paceSeconds) % 60
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}

// IsInvalidUint8 checks if a uint8 value is invalid
func IsInvalidUint8(v uint8) bool {
	return v == Uint8Invalid
}

// IsInvalidUint16 checks if a uint16 value is invalid
func IsInvalidUint16(v uint16) bool {
	return v == Uint16Invalid
}

// IsInvalidUint32 checks if a uint32 value is invalid
func IsInvalidUint32(v uint32) bool {
	return v == Uint32Invalid
}

// IsInvalidInt8 checks if an int8 value is invalid
func IsInvalidInt8(v int8) bool {
	return v == Sint8Invalid
}

// IsInvalidInt16 checks if an int16 value is invalid
func IsInvalidInt16(v int16) bool {
	return v == Sint16Invalid
}

// IsInvalidInt32 checks if an int32 value is invalid
func IsInvalidInt32(v int32) bool {
	return v == Sint32Invalid
}

// GetUint8OrDefault returns the value or default if invalid
func GetUint8OrDefault(v uint8, def uint8) uint8 {
	if IsInvalidUint8(v) {
		return def
	}
	return v
}

// GetUint16OrDefault returns the value or default if invalid
func GetUint16OrDefault(v uint16, def uint16) uint16 {
	if IsInvalidUint16(v) {
		return def
	}
	return v
}

// GetUint32OrDefault returns the value or default if invalid
func GetUint32OrDefault(v uint32, def uint32) uint32 {
	if IsInvalidUint32(v) {
		return def
	}
	return v
}
