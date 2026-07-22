package fit

import (
	"testing"
)

func TestFileIdMesgGetMesgNum(t *testing.T) {
	mesg := &FileIdMesg{}
	if mesg.GetMesgNum() != MesgNumFileId {
		t.Errorf("FileIdMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumFileId)
	}
}

func TestRecordMesgGetMesgNum(t *testing.T) {
	mesg := &RecordMesg{}
	if mesg.GetMesgNum() != MesgNumRecord {
		t.Errorf("RecordMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumRecord)
	}
}

func TestSessionMesgGetMesgNum(t *testing.T) {
	mesg := &SessionMesg{}
	if mesg.GetMesgNum() != MesgNumSession {
		t.Errorf("SessionMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumSession)
	}
}

func TestLapMesgGetMesgNum(t *testing.T) {
	mesg := &LapMesg{}
	if mesg.GetMesgNum() != MesgNumLap {
		t.Errorf("LapMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumLap)
	}
}

func TestActivityMesgGetMesgNum(t *testing.T) {
	mesg := &ActivityMesg{}
	if mesg.GetMesgNum() != MesgNumActivity {
		t.Errorf("ActivityMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumActivity)
	}
}

func TestEventMesgGetMesgNum(t *testing.T) {
	mesg := &EventMesg{}
	if mesg.GetMesgNum() != MesgNumEvent {
		t.Errorf("EventMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumEvent)
	}
}

func TestDeviceInfoMesgGetMesgNum(t *testing.T) {
	mesg := &DeviceInfoMesg{}
	if mesg.GetMesgNum() != MesgNumDeviceInfo {
		t.Errorf("DeviceInfoMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumDeviceInfo)
	}
}

func TestRecordMesgGetPositionLat(t *testing.T) {
	mesg := &RecordMesg{
		PositionLat: DegreesToSemicircles(37.7749),
	}

	lat := mesg.GetPositionLatDegrees()
	expected := 37.7749

	// Allow small floating point tolerance
	if lat < expected-0.0001 || lat > expected+0.0001 {
		t.Errorf("GetPositionLatDegrees() = %f, want ~%f", lat, expected)
	}
}

func TestRecordMesgGetPositionLong(t *testing.T) {
	mesg := &RecordMesg{
		PositionLong: DegreesToSemicircles(-122.4194),
	}

	lon := mesg.GetPositionLongDegrees()
	expected := -122.4194

	if lon < expected-0.0001 || lon > expected+0.0001 {
		t.Errorf("GetPositionLongDegrees() = %f, want ~%f", lon, expected)
	}
}

func TestRecordMesgGetAltitude(t *testing.T) {
	// Altitude = 200m -> scaled = (200 + 500) * 5 = 3500
	mesg := &RecordMesg{
		Altitude: 3500,
	}

	alt := mesg.GetAltitudeScaled()
	expected := 200.0

	if alt < expected-0.1 || alt > expected+0.1 {
		t.Errorf("GetAltitudeScaled() = %f, want %f", alt, expected)
	}
}

func TestRecordMesgGetSpeed(t *testing.T) {
	// Speed = 8.333 m/s -> raw = 8333
	mesg := &RecordMesg{
		Speed: 8333,
	}

	speed := mesg.GetSpeedScaled()
	expected := 8.333

	if speed < expected-0.001 || speed > expected+0.001 {
		t.Errorf("GetSpeedScaled() = %f, want %f", speed, expected)
	}
}

func TestRecordMesgGetDistance(t *testing.T) {
	// Distance = 1234.56m -> raw = 123456 (in centimeters * 100)
	mesg := &RecordMesg{
		Distance: 123456,
	}

	dist := mesg.GetDistanceScaled()
	expected := 1234.56

	if dist < expected-0.01 || dist > expected+0.01 {
		t.Errorf("GetDistanceScaled() = %f, want %f", dist, expected)
	}
}

func TestSessionMesgGetStartPosition(t *testing.T) {
	lat := DegreesToSemicircles(40.7128)
	lon := DegreesToSemicircles(-74.0060)

	mesg := &SessionMesg{
		StartPositionLat:  lat,
		StartPositionLong: lon,
	}

	gotLat := mesg.GetStartPositionLatDegrees()
	gotLon := mesg.GetStartPositionLongDegrees()

	if gotLat < 40.7127 || gotLat > 40.7129 {
		t.Errorf("GetStartPositionLatDegrees() = %f, want ~40.7128", gotLat)
	}
	if gotLon < -74.0061 || gotLon > -74.0059 {
		t.Errorf("GetStartPositionLongDegrees() = %f, want ~-74.0060", gotLon)
	}
}

func TestGenericMessageFields(t *testing.T) {
	mesg := &GenericMessage{
		MesgNum: MesgNumRecord,
		Fields: map[uint8]*Field{
			253: {Num: 253, Name: "timestamp", Value: uint32(1000)},
			0:   {Num: 0, Name: "position_lat", Value: int32(451435770)},
			3:   {Num: 3, Name: "heart_rate", Value: uint8(150)},
		},
	}

	if mesg.GetMesgNum() != MesgNumRecord {
		t.Errorf("GenericMessage.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumRecord)
	}

	// Check field access
	if ts := mesg.GetField(253); ts != nil {
		if ts.Value.(uint32) != 1000 {
			t.Errorf("Fields[253] = %v, want 1000", ts.Value)
		}
	} else {
		t.Error("Fields[253] not found")
	}

	if hr := mesg.GetField(3); hr != nil {
		if hr.Value.(uint8) != 150 {
			t.Errorf("Fields[3] = %v, want 150", hr.Value)
		}
	} else {
		t.Error("Fields[3] not found")
	}
}

func TestMessageInterface(t *testing.T) {
	// Verify that all message types implement the Message interface
	var _ Message = &FileIdMesg{}
	var _ Message = &RecordMesg{}
	var _ Message = &SessionMesg{}
	var _ Message = &LapMesg{}
	var _ Message = &ActivityMesg{}
	var _ Message = &EventMesg{}
	var _ Message = &DeviceInfoMesg{}
	var _ Message = &UserProfileMesg{}
	var _ Message = &SportMesg{}
	var _ Message = &HrvMesg{}
	var _ Message = &GenericMessage{}
}

func TestHrvMesgTime(t *testing.T) {
	mesg := &HrvMesg{
		Time: []uint16{800, 850, 820, 810, 830},
	}

	if mesg.GetMesgNum() != MesgNumHrv {
		t.Errorf("HrvMesg.GetMesgNum() = %d, want %d", mesg.GetMesgNum(), MesgNumHrv)
	}

	if len(mesg.Time) != 5 {
		t.Errorf("HrvMesg.Time length = %d, want 5", len(mesg.Time))
	}

	// First interval should be 800ms
	if mesg.Time[0] != 800 {
		t.Errorf("HrvMesg.Time[0] = %d, want 800", mesg.Time[0])
	}
}

func TestFieldDefinition(t *testing.T) {
	fd := FieldDefinition{
		FieldDefNum: 0,
		Size:        4,
		BaseType:    BaseTypeSint32,
	}

	if fd.FieldDefNum != 0 {
		t.Errorf("FieldDefinition.FieldDefNum = %d, want 0", fd.FieldDefNum)
	}
	if fd.Size != 4 {
		t.Errorf("FieldDefinition.Size = %d, want 4", fd.Size)
	}
	if fd.BaseType != BaseTypeSint32 {
		t.Errorf("FieldDefinition.BaseType = 0x%02X, want 0x%02X", fd.BaseType, BaseTypeSint32)
	}
}

func TestMessageDefinition(t *testing.T) {
	md := MessageDefinition{
		LocalMesgNum:  0,
		Architecture:  ArchEndianLittle,
		GlobalMesgNum: MesgNumRecord,
		NumFields:     4,
		FieldDefinitions: []FieldDefinition{
			{FieldDefNum: 253, Size: 4, BaseType: BaseTypeUint32},
			{FieldDefNum: 0, Size: 4, BaseType: BaseTypeSint32},
			{FieldDefNum: 1, Size: 4, BaseType: BaseTypeSint32},
			{FieldDefNum: 3, Size: 1, BaseType: BaseTypeUint8},
		},
	}

	if md.GlobalMesgNum != MesgNumRecord {
		t.Errorf("MessageDefinition.GlobalMesgNum = %d, want %d",
			md.GlobalMesgNum, MesgNumRecord)
	}

	if len(md.FieldDefinitions) != 4 {
		t.Errorf("MessageDefinition.FieldDefinitions length = %d, want 4", len(md.FieldDefinitions))
	}

	// Calculate message size
	var size uint8
	for _, f := range md.FieldDefinitions {
		size += f.Size
	}
	if size != 13 {
		t.Errorf("Total field size = %d, want 13", size)
	}
}
