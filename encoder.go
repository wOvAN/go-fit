package fit

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

// Common encoder errors
var (
	ErrEncoderNotOpen     = errors.New("encoder not open")
	ErrEncoderAlreadyOpen = errors.New("encoder already open")
	ErrInvalidMessage     = errors.New("invalid message")
)

// StreamWriter provides methods for writing binary data to a stream
type StreamWriter struct {
	writer        io.Writer
	seeker        io.Seeker
	position      int64
	crcCalculator *CRCCalculator
	endianness    Endianness
}

// NewStreamWriter creates a new stream writer
func NewStreamWriter(w io.Writer) *StreamWriter {
	sw := &StreamWriter{
		writer:     w,
		endianness: LittleEndian,
		position:   0,
	}

	if seeker, ok := w.(io.Seeker); ok {
		sw.seeker = seeker
	}

	return sw
}

// SetCRCCalculator sets the CRC calculator for tracking CRC during writes
func (sw *StreamWriter) SetCRCCalculator(calc *CRCCalculator) {
	sw.crcCalculator = calc
}

// SetEndianness sets the byte order for multi-byte writes
func (sw *StreamWriter) SetEndianness(e Endianness) {
	sw.endianness = e
}

// Position returns the current position in the stream
func (sw *StreamWriter) Position() int64 {
	return sw.position
}

// Seek moves to a position in the stream
func (sw *StreamWriter) Seek(offset int64, whence int) (int64, error) {
	if sw.seeker == nil {
		return sw.position, ErrSeekNotSupported
	}
	pos, err := sw.seeker.Seek(offset, whence)
	if err == nil {
		sw.position = pos
	}
	return pos, err
}

// WriteByte writes a single byte to the stream
func (sw *StreamWriter) WriteByte(b byte) error {
	n, err := sw.writer.Write([]byte{b})
	if err != nil {
		return err
	}
	sw.position += int64(n)
	if sw.crcCalculator != nil {
		sw.crcCalculator.AddByte(b)
	}
	return nil
}

// WriteBytes writes multiple bytes to the stream
func (sw *StreamWriter) WriteBytes(data []byte) error {
	n, err := sw.writer.Write(data)
	if err != nil {
		return err
	}
	sw.position += int64(n)
	if sw.crcCalculator != nil {
		sw.crcCalculator.AddBytes(data)
	}
	return nil
}

// WriteUint8 writes an unsigned 8-bit integer
func (sw *StreamWriter) WriteUint8(v uint8) error {
	return sw.WriteByte(v)
}

// WriteInt8 writes a signed 8-bit integer
func (sw *StreamWriter) WriteInt8(v int8) error {
	return sw.WriteByte(byte(v))
}

// WriteUint16 writes an unsigned 16-bit integer
func (sw *StreamWriter) WriteUint16(v uint16) error {
	buf := make([]byte, 2)
	if sw.endianness == BigEndian {
		binary.BigEndian.PutUint16(buf, v)
	} else {
		binary.LittleEndian.PutUint16(buf, v)
	}
	return sw.WriteBytes(buf)
}

// WriteInt16 writes a signed 16-bit integer
func (sw *StreamWriter) WriteInt16(v int16) error {
	return sw.WriteUint16(uint16(v))
}

// WriteUint32 writes an unsigned 32-bit integer
func (sw *StreamWriter) WriteUint32(v uint32) error {
	buf := make([]byte, 4)
	if sw.endianness == BigEndian {
		binary.BigEndian.PutUint32(buf, v)
	} else {
		binary.LittleEndian.PutUint32(buf, v)
	}
	return sw.WriteBytes(buf)
}

// WriteInt32 writes a signed 32-bit integer
func (sw *StreamWriter) WriteInt32(v int32) error {
	return sw.WriteUint32(uint32(v))
}

// WriteUint64 writes an unsigned 64-bit integer
func (sw *StreamWriter) WriteUint64(v uint64) error {
	buf := make([]byte, 8)
	if sw.endianness == BigEndian {
		binary.BigEndian.PutUint64(buf, v)
	} else {
		binary.LittleEndian.PutUint64(buf, v)
	}
	return sw.WriteBytes(buf)
}

// WriteInt64 writes a signed 64-bit integer
func (sw *StreamWriter) WriteInt64(v int64) error {
	return sw.WriteUint64(uint64(v))
}

