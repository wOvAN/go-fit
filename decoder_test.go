package fit

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

// Helper function to create a decoder with CRC checking disabled for testing
func newTestDecoder(data []byte) *Decoder {
	reader := bytes.NewReader(data)
	decoder := NewDecoder(reader)
	decoder.SetOptions(&DecoderOptions{
		EnableCRCCheck:      false, // Disable CRC for testing
		ExpandSubFields:     true,
		ExpandComponents:    true,
		ApplyScaleAndOffset: true,
	})
	return decoder
}

// SeekableBuffer wraps bytes.Buffer to support io.Seeker for testing
type SeekableBuffer struct {
	data []byte
	pos  int64
}

func NewSeekableBuffer() *SeekableBuffer {
	return &SeekableBuffer{data: make([]byte, 0)}
}

func (sb *SeekableBuffer) Write(p []byte) (n int, err error) {
	// Expand data if needed
	neededLen := sb.pos + int64(len(p))
	if neededLen > int64(len(sb.data)) {
		newData := make([]byte, neededLen)
		copy(newData, sb.data)
		sb.data = newData
	}
	copy(sb.data[sb.pos:], p)
	sb.pos += int64(len(p))
	return len(p), nil
}

func (sb *SeekableBuffer) Seek(offset int64, whence int) (int64, error) {
	var newPos int64
	switch whence {
	case 0: // io.SeekStart
		newPos = offset
	case 1: // io.SeekCurrent
		newPos = sb.pos + offset
	case 2: // io.SeekEnd
		newPos = int64(len(sb.data)) + offset
	}
	if newPos < 0 {
		return sb.pos, errors.New("negative position")
	}
	sb.pos = newPos
	return sb.pos, nil
}

func (sb *SeekableBuffer) Bytes() []byte {
	return sb.data
}

// Helper function to create a minimal valid FIT file
func createMinimalFitFile() []byte {
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{
		Type:         FileActivity,
		Manufacturer: ManufacturerGarmin,
		Product:      1,
		SerialNumber: 12345,
		TimeCreated:  NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)),
	})
	_ = encoder.Close()

	return buf.Bytes()
}

func TestDecoderDecodeHeader(t *testing.T) {
	data := createMinimalFitFile()
	decoder := newTestDecoder(data)

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}

	if fitFile.Header.Size != FileHeaderSize {
		t.Errorf("Header.Size = %d, want %d", fitFile.Header.Size, FileHeaderSize)
	}

	if fitFile.Header.DataType != ".FIT" {
		t.Errorf("Header.DataType = %q, want \".FIT\"", fitFile.Header.DataType)
	}
}

func TestDecoderDecodeFileId(t *testing.T) {
	data := createMinimalFitFile()
	decoder := newTestDecoder(data)

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}

	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d", fitFile.FileId.Type, FileActivity)
	}

	if fitFile.FileId.Manufacturer != ManufacturerGarmin {
		t.Errorf("FileId.Manufacturer = %d, want %d",
			fitFile.FileId.Manufacturer, ManufacturerGarmin)
	}

	if fitFile.FileId.SerialNumber != 12345 {
		t.Errorf("FileId.SerialNumber = %d, want 12345", fitFile.FileId.SerialNumber)
	}
}

func TestDecoderDecodeActivity(t *testing.T) {
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{Type: FileActivity})
	_ = encoder.Write(&ActivityMesg{
		Timestamp:      timestamp,
		TotalTimerTime: 3600000, // 1 hour in ms
		NumSessions:    1,
		Event:          EventActivity,
		EventType:      EventTypeStop,
	})
	_ = encoder.Close()

	decoder := newTestDecoder(buf.Bytes())

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.Activities) != 1 {
		t.Fatalf("Got %d activities, want 1", len(fitFile.Activities))
	}

	activity := fitFile.Activities[0]
	if activity.TotalTimerTime != 3600000 {
		t.Errorf("Activity.TotalTimerTime = %d, want 3600000", activity.TotalTimerTime)
	}
	if activity.NumSessions != 1 {
		t.Errorf("Activity.NumSessions = %d, want 1", activity.NumSessions)
	}
}

