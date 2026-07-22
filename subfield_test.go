package fit

import (
	"testing"
)

func TestSubfieldCanMesgSupport(t *testing.T) {
	// Create a subfield that activates when event field equals Timer
	subfield := Subfield{
		Name: "timer_trigger",
		Type: BaseTypeEnum,
		RefMaps: []SubfieldMap{
			{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventTimer)},
		},
	}

	// Test when reference field matches
	getFieldValue := func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventTimer), true
		}
		return 0, false
	}
	if !subfield.CanMesgSupport(getFieldValue) {
		t.Error("Expected subfield to be supported when event=timer")
	}

	// Test when reference field doesn't match
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventCoursePoint), true
		}
		return 0, false
	}
	if subfield.CanMesgSupport(getFieldValue) {
		t.Error("Expected subfield to NOT be supported when event=course_point")
	}

	// Test when reference field is not present
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		return 0, false
	}
	if subfield.CanMesgSupport(getFieldValue) {
		t.Error("Expected subfield to NOT be supported when event field is missing")
	}
}

func TestSubfieldMultipleRefMaps(t *testing.T) {
	// Create a subfield with multiple RefMaps (OR logic)
	subfield := Subfield{
		Name: "gear_change_data",
		Type: BaseTypeUint32,
		RefMaps: []SubfieldMap{
			{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventFrontGearChange)},
			{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventRearGearChange)},
		},
	}

	// Test front gear change
	getFieldValue := func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventFrontGearChange), true
		}
		return 0, false
	}
	if !subfield.CanMesgSupport(getFieldValue) {
		t.Error("Expected subfield to be supported for front gear change")
	}

	// Test rear gear change
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventRearGearChange), true
		}
		return 0, false
	}
	if !subfield.CanMesgSupport(getFieldValue) {
		t.Error("Expected subfield to be supported for rear gear change")
	}

	// Test other event type
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventTimer), true
		}
		return 0, false
	}
	if subfield.CanMesgSupport(getFieldValue) {
		t.Error("Expected subfield to NOT be supported for timer event")
	}
}

func TestGetActiveSubfieldIndex(t *testing.T) {
	// Create a field profile with multiple subfields
	fieldProfile := FieldProfile{
		Num:  EventFieldData,
		Name: "data",
		Type: BaseTypeUint32,
		Subfields: []Subfield{
			{
				Name:    "timer_trigger",
				Type:    BaseTypeEnum,
				RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventTimer)}},
			},
			{
				Name:    "course_point_index",
				Type:    BaseTypeUint16,
				RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventCoursePoint)}},
			},
			{
				Name:    "battery_level",
				Type:    BaseTypeUint16,
				Scale:   1000,
				Units:   "V",
				RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventBattery)}},
			},
		},
	}

	tests := []struct {
		name          string
		eventValue    int64
		expectedIndex int
	}{
		{"Timer event", int64(EventTimer), 0},
		{"Course point event", int64(EventCoursePoint), 1},
		{"Battery event", int64(EventBattery), 2},
		{"Unknown event", int64(EventUserMarker), SubfieldIndexMainField},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getFieldValue := func(fieldNum uint8) (int64, bool) {
				if fieldNum == EventFieldEvent {
					return tt.eventValue, true
				}
				return 0, false
			}
			index := GetActiveSubfieldIndex(&fieldProfile, getFieldValue)
			if index != tt.expectedIndex {
				t.Errorf("Expected index %d, got %d", tt.expectedIndex, index)
			}
		})
	}
}

func TestGetActiveSubfield(t *testing.T) {
	fieldProfile := FieldProfile{
		Num:  EventFieldData,
		Name: "data",
		Type: BaseTypeUint32,
		Subfields: []Subfield{
			{
				Name:    "timer_trigger",
				Type:    BaseTypeEnum,
				RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventTimer)}},
			},
			{
				Name:    "battery_level",
				Type:    BaseTypeUint16,
				Scale:   1000,
				Units:   "V",
				RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventBattery)}},
			},
		},
	}

	// Test getting battery_level subfield
	getFieldValue := func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventBattery), true
		}
		return 0, false
	}
	subfield := GetActiveSubfield(&fieldProfile, getFieldValue)
	if subfield == nil {
		t.Fatal("Expected to get a subfield")
	}
	if subfield.Name != "battery_level" {
		t.Errorf("Expected battery_level, got %s", subfield.Name)
	}
	if subfield.Scale != 1000 {
		t.Errorf("Expected scale 1000, got %f", subfield.Scale)
	}

	// Test no subfield match
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		if fieldNum == EventFieldEvent {
			return int64(EventUserMarker), true
		}
		return 0, false
	}
	subfield = GetActiveSubfield(&fieldProfile, getFieldValue)
	if subfield != nil {
		t.Error("Expected nil subfield for user marker event")
	}
}

func TestExpandComponents(t *testing.T) {
	// Test compressed_speed_distance expansion
	// Value: 12 bits speed (0-4095), 12 bits distance (0-4095)
	components := []FieldComponent{
		{FieldNum: RecordFieldSpeed, Bits: 12, Scale: 100, Offset: 0},
		{FieldNum: RecordFieldDistance, Bits: 12, Scale: 16, Offset: 0},
	}

	// Pack: speed=1000 (10 m/s raw), distance=160 (10 m raw)
	// Value = 160 << 12 | 1000 = 655360 + 1000 = 656360
	speedRaw := uint64(1000)
	distRaw := uint64(160)
	packedValue := (distRaw << 12) | speedRaw

	result := ExpandComponents(packedValue, components)

	// Speed: 1000 / 100 = 10 m/s
	if speed, ok := result[RecordFieldSpeed]; !ok {
		t.Error("Expected speed field in result")
	} else if speed != 10.0 {
		t.Errorf("Expected speed 10.0, got %f", speed)
	}

	// Distance: 160 / 16 = 10 m
	if dist, ok := result[RecordFieldDistance]; !ok {
		t.Error("Expected distance field in result")
	} else if dist != 10.0 {
		t.Errorf("Expected distance 10.0, got %f", dist)
	}
}