// WriteFloat32 writes a 32-bit floating point number
func (sw *StreamWriter) WriteFloat32(v float32) error {
	return sw.WriteUint32(math.Float32bits(v))
}

// WriteFloat64 writes a 64-bit floating point number
func (sw *StreamWriter) WriteFloat64(v float64) error {
	return sw.WriteUint64(math.Float64bits(v))
}

// WriteString writes a string with null terminator
func (sw *StreamWriter) WriteString(s string, size int) error {
	data := make([]byte, size)
	copy(data, s)
	// Null terminate
	if len(s) < size {
		data[len(s)] = 0
	}
	return sw.WriteBytes(data)
}

// Encoder writes FIT files
type Encoder struct {
	writer       *StreamWriter
	isOpen       bool
	dataSize     uint32
	dataStartPos int64

	localMesgDefs    map[MesgNum]*localMesgDef
	nextLocalMesgNum uint8

	crcCalculator *CRCCalculator
}

// localMesgDef tracks local message definitions
type localMesgDef struct {
	localNum  uint8
	globalNum MesgNum
	fields    []fieldDef
}

// fieldDef defines a field for encoding
type fieldDef struct {
	fieldNum uint8
	size     uint8
	baseType BaseType
}

// NewEncoder creates a new encoder
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		writer:        NewStreamWriter(w),
		localMesgDefs: make(map[MesgNum]*localMesgDef),
	}
}

// Open starts writing a FIT file by writing the header
func (e *Encoder) Open() error {
	if e.isOpen {
		return ErrEncoderAlreadyOpen
	}

	e.isOpen = true
	e.dataSize = 0
	e.nextLocalMesgNum = 0
	e.localMesgDefs = make(map[MesgNum]*localMesgDef)

	// Write placeholder header (will update with data size later)
	if err := e.writeFileHeader(0); err != nil {
		return err
	}

	e.dataStartPos = e.writer.Position()

	// Start CRC calculation for data
	e.crcCalculator = NewCRCCalculator()
	e.writer.SetCRCCalculator(e.crcCalculator)

	return nil
}

// Write writes a message to the FIT file
func (e *Encoder) Write(mesg Message) error {
	if !e.isOpen {
		return ErrEncoderNotOpen
	}

	switch m := mesg.(type) {
	case *FileIdMesg:
		return e.writeFileIdMesg(m)
	case *FileCreatorMesg:
		return e.writeFileCreatorMesg(m)
	case *DeviceInfoMesg:
		return e.writeDeviceInfoMesg(m)
	case *ActivityMesg:
		return e.writeActivityMesg(m)
	case *SessionMesg:
		return e.writeSessionMesg(m)
	case *LapMesg:
		return e.writeLapMesg(m)
	case *RecordMesg:
		return e.writeRecordMesg(m)
	case *EventMesg:
		return e.writeEventMesg(m)
	case *UserProfileMesg:
		return e.writeUserProfileMesg(m)
	case *SportMesg:
		return e.writeSportMesg(m)
	case *HrvMesg:
		return e.writeHrvMesg(m)
	case *DeveloperDataIdMesg:
		return e.writeDeveloperDataIdMesg(m)
	case *FieldDescriptionMesg:
		return e.writeFieldDescriptionMesg(m)
	default:
		return ErrInvalidMessage
	}
}

// Close finalizes the FIT file by updating the header and writing CRC
func (e *Encoder) Close() error {
	if !e.isOpen {
		return ErrEncoderNotOpen
	}

	// Calculate data size
	e.dataSize = uint32(e.writer.Position() - e.dataStartPos)

	// Stop CRC calculation
	e.writer.SetCRCCalculator(nil)

	// Write file CRC
	crc := e.crcCalculator.Get()
	if err := e.writer.WriteUint16(crc); err != nil {
		return err
	}

	// Seek back and update header with data size
	if e.writer.seeker != nil {
		currentPos := e.writer.Position()
		_, _ = e.writer.Seek(0, io.SeekStart)
		if err := e.writeFileHeader(e.dataSize); err != nil {
			return err
		}
		_, _ = e.writer.Seek(currentPos, io.SeekStart)
	}

	e.isOpen = false
	return nil
}