func TestDecoderDecodeRecords(t *testing.T) {
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{Type: FileActivity})

	// Write 5 records
	for i := range 5 {
		_ = encoder.Write(&RecordMesg{
			Timestamp:    timestamp + DateTime(i),
			PositionLat:  DegreesToSemicircles(37.7749 + float64(i)*0.0001),
			PositionLong: DegreesToSemicircles(-122.4194 + float64(i)*0.0001),
			HeartRate:    uint8(150 + i),
			Cadence:      uint8(90 + i),
			Speed:        uint16(8000 + i*100),
			Distance:     uint32(i * 1000),
			Power:        uint16(200 + i*10),
		})
	}
	_ = encoder.Close()

	decoder := newTestDecoder(buf.Bytes())

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.Records) != 5 {
		t.Fatalf("Got %d records, want 5", len(fitFile.Records))
	}

	// Verify first record
	rec := fitFile.Records[0]
	if rec.HeartRate != 150 {
		t.Errorf("Record[0].HeartRate = %d, want 150", rec.HeartRate)
	}

	// Verify last record
	rec = fitFile.Records[4]
	if rec.HeartRate != 154 {
		t.Errorf("Record[4].HeartRate = %d, want 154", rec.HeartRate)
	}
}

func TestDecoderDecodeSessions(t *testing.T) {
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{Type: FileActivity})
	_ = encoder.Write(&SessionMesg{
		MessageIndex:     0,
		Timestamp:        timestamp,
		Event:            EventSession,
		EventType:        EventTypeStop,
		StartTime:        timestamp - 3600,
		Sport:            SportCycling,
		SubSport:         SubSportRoad,
		TotalElapsedTime: 3600000,
		TotalTimerTime:   3500000,
		TotalDistance:    50000,
		TotalCalories:    1000,
		AvgSpeed:         8333,
		MaxSpeed:         12000,
		AvgHeartRate:     145,
		MaxHeartRate:     175,
		AvgCadence:       85,
		MaxCadence:       110,
		AvgPower:         200,
		MaxPower:         450,
		TotalAscent:      500,
		TotalDescent:     480,
		NumLaps:          5,
	})
	_ = encoder.Close()

	decoder := newTestDecoder(buf.Bytes())

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.Sessions) != 1 {
		t.Fatalf("Got %d sessions, want 1", len(fitFile.Sessions))
	}

	session := fitFile.Sessions[0]
	if session.Sport != SportCycling {
		t.Errorf("Session.Sport = %d, want %d", session.Sport, SportCycling)
	}
	if session.SubSport != SubSportRoad {
		t.Errorf("Session.SubSport = %d, want %d", session.SubSport, SubSportRoad)
	}
	if session.TotalDistance != 50000 {
		t.Errorf("Session.TotalDistance = %d, want 50000", session.TotalDistance)
	}
	if session.AvgHeartRate != 145 {
		t.Errorf("Session.AvgHeartRate = %d, want 145", session.AvgHeartRate)
	}
	if session.NumLaps != 5 {
		t.Errorf("Session.NumLaps = %d, want 5", session.NumLaps)
	}
}

func TestDecoderDecodeLaps(t *testing.T) {
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{Type: FileActivity})

	// Write 3 laps
	for i := range 3 {
		_ = encoder.Write(&LapMesg{
			MessageIndex:     uint16(i),
			Timestamp:        timestamp + DateTime(i*600),
			Event:            EventLap,
			EventType:        EventTypeStop,
			StartTime:        timestamp + DateTime(i*600),
			TotalElapsedTime: 600000,
			TotalTimerTime:   590000,
			TotalDistance:    10000,
			AvgHeartRate:     uint8(140 + i*5),
			LapTrigger:       LapTriggerDistance,
		})
	}
	_ = encoder.Close()

	decoder := newTestDecoder(buf.Bytes())

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.Laps) != 3 {
		t.Fatalf("Got %d laps, want 3", len(fitFile.Laps))
	}

	// Verify lap data
	for i, lap := range fitFile.Laps {
		expectedHR := uint8(140 + i*5)
		if lap.AvgHeartRate != expectedHR {
			t.Errorf("Lap[%d].AvgHeartRate = %d, want %d", i, lap.AvgHeartRate, expectedHR)
		}
	}
}

