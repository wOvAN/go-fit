package fit

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

// SeekableBuffer wraps bytes.Buffer to support io.Seeker for testing
type seekableBuffer struct {
	data []byte
	pos  int64
}

func newSeekableBuffer() *seekableBuffer {
	return &seekableBuffer{data: make([]byte, 0)}
}

func (sb *seekableBuffer) Write(p []byte) (n int, err error) {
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

func (sb *seekableBuffer) Seek(offset int64, whence int) (int64, error) {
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

func (sb *seekableBuffer) Bytes() []byte {
	return sb.data
}

func (sb *seekableBuffer) Len() int {
	return len(sb.data)
}

func TestEncoderOpenClose(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	// Open should succeed
	if err := encoder.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Double open should fail
	if err := encoder.Open(); err != ErrEncoderAlreadyOpen {
		t.Errorf("Double Open = %v, want ErrEncoderAlreadyOpen", err)
	}

	// Close should succeed
	if err := encoder.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Write after close should fail
	mesg := &FileIdMesg{Type: FileActivity}
	if err := encoder.Write(mesg); err != ErrEncoderNotOpen {
		t.Errorf("Write after Close = %v, want ErrEncoderNotOpen", err)
	}
}

func TestEncoderWriteFileId(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	if err := encoder.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Write a FileId message
	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))
	mesg := &FileIdMesg{
		Type:         FileActivity,
		Manufacturer: ManufacturerGarmin,
		Product:      1234,
		SerialNumber: 12345678,
		TimeCreated:  timestamp,
	}

	if err := encoder.Write(mesg); err != nil {
		t.Fatalf("Write FileIdMesg failed: %v", err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Verify the output is not empty and starts with a valid header
	data := buf.Bytes()
	if len(data) < FileHeaderSize {
		t.Fatalf("Output too short: %d bytes", len(data))
	}

	// Check header size
	if data[0] != FileHeaderSize {
		t.Errorf("Header size = %d, want %d", data[0], FileHeaderSize)
	}

	// Check data type signature ".FIT"
	if string(data[8:12]) != ".FIT" {
		t.Errorf("Data type = %q, want \".FIT\"", string(data[8:12]))
	}
}

func TestEncoderWriteRecord(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	if err := encoder.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Write FileId first (required)
	fileId := &FileIdMesg{
		Type:         FileActivity,
		Manufacturer: ManufacturerGarmin,
	}
	if err := encoder.Write(fileId); err != nil {
		t.Fatalf("Write FileIdMesg failed: %v", err)
	}

	// Write a Record message
	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))
	record := &RecordMesg{
		Timestamp:    timestamp,
		PositionLat:  DegreesToSemicircles(37.7749),
		PositionLong: DegreesToSemicircles(-122.4194),
		Altitude:     3500, // (3500/5) - 500 = 200m
		HeartRate:    150,
		Cadence:      90,
		Speed:        8333, // ~30 km/h
		Power:        250,
		Distance:     1000,
		Temperature:  20,
	}

	if err := encoder.Write(record); err != nil {
		t.Fatalf("Write RecordMesg failed: %v", err)
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Verify output has content
	if buf.Len() < FileHeaderSize+20 {
		t.Errorf("Output too short for header + messages: %d bytes", buf.Len())
	}
}

func TestEncoderMultipleRecords(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	if err := encoder.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Write FileId
	fileId := &FileIdMesg{Type: FileActivity}
	_ = encoder.Write(fileId)

	// Write multiple records
	baseTimestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))
	numRecords := 10

	for i := range numRecords {
		record := &RecordMesg{
			Timestamp: baseTimestamp + DateTime(i),
			HeartRate: uint8(150 + i),
			Distance:  uint32(i * 1000),
		}
		if err := encoder.Write(record); err != nil {
			t.Fatalf("Write RecordMesg %d failed: %v", i, err)
		}
	}

	if err := encoder.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Verify we can decode what we encoded
	reader := bytes.NewReader(buf.Bytes())
	decoder := NewDecoder(reader)
	decoder.SetOptions(&DecoderOptions{EnableCRCCheck: false})

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.Records) != numRecords {
		t.Errorf("Decoded %d records, want %d", len(fitFile.Records), numRecords)
	}
}