// writeFileHeader writes the FIT file header
func (e *Encoder) writeFileHeader(dataSize uint32) error {
	// Header size
	if err := e.writer.WriteUint8(FileHeaderSize); err != nil {
		return err
	}

	// Protocol version
	if err := e.writer.WriteUint8(ProtocolVersion20); err != nil {
		return err
	}

	// Profile version
	if err := e.writer.WriteUint16(ProfileVersion); err != nil {
		return err
	}

	// Data size
	if err := e.writer.WriteUint32(dataSize); err != nil {
		return err
	}

	// Data type ".FIT"
	if err := e.writer.WriteBytes([]byte(".FIT")); err != nil {
		return err
	}

	// Calculate and write header CRC
	headerData := make([]byte, 12)
	headerData[0] = FileHeaderSize
	headerData[1] = ProtocolVersion20
	binary.LittleEndian.PutUint16(headerData[2:], ProfileVersion)
	binary.LittleEndian.PutUint32(headerData[4:], dataSize)
	copy(headerData[8:], ".FIT")

	headerCRC := CalculateCRC(headerData)
	if err := e.writer.WriteUint16(headerCRC); err != nil {
		return err
	}

	return nil
}

// getOrCreateLocalMesgDef gets or creates a local message definition
func (e *Encoder) getOrCreateLocalMesgDef(mesgNum MesgNum, fields []fieldDef) (*localMesgDef, bool) {
	if def, exists := e.localMesgDefs[mesgNum]; exists {
		return def, false
	}

	def := &localMesgDef{
		localNum:  e.nextLocalMesgNum,
		globalNum: mesgNum,
		fields:    fields,
	}

	e.localMesgDefs[mesgNum] = def
	e.nextLocalMesgNum++
	if e.nextLocalMesgNum >= MaxLocalMesgs {
		e.nextLocalMesgNum = 0
	}

	return def, true
}

// writeDefinition writes a message definition record
func (e *Encoder) writeDefinition(def *localMesgDef) error {
	// Record header with definition bit set
	header := HeaderTypeDefBit | (def.localNum & HeaderTypeMask)
	if err := e.writer.WriteByte(header); err != nil {
		return err
	}

	// Reserved byte
	if err := e.writer.WriteByte(0); err != nil {
		return err
	}

	// Architecture (little endian)
	if err := e.writer.WriteByte(ArchEndianLittle); err != nil {
		return err
	}

	// Global message number
	if err := e.writer.WriteUint16(uint16(def.globalNum)); err != nil {
		return err
	}

	// Number of fields
	if err := e.writer.WriteByte(uint8(len(def.fields))); err != nil {
		return err
	}

	// Field definitions
	for _, field := range def.fields {
		if err := e.writer.WriteByte(field.fieldNum); err != nil {
			return err
		}
		if err := e.writer.WriteByte(field.size); err != nil {
			return err
		}
		if err := e.writer.WriteByte(uint8(field.baseType)); err != nil {
			return err
		}
	}

	return nil
}

// writeDataRecordHeader writes a data record header
func (e *Encoder) writeDataRecordHeader(localMesgNum uint8) error {
	header := localMesgNum & HeaderTypeMask
	return e.writer.WriteByte(header)
}

// Message writing functions