func TestDecoderDecodeEvents(t *testing.T) {
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{Type: FileActivity})
	_ = encoder.Write(&EventMesg{
		Timestamp: timestamp,
		Event:     EventTimer,
		EventType: EventTypeStart,
	})
	_ = encoder.Write(&EventMesg{
		Timestamp: timestamp + 3600,
		Event:     EventTimer,
		EventType: EventTypeStop,
	})
	_ = encoder.Close()

	decoder := newTestDecoder(buf.Bytes())

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.Events) != 2 {
		t.Fatalf("Got %d events, want 2", len(fitFile.Events))
	}

	// Verify start event
	if fitFile.Events[0].Event != EventTimer {
		t.Errorf("Event[0].Event = %d, want %d", fitFile.Events[0].Event, EventTimer)
	}
	if fitFile.Events[0].EventType != EventTypeStart {
		t.Errorf("Event[0].EventType = %d, want %d", fitFile.Events[0].EventType, EventTypeStart)
	}

	// Verify stop event
	if fitFile.Events[1].EventType != EventTypeStop {
		t.Errorf("Event[1].EventType = %d, want %d", fitFile.Events[1].EventType, EventTypeStop)
	}
}

func TestDecoderInvalidData(t *testing.T) {
	// Test with invalid header
	invalidData := []byte{0x00, 0x00, 0x00, 0x00}
	reader := bytes.NewReader(invalidData)
	decoder := NewDecoder(reader)

	_, err := decoder.Decode()
	if err == nil {
		t.Error("Expected error for invalid data, got nil")
	}
}

func TestDecoderEmptyData(t *testing.T) {
	reader := bytes.NewReader([]byte{})
	decoder := NewDecoder(reader)

	_, err := decoder.Decode()
	if err == nil {
		t.Error("Expected error for empty data, got nil")
	}
}

func TestDecoderWithListener(t *testing.T) {
	data := createMinimalFitFile()
	decoder := newTestDecoder(data)

	messageCount := 0
	decoder.SetMesgListener(func(mesgNum MesgNum, mesg Message) {
		messageCount++
	})

	_, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if messageCount == 0 {
		t.Error("Message listener was not called")
	}
}

func TestDecoderRoundTrip(t *testing.T) {
	// Create a complete activity file
	buf := NewSeekableBuffer()
	encoder := NewEncoder(buf)

	timestamp := NewDateTime(time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC))
	lat := DegreesToSemicircles(37.7749)
	lon := DegreesToSemicircles(-122.4194)

	_ = encoder.Open()

	_ = encoder.Write(&FileIdMesg{
		Type:         FileActivity,
		Manufacturer: ManufacturerGarmin,
		Product:      3570,
		SerialNumber: 3987654321,
		TimeCreated:  timestamp,
	})

	_ = encoder.Write(&EventMesg{
		Timestamp: timestamp,
		Event:     EventTimer,
		EventType: EventTypeStart,
	})

	// Write some records
	for i := range 10 {
		_ = encoder.Write(&RecordMesg{
			Timestamp:    timestamp + DateTime(i),
			PositionLat:  lat + int32(i*100),
			PositionLong: lon + int32(i*100),
			HeartRate:    uint8(140 + i),
			Cadence:      85,
			Speed:        8500,
			Power:        220,
			Distance:     uint32(i * 850),
			Altitude:     3500,
		})
	}

	_ = encoder.Write(&LapMesg{
		MessageIndex:   0,
		Timestamp:      timestamp + 10,
		Event:          EventLap,
		EventType:      EventTypeStop,
		TotalTimerTime: 10000,
		TotalDistance:  8500,
		AvgHeartRate:   145,
	})

	_ = encoder.Write(&SessionMesg{
		MessageIndex:   0,
		Timestamp:      timestamp + 10,
		Event:          EventSession,
		EventType:      EventTypeStop,
		Sport:          SportCycling,
		TotalTimerTime: 10000,
		TotalDistance:  8500,
		AvgHeartRate:   145,
		NumLaps:        1,
	})

	_ = encoder.Write(&ActivityMesg{
		Timestamp:      timestamp + 10,
		TotalTimerTime: 10000,
		NumSessions:    1,
		Event:          EventActivity,
		EventType:      EventTypeStop,
	})

	_ = encoder.Close()

	// Decode the file
	decoder := newTestDecoder(buf.Bytes())

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Verify all components
	if fitFile.FileId == nil {
		t.Error("FileId is nil")
	} else {
		if fitFile.FileId.Type != FileActivity {
			t.Errorf("FileId.Type = %d, want %d", fitFile.FileId.Type, FileActivity)
		}
		if fitFile.FileId.SerialNumber != 3987654321 {
			t.Errorf("FileId.SerialNumber = %d, want 3987654321", fitFile.FileId.SerialNumber)
		}
	}

	if len(fitFile.Records) != 10 {
		t.Errorf("Records count = %d, want 10", len(fitFile.Records))
	}

	if len(fitFile.Laps) != 1 {
		t.Errorf("Laps count = %d, want 1", len(fitFile.Laps))
	}

	if len(fitFile.Sessions) != 1 {
		t.Errorf("Sessions count = %d, want 1", len(fitFile.Sessions))
	}

	if len(fitFile.Activities) != 1 {
		t.Errorf("Activities count = %d, want 1", len(fitFile.Activities))
	}

	// Verify record data integrity
	if len(fitFile.Records) > 0 {
		rec := fitFile.Records[0]
		if rec.HeartRate != 140 {
			t.Errorf("Record[0].HeartRate = %d, want 140", rec.HeartRate)
		}
	}
}

