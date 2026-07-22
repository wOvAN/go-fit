package fit

import (
	"testing"
)

func TestFileType(t *testing.T) {
	tests := []struct {
		file     File
		expected string
	}{
		{FileDevice, "device"},
		{FileActivity, "activity"},
		{FileWorkout, "workout"},
		{FileCourse, "course"},
		{FileSettings, "settings"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := FileNames[tt.file]
			if !ok {
				t.Errorf("FileNames[%d] not found", tt.file)
				return
			}
			if name != tt.expected {
				t.Errorf("FileNames[%d] = %s, want %s", tt.file, name, tt.expected)
			}
		})
	}
}

func TestManufacturer(t *testing.T) {
	tests := []struct {
		manufacturer Manufacturer
		expected     string
	}{
		{ManufacturerGarmin, "garmin"},
		{ManufacturerSuunto, "suunto"},
		{ManufacturerWahooFitness, "wahoo_fitness"},
		{ManufacturerZwift, "zwift"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := ManufacturerNames[tt.manufacturer]
			if !ok {
				t.Errorf("ManufacturerNames[%d] not found", tt.manufacturer)
				return
			}
			if name != tt.expected {
				t.Errorf("ManufacturerNames[%d] = %s, want %s", tt.manufacturer, name, tt.expected)
			}
		})
	}
}

func TestSport(t *testing.T) {
	tests := []struct {
		sport    Sport
		expected string
	}{
		{SportGeneric, "generic"},
		{SportRunning, "running"},
		{SportCycling, "cycling"},
		{SportSwimming, "swimming"},
		{SportHiking, "hiking"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := SportNames[tt.sport]
			if !ok {
				t.Errorf("SportNames[%d] not found", tt.sport)
				return
			}
			if name != tt.expected {
				t.Errorf("SportNames[%d] = %s, want %s", tt.sport, name, tt.expected)
			}
		})
	}
}

func TestSubSport(t *testing.T) {
	tests := []struct {
		subSport SubSport
		expected string
	}{
		{SubSportGeneric, "generic"},
		{SubSportTreadmill, "treadmill"},
		{SubSportRoad, "road"},
		{SubSportMountain, "mountain"},
		{SubSportLapSwimming, "lap_swimming"},
		{SubSportOpenWater, "open_water"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := SubSportNames[tt.subSport]
			if !ok {
				t.Errorf("SubSportNames[%d] not found", tt.subSport)
				return
			}
			if name != tt.expected {
				t.Errorf("SubSportNames[%d] = %s, want %s", tt.subSport, name, tt.expected)
			}
		})
	}
}

func TestEvent(t *testing.T) {
	tests := []struct {
		event    Event
		expected string
	}{
		{EventTimer, "timer"},
		{EventSession, "session"},
		{EventLap, "lap"},
		{EventActivity, "activity"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := EventNames[tt.event]
			if !ok {
				t.Errorf("EventNames[%d] not found", tt.event)
				return
			}
			if name != tt.expected {
				t.Errorf("EventNames[%d] = %s, want %s", tt.event, name, tt.expected)
			}
		})
	}
}

func TestEventType(t *testing.T) {
	tests := []struct {
		eventType EventType
		expected  string
	}{
		{EventTypeStart, "start"},
		{EventTypeStop, "stop"},
		{EventTypeMarker, "marker"},
		{EventTypeStopAll, "stop_all"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			name, ok := EventTypeNames[tt.eventType]
			if !ok {
				t.Errorf("EventTypeNames[%d] not found", tt.eventType)
				return
			}
			if name != tt.expected {
				t.Errorf("EventTypeNames[%d] = %s, want %s", tt.eventType, name, tt.expected)
			}
		})
	}
}

func TestInvalidValues(t *testing.T) {
	// Test that invalid values are properly defined
	if FileInvalid != 0xFF {
		t.Errorf("FileInvalid = 0x%X, want 0xFF", FileInvalid)
	}
	if ManufacturerInvalid != 0xFFFF {
		t.Errorf("ManufacturerInvalid = 0x%X, want 0xFFFF", ManufacturerInvalid)
	}
	if SportInvalid != 0xFF {
		t.Errorf("SportInvalid = 0x%X, want 0xFF", SportInvalid)
	}
	if SubSportInvalid != 0xFF {
		t.Errorf("SubSportInvalid = 0x%X, want 0xFF", SubSportInvalid)
	}
	if EventInvalid != 0xFF {
		t.Errorf("EventInvalid = 0x%X, want 0xFF", EventInvalid)
	}
	if EventTypeInvalid != 0xFF {
		t.Errorf("EventTypeInvalid = 0x%X, want 0xFF", EventTypeInvalid)
	}
}