func TestEncoderActivity(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	if err := encoder.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	timestamp := NewDateTime(time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	// Write complete activity structure
	_ = encoder.Write(&FileIdMesg{
		Type:         FileActivity,
		Manufacturer: ManufacturerGarmin,
		TimeCreated:  timestamp,
	})

	_ = encoder.Write(&EventMesg{
		Timestamp: timestamp,
		Event:     EventTimer,
		EventType: EventTypeStart,
	})

	_ = encoder.Write(&RecordMesg{
		Timestamp: timestamp,
		HeartRate: 150,
	})

	_ = encoder.Write(&RecordMesg{
		Timestamp: timestamp + 1,
		HeartRate: 155,
	})

	_ = encoder.Write(&LapMesg{
		MessageIndex:   0,
		Timestamp:      timestamp + 2,
		Event:          EventLap,
		EventType:      EventTypeStop,
		TotalTimerTime: 2000,
		TotalDistance:  500,
		AvgHeartRate:   152,
	})

	_ = encoder.Write(&SessionMesg{
		MessageIndex:   0,
		Timestamp:      timestamp + 2,
		Event:          EventSession,
		EventType:      EventTypeStop,
		Sport:          SportRunning,
		SubSport:       SubSportGeneric,
		TotalTimerTime: 2000,
		TotalDistance:  500,
		AvgHeartRate:   152,
	})

	_ = encoder.Write(&ActivityMesg{
		Timestamp:      timestamp + 2,
		TotalTimerTime: 2000,
		NumSessions:    1,
		Event:          EventActivity,
		EventType:      EventTypeStop,
	})

	if err := encoder.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Decode and verify
	reader := bytes.NewReader(buf.Bytes())
	decoder := NewDecoder(reader)
	decoder.SetOptions(&DecoderOptions{EnableCRCCheck: false})

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if fitFile.FileId == nil {
		t.Error("FileId not decoded")
	}
	if len(fitFile.Records) != 2 {
		t.Errorf("Decoded %d records, want 2", len(fitFile.Records))
	}
	if len(fitFile.Laps) != 1 {
		t.Errorf("Decoded %d laps, want 1", len(fitFile.Laps))
	}
	if len(fitFile.Sessions) != 1 {
		t.Errorf("Decoded %d sessions, want 1", len(fitFile.Sessions))
	}
	if len(fitFile.Activities) != 1 {
		t.Errorf("Decoded %d activities, want 1", len(fitFile.Activities))
	}
}

func TestEncoderHeaderCRC(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	_ = encoder.Open()
	_ = encoder.Write(&FileIdMesg{Type: FileActivity})
	_ = encoder.Close()

	data := buf.Bytes()

	// Verify header CRC (bytes 12-13)
	headerData := data[:12]
	expectedCRC := CalculateCRC(headerData)
	actualCRC := uint16(data[12]) | uint16(data[13])<<8

	if actualCRC != expectedCRC {
		t.Errorf("Header CRC = 0x%04X, want 0x%04X", actualCRC, expectedCRC)
	}
}

func TestEncoderDeveloperDataId(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	err := encoder.Open()
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Write FileId first (required)
	err = encoder.Write(&FileIdMesg{Type: FileActivity})
	if err != nil {
		t.Fatalf("Write FileId failed: %v", err)
	}

	// Write DeveloperDataIdMesg
	devDataId := &DeveloperDataIdMesg{
		DeveloperId:        []byte{0x01, 0x02, 0x03, 0x04},
		ApplicationId:      []byte{0x10, 0x20, 0x30, 0x40},
		ManufacturerId:     ManufacturerGarmin,
		DeveloperDataIndex: 0,
		ApplicationVersion: 100,
	}
	err = encoder.Write(devDataId)
	if err != nil {
		t.Fatalf("Write DeveloperDataIdMesg failed: %v", err)
	}

	err = encoder.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Decode and verify
	data := buf.Bytes()
	reader := bytes.NewReader(data)
	decoder := NewDecoder(reader)
	decoder.SetOptions(&DecoderOptions{EnableCRCCheck: false})

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.DeveloperDataIds) != 1 {
		t.Fatalf("Expected 1 DeveloperDataId, got %d", len(fitFile.DeveloperDataIds))
	}

	decoded := fitFile.DeveloperDataIds[0]
	if decoded.DeveloperDataIndex != 0 {
		t.Errorf("DeveloperDataIndex = %d, want 0", decoded.DeveloperDataIndex)
	}
	if decoded.ApplicationVersion != 100 {
		t.Errorf("ApplicationVersion = %d, want 100", decoded.ApplicationVersion)
	}
}

func TestEncoderFieldDescription(t *testing.T) {
	buf := newSeekableBuffer()
	encoder := NewEncoder(buf)

	err := encoder.Open()
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Write FileId first (required)
	err = encoder.Write(&FileIdMesg{Type: FileActivity})
	if err != nil {
		t.Fatalf("Write FileId failed: %v", err)
	}

	// Write DeveloperDataIdMesg first
	devDataId := &DeveloperDataIdMesg{
		DeveloperDataIndex: 0,
	}
	err = encoder.Write(devDataId)
	if err != nil {
		t.Fatalf("Write DeveloperDataIdMesg failed: %v", err)
	}

	// Write FieldDescriptionMesg
	fieldDesc := &FieldDescriptionMesg{
		DeveloperDataIndex:    0,
		FieldDefinitionNumber: 0,
		FitBaseTypeId:         uint8(BaseTypeFloat32),
		FieldName:             "test_field",
		Units:                 "m/s",
		Scale:                 100,
		Offset:                0,
		NativeMesgNum:         MesgNumRecord,
		NativeFieldNum:        0,
	}
	err = encoder.Write(fieldDesc)
	if err != nil {
		t.Fatalf("Write FieldDescriptionMesg failed: %v", err)
	}

	err = encoder.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Decode and verify
	data := buf.Bytes()
	reader := bytes.NewReader(data)
	decoder := NewDecoder(reader)
	decoder.SetOptions(&DecoderOptions{EnableCRCCheck: false})

	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if len(fitFile.FieldDescriptions) != 1 {
		t.Fatalf("Expected 1 FieldDescription, got %d", len(fitFile.FieldDescriptions))
	}

	decoded := fitFile.FieldDescriptions[0]
	if decoded.DeveloperDataIndex != 0 {
		t.Errorf("DeveloperDataIndex = %d, want 0", decoded.DeveloperDataIndex)
	}
	if decoded.FieldDefinitionNumber != 0 {
		t.Errorf("FieldDefinitionNumber = %d, want 0", decoded.FieldDefinitionNumber)
	}
	if decoded.Scale != 100 {
		t.Errorf("Scale = %d, want 100", decoded.Scale)
	}
}