func TestExpandComponentsGearChange(t *testing.T) {
	// Test gear_change_data expansion (4 x 8-bit values)
	components := []FieldComponent{
		{FieldNum: 253, Bits: 8, Scale: 1}, // rear_gear_num
		{FieldNum: 252, Bits: 8, Scale: 1}, // rear_gear
		{FieldNum: 251, Bits: 8, Scale: 1}, // front_gear_num
		{FieldNum: 250, Bits: 8, Scale: 1}, // front_gear
	}

	// Pack: rear_gear_num=11, rear_gear=28, front_gear_num=2, front_gear=50
	value := uint64(11) | (uint64(28) << 8) | (uint64(2) << 16) | (uint64(50) << 24)

	result := ExpandComponents(value, components)

	if result[253] != 11 {
		t.Errorf("Expected rear_gear_num 11, got %f", result[253])
	}
	if result[252] != 28 {
		t.Errorf("Expected rear_gear 28, got %f", result[252])
	}
	if result[251] != 2 {
		t.Errorf("Expected front_gear_num 2, got %f", result[251])
	}
	if result[250] != 50 {
		t.Errorf("Expected front_gear 50, got %f", result[250])
	}
}

func TestGetScaleOffset(t *testing.T) {
	fieldProfile := FieldProfile{
		Num:    RecordFieldAltitude,
		Name:   "altitude",
		Type:   BaseTypeUint16,
		Scale:  5,
		Offset: 500,
		Subfields: []Subfield{
			{
				Name:    "enhanced_altitude",
				Type:    BaseTypeUint32,
				Scale:   10,
				Offset:  1000,
				RefMaps: []SubfieldMap{{RefFieldNum: 100, RefFieldValue: 1}},
			},
		},
	}

	// Test main field scale/offset
	getFieldValue := func(fieldNum uint8) (int64, bool) {
		return 0, false
	}
	scale, offset := GetScaleOffset(&fieldProfile, getFieldValue)
	if scale != 5 {
		t.Errorf("Expected scale 5, got %f", scale)
	}
	if offset != 500 {
		t.Errorf("Expected offset 500, got %f", offset)
	}

	// Test subfield scale/offset
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		if fieldNum == 100 {
			return 1, true
		}
		return 0, false
	}
	scale, offset = GetScaleOffset(&fieldProfile, getFieldValue)
	if scale != 10 {
		t.Errorf("Expected scale 10, got %f", scale)
	}
	if offset != 1000 {
		t.Errorf("Expected offset 1000, got %f", offset)
	}
}

func TestDefaultProfile(t *testing.T) {
	// Test that DefaultProfile is initialized correctly
	if DefaultProfile == nil {
		t.Fatal("DefaultProfile should not be nil")
	}

	// Test Event message profile
	eventProfile, ok := DefaultProfile.Messages[MesgNumEvent]
	if !ok {
		t.Fatal("Event message profile should exist")
	}
	if eventProfile.Name != "event" {
		t.Errorf("Expected 'event', got '%s'", eventProfile.Name)
	}

	// Test data field has subfields
	dataField, ok := eventProfile.Fields[EventFieldData]
	if !ok {
		t.Fatal("Event data field should exist")
	}
	if len(dataField.Subfields) == 0 {
		t.Error("Event data field should have subfields")
	}

	// Test Record message profile
	recordProfile, ok := DefaultProfile.Messages[MesgNumRecord]
	if !ok {
		t.Fatal("Record message profile should exist")
	}

	// Test compressed_speed_distance has components
	compField, ok := recordProfile.Fields[RecordFieldCompressedSpeedDistance]
	if !ok {
		t.Fatal("compressed_speed_distance field should exist")
	}
	if len(compField.Components) != 2 {
		t.Errorf("Expected 2 components, got %d", len(compField.Components))
	}
}

func TestDeviceInfoProductSubfield(t *testing.T) {
	deviceInfoProfile, ok := DefaultProfile.Messages[MesgNumDeviceInfo]
	if !ok {
		t.Fatal("DeviceInfo message profile should exist")
	}

	productField, ok := deviceInfoProfile.Fields[DeviceInfoFieldProduct]
	if !ok {
		t.Fatal("product field should exist")
	}

	// Should have garmin_product subfield
	if len(productField.Subfields) == 0 {
		t.Fatal("product field should have subfields")
	}

	garminProduct := productField.Subfields[0]
	if garminProduct.Name != "garmin_product" {
		t.Errorf("Expected garmin_product, got %s", garminProduct.Name)
	}

	// Test that garmin_product activates for Garmin manufacturer
	getFieldValue := func(fieldNum uint8) (int64, bool) {
		if fieldNum == DeviceInfoFieldManufacturer {
			return int64(ManufacturerGarmin), true
		}
		return 0, false
	}
	if !garminProduct.CanMesgSupport(getFieldValue) {
		t.Error("garmin_product should be supported for Garmin manufacturer")
	}

	// Test that garmin_product doesn't activate for other manufacturers
	getFieldValue = func(fieldNum uint8) (int64, bool) {
		if fieldNum == DeviceInfoFieldManufacturer {
			return int64(ManufacturerWahooFitness), true
		}
		return 0, false
	}
	if garminProduct.CanMesgSupport(getFieldValue) {
		t.Error("garmin_product should NOT be supported for Wahoo manufacturer")
	}
}
