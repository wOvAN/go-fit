package fit

import (
	"testing"
)

func TestMesgNumConstants(t *testing.T) {
	tests := []struct {
		mesgNum  MesgNum
		expected uint16
	}{
		{MesgNumFileId, 0},
		{MesgNumCapabilities, 1},
		{MesgNumDeviceSettings, 2},
		{MesgNumUserProfile, 3},
		{MesgNumHrmProfile, 4},
		{MesgNumEvent, 21},
		{MesgNumDeviceInfo, 23},
		{MesgNumSession, 18},
		{MesgNumLap, 19},
		{MesgNumRecord, 20},
		{MesgNumActivity, 34},
		{MesgNumWorkout, 26},
		{MesgNumCourse, 31},
		{MesgNumFileCreator, 49},
		{MesgNumHrv, 78},
	}

	for _, tt := range tests {
		if uint16(tt.mesgNum) != tt.expected {
			t.Errorf("MesgNum constant mismatch: got %d, want %d", tt.mesgNum, tt.expected)
		}
	}
}

func TestMesgNumNames(t *testing.T) {
	tests := []struct {
		mesgNum  MesgNum
		expected string
	}{
		{MesgNumFileId, "file_id"},
		{MesgNumUserProfile, "user_profile"},
		{MesgNumSession, "session"},
		{MesgNumLap, "lap"},
		{MesgNumRecord, "record"},
		{MesgNumEvent, "event"},
		{MesgNumDeviceInfo, "device_info"},
		{MesgNumActivity, "activity"},
		{MesgNumWorkout, "workout"},
		{MesgNumCourse, "course"},
		{MesgNumHrv, "hrv"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := MesgNumNames[tt.mesgNum]
			if !ok {
				t.Errorf("MesgNumNames[%d] not found", tt.mesgNum)
				return
			}
			if name != tt.expected {
				t.Errorf("MesgNumNames[%d] = %s, want %s", tt.mesgNum, name, tt.expected)
			}
		})
	}
}

func TestMesgNumInvalid(t *testing.T) {
	if MesgNumInvalid != 0xFFFF {
		t.Errorf("MesgNumInvalid = 0x%X, want 0xFFFF", MesgNumInvalid)
	}
}

func TestMesgNumCount(t *testing.T) {
	// Ensure we have a reasonable number of message types defined
	minExpectedMesgs := 50
	if len(MesgNumNames) < minExpectedMesgs {
		t.Errorf("MesgNumNames has %d entries, expected at least %d",
			len(MesgNumNames), minExpectedMesgs)
	}
}