func TestDecoderExpandComponents(t *testing.T) {
	// Test the component expansion helper functions

	// Test toInt64
	if toInt64(int8(-5)) != -5 {
		t.Error("toInt64(int8) failed")
	}
	if toInt64(uint16(1000)) != 1000 {
		t.Error("toInt64(uint16) failed")
	}
	if toInt64(uint32(12345678)) != 12345678 {
		t.Error("toInt64(uint32) failed")
	}

	// Test toUint64
	if toUint64(uint8(255)) != 255 {
		t.Error("toUint64(uint8) failed")
	}
	if toUint64(uint32(0xFFFFFFFF)) != 0xFFFFFFFF {
		t.Error("toUint64(uint32) failed")
	}
	if toUint64([]byte{0x12, 0x34, 0x56}) != 0x563412 {
		t.Errorf("toUint64([]byte) failed, got %x", toUint64([]byte{0x12, 0x34, 0x56}))
	}

	// Test isInvalidValue
	if !isInvalidValue(uint8(0xFF)) {
		t.Error("isInvalidValue(uint8 0xFF) should be true")
	}
	if !isInvalidValue(uint16(0xFFFF)) {
		t.Error("isInvalidValue(uint16 0xFFFF) should be true")
	}
	if !isInvalidValue(uint32(0xFFFFFFFF)) {
		t.Error("isInvalidValue(uint32 0xFFFFFFFF) should be true")
	}
	if isInvalidValue(uint8(100)) {
		t.Error("isInvalidValue(uint8 100) should be false")
	}
	if isInvalidValue(uint16(1000)) {
		t.Error("isInvalidValue(uint16 1000) should be false")
	}
}

func TestDecoderExpandComponentsIntegration(t *testing.T) {
	// Create a generic message with compressed_speed_distance data
	g := &GenericMessage{
		MesgNum: MesgNumRecord,
		Fields:  make(map[uint8]*Field),
	}

	// Pack: speed=1000 (10 m/s at scale 100), distance=160 (10 m at scale 16)
	// Value = 160 << 12 | 1000 = 656360
	packedValue := uint32(160<<12 | 1000)
	g.Fields[RecordFieldCompressedSpeedDistance] = &Field{
		Num:      RecordFieldCompressedSpeedDistance,
		Value:    []byte{byte(packedValue), byte(packedValue >> 8), byte(packedValue >> 16)},
		RawValue: []byte{byte(packedValue), byte(packedValue >> 8), byte(packedValue >> 16)},
	}

	// Create a decoder
	decoder := NewDecoder(bytes.NewReader(nil))
	decoder.SetOptions(&DecoderOptions{
		ExpandComponents: true,
	})

	// Expand components
	decoder.expandComponents(g)

	// Check that speed field was added
	speedField, hasSpeed := g.Fields[RecordFieldSpeed]
	if !hasSpeed {
		t.Fatal("Expected speed field to be expanded")
	}

	// Speed should be 1000 / 100 = 10 m/s
	speedVal, ok := speedField.Value.(float64)
	if !ok {
		t.Errorf("Expected speed to be float64, got %T", speedField.Value)
	} else if speedVal != 10.0 {
		t.Errorf("Expected speed 10.0, got %f", speedVal)
	}

	// Check distance field
	distField, hasDist := g.Fields[RecordFieldDistance]
	if !hasDist {
		t.Fatal("Expected distance field to be expanded")
	}

	// Distance should be 160 / 16 = 10 m
	distVal, ok := distField.Value.(float64)
	if !ok {
		t.Errorf("Expected distance to be float64, got %T", distField.Value)
	} else if distVal != 10.0 {
		t.Errorf("Expected distance 10.0, got %f", distVal)
	}
}