func (e *Encoder) writeFileIdMesg(m *FileIdMesg) error {
	fields := []fieldDef{
		{0, 1, BaseTypeEnum},    // type
		{1, 2, BaseTypeUint16},  // manufacturer
		{2, 2, BaseTypeUint16},  // product
		{3, 4, BaseTypeUint32z}, // serial_number
		{4, 4, BaseTypeUint32},  // time_created
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumFileId, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	// Write field values
	if err := e.writer.WriteUint8(uint8(m.Type)); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(uint16(m.Manufacturer)); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.Product); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.SerialNumber); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(uint32(m.TimeCreated)); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeFileCreatorMesg(m *FileCreatorMesg) error {
	fields := []fieldDef{
		{0, 2, BaseTypeUint16}, // software_version
		{1, 1, BaseTypeUint8},  // hardware_version
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumFileCreator, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint16(m.SoftwareVersion); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.HardwareVersion); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeDeviceInfoMesg(m *DeviceInfoMesg) error {
	fields := []fieldDef{
		{253, 4, BaseTypeUint32}, // timestamp
		{0, 1, BaseTypeUint8},    // device_index
		{1, 1, BaseTypeUint8},    // device_type
		{2, 2, BaseTypeUint16},   // manufacturer
		{3, 4, BaseTypeUint32z},  // serial_number
		{4, 2, BaseTypeUint16},   // product
		{5, 2, BaseTypeUint16},   // software_version
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumDeviceInfo, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint32(uint32(m.Timestamp)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.DeviceIndex); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.DeviceType)); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(uint16(m.Manufacturer)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.SerialNumber); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.Product); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.SoftwareVersion); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeActivityMesg(m *ActivityMesg) error {
	fields := []fieldDef{
		{253, 4, BaseTypeUint32}, // timestamp
		{0, 4, BaseTypeUint32},   // total_timer_time
		{1, 2, BaseTypeUint16},   // num_sessions
		{2, 1, BaseTypeEnum},     // type
		{3, 1, BaseTypeEnum},     // event
		{4, 1, BaseTypeEnum},     // event_type
		{5, 4, BaseTypeUint32},   // local_timestamp
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumActivity, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint32(uint32(m.Timestamp)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalTimerTime); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.NumSessions); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Type)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Event)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.EventType)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(uint32(m.LocalTimestamp)); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeSessionMesg(m *SessionMesg) error {
	fields := []fieldDef{
		{254, 2, BaseTypeUint16}, // message_index
		{253, 4, BaseTypeUint32}, // timestamp
		{0, 1, BaseTypeEnum},     // event
		{1, 1, BaseTypeEnum},     // event_type
		{2, 4, BaseTypeUint32},   // start_time
		{3, 4, BaseTypeSint32},   // start_position_lat
		{4, 4, BaseTypeSint32},   // start_position_long
		{5, 1, BaseTypeEnum},     // sport
		{6, 1, BaseTypeEnum},     // sub_sport
		{7, 4, BaseTypeUint32},   // total_elapsed_time
		{8, 4, BaseTypeUint32},   // total_timer_time
		{9, 4, BaseTypeUint32},   // total_distance
		{11, 2, BaseTypeUint16},  // total_calories
		{14, 2, BaseTypeUint16},  // avg_speed
		{15, 2, BaseTypeUint16},  // max_speed
		{16, 1, BaseTypeUint8},   // avg_heart_rate
		{17, 1, BaseTypeUint8},   // max_heart_rate
		{18, 1, BaseTypeUint8},   // avg_cadence
		{19, 1, BaseTypeUint8},   // max_cadence
		{20, 2, BaseTypeUint16},  // avg_power
		{21, 2, BaseTypeUint16},  // max_power
		{22, 2, BaseTypeUint16},  // total_ascent
		{23, 2, BaseTypeUint16},  // total_descent
		{26, 2, BaseTypeUint16},  // num_laps
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumSession, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint16(m.MessageIndex); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(uint32(m.Timestamp)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Event)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.EventType)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(uint32(m.StartTime)); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.StartPositionLat); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.StartPositionLong); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Sport)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.SubSport)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalElapsedTime); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalTimerTime); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalDistance); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.TotalCalories); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.AvgSpeed); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.MaxSpeed); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.AvgHeartRate); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.MaxHeartRate); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.AvgCadence); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.MaxCadence); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.AvgPower); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.MaxPower); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.TotalAscent); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.TotalDescent); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.NumLaps); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeLapMesg(m *LapMesg) error {
	fields := []fieldDef{
		{254, 2, BaseTypeUint16}, // message_index
		{253, 4, BaseTypeUint32}, // timestamp
		{0, 1, BaseTypeEnum},     // event
		{1, 1, BaseTypeEnum},     // event_type
		{2, 4, BaseTypeUint32},   // start_time
		{3, 4, BaseTypeSint32},   // start_position_lat
		{4, 4, BaseTypeSint32},   // start_position_long
		{5, 4, BaseTypeSint32},   // end_position_lat
		{6, 4, BaseTypeSint32},   // end_position_long
		{7, 4, BaseTypeUint32},   // total_elapsed_time
		{8, 4, BaseTypeUint32},   // total_timer_time
		{9, 4, BaseTypeUint32},   // total_distance
		{11, 2, BaseTypeUint16},  // total_calories
		{13, 2, BaseTypeUint16},  // avg_speed
		{14, 2, BaseTypeUint16},  // max_speed
		{15, 1, BaseTypeUint8},   // avg_heart_rate
		{16, 1, BaseTypeUint8},   // max_heart_rate
		{17, 1, BaseTypeUint8},   // avg_cadence
		{18, 1, BaseTypeUint8},   // max_cadence
		{19, 2, BaseTypeUint16},  // avg_power
		{20, 2, BaseTypeUint16},  // max_power
		{21, 2, BaseTypeUint16},  // total_ascent
		{22, 2, BaseTypeUint16},  // total_descent
		{23, 1, BaseTypeEnum},    // intensity
		{24, 1, BaseTypeEnum},    // lap_trigger
		{25, 1, BaseTypeEnum},    // sport
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumLap, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint16(m.MessageIndex); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(uint32(m.Timestamp)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Event)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.EventType)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(uint32(m.StartTime)); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.StartPositionLat); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.StartPositionLong); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.EndPositionLat); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.EndPositionLong); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalElapsedTime); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalTimerTime); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.TotalDistance); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.TotalCalories); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.AvgSpeed); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.MaxSpeed); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.AvgHeartRate); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.MaxHeartRate); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.AvgCadence); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.MaxCadence); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.AvgPower); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.MaxPower); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.TotalAscent); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.TotalDescent); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Intensity)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.LapTrigger)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Sport)); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeRecordMesg(m *RecordMesg) error {
	fields := []fieldDef{
		{253, 4, BaseTypeUint32}, // timestamp
		{0, 4, BaseTypeSint32},   // position_lat
		{1, 4, BaseTypeSint32},   // position_long
		{2, 2, BaseTypeUint16},   // altitude
		{3, 1, BaseTypeUint8},    // heart_rate
		{4, 1, BaseTypeUint8},    // cadence
		{5, 4, BaseTypeUint32},   // distance
		{6, 2, BaseTypeUint16},   // speed
		{7, 2, BaseTypeUint16},   // power
		{13, 1, BaseTypeSint8},   // temperature
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumRecord, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint32(uint32(m.Timestamp)); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.PositionLat); err != nil {
		return err
	}
	if err := e.writer.WriteInt32(m.PositionLong); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.Altitude); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.HeartRate); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.Cadence); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.Distance); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.Speed); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.Power); err != nil {
		return err
	}
	if err := e.writer.WriteInt8(m.Temperature); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeEventMesg(m *EventMesg) error {
	fields := []fieldDef{
		{253, 4, BaseTypeUint32}, // timestamp
		{0, 1, BaseTypeEnum},     // event
		{1, 1, BaseTypeEnum},     // event_type
		{3, 4, BaseTypeUint32},   // data
		{4, 1, BaseTypeUint8},    // event_group
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumEvent, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint32(uint32(m.Timestamp)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Event)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.EventType)); err != nil {
		return err
	}
	if err := e.writer.WriteUint32(m.Data); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.EventGroup); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeUserProfileMesg(m *UserProfileMesg) error {
	fields := []fieldDef{
		{254, 2, BaseTypeUint16}, // message_index
		{1, 1, BaseTypeEnum},     // gender
		{2, 1, BaseTypeUint8},    // age
		{3, 1, BaseTypeUint8},    // height
		{4, 2, BaseTypeUint16},   // weight
		{5, 1, BaseTypeEnum},     // language
		{8, 1, BaseTypeUint8},    // resting_heart_rate
		{11, 1, BaseTypeUint8},   // default_max_heart_rate
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumUserProfile, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint16(m.MessageIndex); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Gender)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.Age); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.Height); err != nil {
		return err
	}
	if err := e.writer.WriteUint16(m.Weight); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.Language)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.RestingHeartRate); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(m.DefaultMaxHeartRate); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeSportMesg(m *SportMesg) error {
	fields := []fieldDef{
		{0, 1, BaseTypeEnum}, // sport
		{1, 1, BaseTypeEnum}, // sub_sport
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumSport, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	if err := e.writer.WriteUint8(uint8(m.Sport)); err != nil {
		return err
	}
	if err := e.writer.WriteUint8(uint8(m.SubSport)); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeHrvMesg(m *HrvMesg) error {
	if len(m.Time) == 0 {
		return nil
	}

	fields := []fieldDef{
		{0, uint8(len(m.Time) * 2), BaseTypeUint16}, // time
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumHrv, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	for _, t := range m.Time {
		if err := e.writer.WriteUint16(t); err != nil {
			return err
		}
	}

	return nil
}

func (e *Encoder) writeDeveloperDataIdMesg(m *DeveloperDataIdMesg) error {
	fields := []fieldDef{
		{0, 16, BaseTypeByte},  // developer_id (16 bytes)
		{1, 16, BaseTypeByte},  // application_id (16 bytes)
		{2, 2, BaseTypeUint16}, // manufacturer_id
		{3, 1, BaseTypeUint8},  // developer_data_index
		{4, 4, BaseTypeUint32}, // application_version
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumDeveloperDataId, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	// Write developer_id (padded to 16 bytes)
	devId := make([]byte, 16)
	copy(devId, m.DeveloperId)
	if err := e.writer.WriteBytes(devId); err != nil {
		return err
	}

	// Write application_id (padded to 16 bytes)
	appId := make([]byte, 16)
	copy(appId, m.ApplicationId)
	if err := e.writer.WriteBytes(appId); err != nil {
		return err
	}

	// Write manufacturer_id
	if err := e.writer.WriteUint16(uint16(m.ManufacturerId)); err != nil {
		return err
	}

	// Write developer_data_index
	if err := e.writer.WriteUint8(m.DeveloperDataIndex); err != nil {
		return err
	}

	// Write application_version
	if err := e.writer.WriteUint32(m.ApplicationVersion); err != nil {
		return err
	}

	return nil
}

func (e *Encoder) writeFieldDescriptionMesg(m *FieldDescriptionMesg) error {
	// Calculate field name size (max 64 bytes)
	fieldNameBytes := []byte(m.FieldName)
	if len(fieldNameBytes) > 64 {
		fieldNameBytes = fieldNameBytes[:64]
	}
	fieldNameSize := uint8(len(fieldNameBytes))
	if fieldNameSize == 0 {
		fieldNameSize = 1 // At least 1 byte for null terminator
	}

	// Calculate units size (max 16 bytes)
	unitsBytes := []byte(m.Units)
	if len(unitsBytes) > 16 {
		unitsBytes = unitsBytes[:16]
	}
	unitsSize := uint8(len(unitsBytes))
	if unitsSize == 0 {
		unitsSize = 1
	}

	// Field numbers from FIT SDK profile:
	// 0: developer_data_index
	// 1: field_definition_number
	// 2: fit_base_type_id
	// 3: field_name
	// 4: array
	// 6: scale
	// 7: offset
	// 8: units
	// 14: native_mesg_num
	// 15: native_field_num
	fields := []fieldDef{
		{0, 1, BaseTypeUint8},              // developer_data_index
		{1, 1, BaseTypeUint8},              // field_definition_number
		{2, 1, BaseTypeUint8},              // fit_base_type_id
		{3, fieldNameSize, BaseTypeString}, // field_name
		{4, 1, BaseTypeUint8},              // array
		{6, 1, BaseTypeUint8},              // scale
		{7, 1, BaseTypeSint8},              // offset
		{8, unitsSize, BaseTypeString},     // units
		{14, 2, BaseTypeUint16},            // native_mesg_num
		{15, 1, BaseTypeUint8},             // native_field_num
	}

	def, needsDef := e.getOrCreateLocalMesgDef(MesgNumFieldDescription, fields)

	if needsDef {
		if err := e.writeDefinition(def); err != nil {
			return err
		}
	}

	if err := e.writeDataRecordHeader(def.localNum); err != nil {
		return err
	}

	// Write developer_data_index
	if err := e.writer.WriteUint8(m.DeveloperDataIndex); err != nil {
		return err
	}

	// Write field_definition_number
	if err := e.writer.WriteUint8(m.FieldDefinitionNumber); err != nil {
		return err
	}

	// Write fit_base_type_id
	if err := e.writer.WriteUint8(m.FitBaseTypeId); err != nil {
		return err
	}

	// Write field_name
	paddedFieldName := make([]byte, fieldNameSize)
	copy(paddedFieldName, fieldNameBytes)
	if err := e.writer.WriteBytes(paddedFieldName); err != nil {
		return err
	}

	// Write array
	if err := e.writer.WriteUint8(m.Array); err != nil {
		return err
	}

	// Write scale
	if err := e.writer.WriteUint8(m.Scale); err != nil {
		return err
	}

	// Write offset
	if err := e.writer.WriteInt8(m.Offset); err != nil {
		return err
	}

	// Write units
	paddedUnits := make([]byte, unitsSize)
	copy(paddedUnits, unitsBytes)
	if err := e.writer.WriteBytes(paddedUnits); err != nil {
		return err
	}

	// Write native_mesg_num
	if err := e.writer.WriteUint16(uint16(m.NativeMesgNum)); err != nil {
		return err
	}

	// Write native_field_num
	if err := e.writer.WriteUint8(m.NativeFieldNum); err != nil {
		return err
	}

	return nil
}
