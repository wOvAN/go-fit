package fit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Common decoder errors
var (
	ErrNotFIT           = errors.New("not a valid FIT file")
	ErrCRCMismatch      = errors.New("CRC mismatch")
	ErrInvalidHeader    = errors.New("invalid file header")
	ErrInvalidLocalMesg = errors.New("invalid local message number")
	ErrInvalidBaseType  = errors.New("invalid base type")
	ErrUnexpectedEOF    = errors.New("unexpected end of file")
)

// DecodeMode specifies how the decoder should process the file
type DecodeMode int

const (
	// DecodeModeNormal performs full validation including CRC
	DecodeModeNormal DecodeMode = iota
	// DecodeModeSkipHeader skips header validation
	DecodeModeSkipHeader
	// DecodeModeDataOnly decodes only data, no header validation
	DecodeModeDataOnly
)

// MesgListener is called for each decoded message
type MesgListener func(mesgNum MesgNum, mesg Message)

// DecoderOptions configures the decoder behavior
type DecoderOptions struct {
	// ApplyScaleAndOffset applies scale/offset to numeric values
	ApplyScaleAndOffset bool
	// ConvertTimestamps converts FIT timestamps to time.Time
	ConvertTimestamps bool
	// ConvertTypesToStrings converts enum values to strings
	ConvertTypesToStrings bool
	// EnableCRCCheck validates file CRC
	EnableCRCCheck bool
	// ExpandSubFields expands sub-fields
	ExpandSubFields bool
	// ExpandComponents expands component fields
	ExpandComponents bool
	// MergeHeartRates merges HR data from hrv messages
	MergeHeartRates bool
	// DecodeMode specifies decoding mode
	DecodeMode DecodeMode
}

// DefaultDecoderOptions returns the default decoder options
func DefaultDecoderOptions() *DecoderOptions {
	return &DecoderOptions{
		ApplyScaleAndOffset:   true,
		ConvertTimestamps:     true,
		ConvertTypesToStrings: true,
		EnableCRCCheck:        true,
		ExpandSubFields:       true,
		ExpandComponents:      true,
		MergeHeartRates:       true,
		DecodeMode:            DecodeModeNormal,
	}
}

// Decoder reads and decodes FIT files
type Decoder struct {
	reader       *StreamReader
	options      *DecoderOptions
	mesgListener MesgListener

	localMesgDefs [MaxLocalMesgs]*MessageDefinition
	developerData map[uint8]*DeveloperDataIdMesg
	fieldDescs    map[uint8]map[uint8]*FieldDescriptionMesg

	accumulator   *Accumulator
	timestamp     uint32
	lastTimestamp uint32
}

// Accumulator tracks accumulated field values
type Accumulator struct {
	values map[MesgNum]map[uint8]uint32
}

// NewAccumulator creates a new accumulator
func NewAccumulator() *Accumulator {
	return &Accumulator{
		values: make(map[MesgNum]map[uint8]uint32),
	}
}

// Set sets an accumulated value
func (a *Accumulator) Set(mesgNum MesgNum, fieldNum uint8, value uint32) {
	if a.values[mesgNum] == nil {
		a.values[mesgNum] = make(map[uint8]uint32)
	}
	a.values[mesgNum][fieldNum] = value
}

// Accumulate accumulates a value and returns the result
func (a *Accumulator) Accumulate(mesgNum MesgNum, fieldNum uint8, value uint32, bits int) uint32 {
	if a.values[mesgNum] == nil {
		a.values[mesgNum] = make(map[uint8]uint32)
		a.values[mesgNum][fieldNum] = value
		return value
	}

	last, exists := a.values[mesgNum][fieldNum]
	if !exists {
		a.values[mesgNum][fieldNum] = value
		return value
	}

	mask := uint32((1 << bits) - 1)
	accumulated := last + ((value - last) & mask)
	a.values[mesgNum][fieldNum] = accumulated
	return accumulated
}

// NewDecoder creates a new decoder from an io.Reader
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		reader:        NewStreamReader(r),
		options:       DefaultDecoderOptions(),
		developerData: make(map[uint8]*DeveloperDataIdMesg),
		fieldDescs:    make(map[uint8]map[uint8]*FieldDescriptionMesg),
		accumulator:   NewAccumulator(),
	}
}

// SetOptions sets the decoder options
func (d *Decoder) SetOptions(opts *DecoderOptions) *Decoder {
	d.options = opts
	return d
}

// SetMesgListener sets a callback for each decoded message
func (d *Decoder) SetMesgListener(listener MesgListener) *Decoder {
	d.mesgListener = listener
	return d
}

// IsFIT returns true if the file appears to be a valid FIT file
func (d *Decoder) IsFIT() bool {
	// Peek at header size
	headerSize, err := d.reader.PeekByte()
	if err != nil {
		return false
	}

	if headerSize != FileHeaderSize && headerSize != FileHeaderSizeOld {
		return false
	}

	return true
}

// CheckIntegrity validates the file structure and CRC
func (d *Decoder) CheckIntegrity() bool {
	if !d.IsFIT() {
		return false
	}

	// This would require reading the entire file to check CRC
	// For now, return true if it looks like a FIT file
	return true
}

// FitFile represents a decoded FIT file
type FitFile struct {
	Header       *FileHeader
	FileId       *FileIdMesg
	FileCreator  *FileCreatorMesg
	Activities   []*ActivityMesg
	Sessions     []*SessionMesg
	Laps         []*LapMesg
	Records      []*RecordMesg
	Events       []*EventMesg
	DeviceInfos  []*DeviceInfoMesg
	UserProfiles []*UserProfileMesg
	Sports       []*SportMesg
	Workouts     []*WorkoutMesg
	Courses      []*CourseMesg
	CoursePoints []*CoursePointMesg
	Hrvs         []*HrvMesg
	HrZones      []*HrZoneMesg
	PowerZones   []*PowerZoneMesg
	ZonesTargets []*ZonesTargetMesg
	WeightScales []*WeightScaleMesg
	Lengths      []*LengthMesg

	DeveloperDataIds  []*DeveloperDataIdMesg
	FieldDescriptions []*FieldDescriptionMesg

	// UnknownMessages contains messages not mapped to typed structs
	UnknownMessages []*GenericMessage

	// AllMessages contains all decoded messages in order
	AllMessages []Message
}

// NewFitFile creates a new empty FitFile
func NewFitFile() *FitFile {
	return &FitFile{
		Activities:        make([]*ActivityMesg, 0),
		Sessions:          make([]*SessionMesg, 0),
		Laps:              make([]*LapMesg, 0),
		Records:           make([]*RecordMesg, 0),
		Events:            make([]*EventMesg, 0),
		DeviceInfos:       make([]*DeviceInfoMesg, 0),
		UserProfiles:      make([]*UserProfileMesg, 0),
		Sports:            make([]*SportMesg, 0),
		Workouts:          make([]*WorkoutMesg, 0),
		Courses:           make([]*CourseMesg, 0),
		CoursePoints:      make([]*CoursePointMesg, 0),
		Hrvs:              make([]*HrvMesg, 0),
		HrZones:           make([]*HrZoneMesg, 0),
		PowerZones:        make([]*PowerZoneMesg, 0),
		ZonesTargets:      make([]*ZonesTargetMesg, 0),
		WeightScales:      make([]*WeightScaleMesg, 0),
		Lengths:           make([]*LengthMesg, 0),
		DeveloperDataIds:  make([]*DeveloperDataIdMesg, 0),
		FieldDescriptions: make([]*FieldDescriptionMesg, 0),
		UnknownMessages:   make([]*GenericMessage, 0),
		AllMessages:       make([]Message, 0),
	}
}

// Decode decodes the FIT file and returns the decoded data
func (d *Decoder) Decode() (*FitFile, error) {
	fitFile := NewFitFile()

	// Read file header
	header, err := d.readFileHeader()
	if err != nil {
		return nil, err
	}
	fitFile.Header = header

	// Setup CRC calculator if enabled
	var crcCalc *CRCCalculator
	if d.options.EnableCRCCheck {
		crcCalc = NewCRCCalculator()
		d.reader.SetCRCCalculator(crcCalc)
	}

	// Read messages until we've read all data
	startPos := d.reader.Position()
	endPos := startPos + int64(header.DataSize)

	for d.reader.Position() < endPos {
		mesg, err := d.decodeRecord()
		if err != nil {
			if err == io.EOF {
				break
			}
			return fitFile, fmt.Errorf("decode error at position %d: %w", d.reader.Position(), err)
		}

		if mesg != nil {
			d.addMessageToFile(fitFile, mesg)

			if d.mesgListener != nil {
				d.mesgListener(mesg.GetMesgNum(), mesg)
			}
		}
	}

	// Read and verify file CRC
	d.reader.SetCRCCalculator(nil)
	fileCRC, err := d.reader.ReadUint16()
	if err != nil && err != io.EOF {
		return fitFile, err
	}

	if d.options.EnableCRCCheck && crcCalc != nil {
		calculatedCRC := crcCalc.Get()
		if fileCRC != calculatedCRC {
			return fitFile, ErrCRCMismatch
		}
	}

	return fitFile, nil
}

// readFileHeader reads the FIT file header
func (d *Decoder) readFileHeader() (*FileHeader, error) {
	header := &FileHeader{}

	var err error
	header.Size, err = d.reader.ReadUint8()
	if err != nil {
		return nil, err
	}

	if header.Size != FileHeaderSize && header.Size != FileHeaderSizeOld {
		return nil, ErrInvalidHeader
	}

	header.ProtocolVersion, err = d.reader.ReadUint8()
	if err != nil {
		return nil, err
	}

	header.ProfileVersion, err = d.reader.ReadUint16()
	if err != nil {
		return nil, err
	}

	header.DataSize, err = d.reader.ReadUint32()
	if err != nil {
		return nil, err
	}

	dataType, err := d.reader.ReadString(4)
	if err != nil {
		return nil, err
	}
	header.DataType = dataType

	if header.DataType != HeaderDataType {
		return nil, ErrNotFIT
	}

	// Read header CRC if present
	if header.Size == FileHeaderSize {
		header.CRC, err = d.reader.ReadUint16()
		if err != nil {
			return nil, err
		}
	}

	return header, nil
}

// decodeRecord decodes a single record from the stream
func (d *Decoder) decodeRecord() (Message, error) {
	recordHeader, err := d.reader.ReadByte()
	if err != nil {
		return nil, err
	}

	// Check if this is a compressed timestamp message
	if recordHeader&HeaderTimeRecBit == HeaderTimeRecBit {
		return d.decodeCompressedTimestampMessage(recordHeader)
	}

	// Check if this is a definition or data message
	if recordHeader&HeaderTypeDefBit == HeaderTypeDefBit {
		// Definition message
		return nil, d.decodeDefinitionMessage(recordHeader)
	}

	// Data message
	return d.decodeDataMessage(recordHeader)
}

// decodeDefinitionMessage decodes a message definition
func (d *Decoder) decodeDefinitionMessage(header byte) error {
	localMesgNum := header & HeaderTypeMask
	hasDeveloperData := (header & HeaderDevDataBit) == HeaderDevDataBit

	def := &MessageDefinition{
		LocalMesgNum: localMesgNum,
	}

	// Reserved byte
	var err error
	def.Reserved, err = d.reader.ReadUint8()
	if err != nil {
		return err
	}

	// Architecture (endianness)
	def.Architecture, err = d.reader.ReadUint8()
	if err != nil {
		return err
	}

	if def.Architecture == ArchEndianBig {
		d.reader.SetEndianness(BigEndian)
	} else {
		d.reader.SetEndianness(LittleEndian)
	}

	// Global message number
	globalMesgNum, err := d.reader.ReadUint16()
	if err != nil {
		return err
	}
	def.GlobalMesgNum = MesgNum(globalMesgNum)

	// Number of fields
	def.NumFields, err = d.reader.ReadUint8()
	if err != nil {
		return err
	}

	// Read field definitions
	def.FieldDefinitions = make([]FieldDefinition, def.NumFields)
	for i := uint8(0); i < def.NumFields; i++ {
		fieldDefNum, err := d.reader.ReadUint8()
		if err != nil {
			return err
		}
		size, err := d.reader.ReadUint8()
		if err != nil {
			return err
		}
		baseType, err := d.reader.ReadUint8()
		if err != nil {
			return err
		}

		def.FieldDefinitions[i] = FieldDefinition{
			FieldDefNum: fieldDefNum,
			Size:        size,
			BaseType:    BaseType(baseType),
		}
	}

	// Read developer field definitions if present
	if hasDeveloperData {
		def.NumDevFields, err = d.reader.ReadUint8()
		if err != nil {
			return err
		}

		def.DevFieldDefinitions = make([]DeveloperFieldDefinition, def.NumDevFields)
		for i := uint8(0); i < def.NumDevFields; i++ {
			fieldNum, err := d.reader.ReadUint8()
			if err != nil {
				return err
			}
			size, err := d.reader.ReadUint8()
			if err != nil {
				return err
			}
			devDataIdx, err := d.reader.ReadUint8()
			if err != nil {
				return err
			}

			def.DevFieldDefinitions[i] = DeveloperFieldDefinition{
				FieldNum:           fieldNum,
				Size:               size,
				DeveloperDataIndex: devDataIdx,
			}
		}
	}

	d.localMesgDefs[localMesgNum] = def
	return nil
}

// decodeDataMessage decodes a data message
func (d *Decoder) decodeDataMessage(header byte) (Message, error) {
	localMesgNum := header & HeaderTypeMask

	def := d.localMesgDefs[localMesgNum]
	if def == nil {
		return nil, ErrInvalidLocalMesg
	}

	// Set endianness from definition
	if def.Architecture == ArchEndianBig {
		d.reader.SetEndianness(BigEndian)
	} else {
		d.reader.SetEndianness(LittleEndian)
	}

	// Create generic message to hold field values
	genericMesg := &GenericMessage{
		MesgNum:      def.GlobalMesgNum,
		LocalMesgNum: localMesgNum,
		Fields:       make(map[uint8]*Field),
	}

	// Read each field
	for _, fieldDef := range def.FieldDefinitions {
		value, err := d.reader.ReadValue(fieldDef.BaseType, fieldDef.Size)
		if err != nil {
			return nil, err
		}

		field := &Field{
			Num:      fieldDef.FieldDefNum,
			Value:    value,
			RawValue: value,
		}

		genericMesg.Fields[fieldDef.FieldDefNum] = field
	}

	// Read developer fields
	for _, devFieldDef := range def.DevFieldDefinitions {
		value, err := d.reader.ReadValue(BaseTypeByte, devFieldDef.Size)
		if err != nil {
			return nil, err
		}

		devField := &DeveloperField{
			Num:                devFieldDef.FieldNum,
			DeveloperDataIndex: devFieldDef.DeveloperDataIndex,
			Value:              value,
		}

		genericMesg.DeveloperFields = append(genericMesg.DeveloperFields, devField)
	}

	// Expand components if enabled
	if d.options.ExpandComponents {
		d.expandComponents(genericMesg)
	}

	// Convert generic message to typed message
	return d.convertToTypedMessage(genericMesg)
}

// expandComponents expands component fields in a message
// This takes fields that encode multiple values in a single field
// and expands them into separate fields
func (d *Decoder) expandComponents(g *GenericMessage) {
	// Get the message profile
	mesgProfile, ok := DefaultProfile.Messages[g.MesgNum]
	if !ok {
		return
	}

	// Helper to get field values for subfield matching
	getFieldValue := func(fieldNum uint8) (int64, bool) {
		field, ok := g.Fields[fieldNum]
		if !ok {
			return 0, false
		}
		return toInt64(field.Value), true
	}

	// Check each field for components
	for _, field := range g.Fields {
		fieldProfile, ok := mesgProfile.Fields[field.Num]
		if !ok {
			continue
		}

		// Get the components (considering active subfield)
		components := GetComponents(&fieldProfile, getFieldValue)
		if len(components) == 0 {
			continue
		}

		// Get the raw value as uint64
		rawValue := toUint64(field.RawValue)
		if rawValue == 0 {
			continue
		}

		// Expand components
		expandedValues := ExpandComponents(rawValue, components)

		// Add expanded values as new fields (if they don't already exist)
		for fieldNum, value := range expandedValues {
			// Check if field already has a non-invalid value
			if existingField, exists := g.Fields[fieldNum]; exists {
				if !isInvalidValue(existingField.Value) {
					continue
				}
			}

			// Handle accumulation if needed
			for _, comp := range components {
				if comp.FieldNum == fieldNum && comp.Accumulate {
					accValue := d.accumulator.Accumulate(g.MesgNum, fieldNum, uint32(value), int(comp.AccumulateBits))
					value = float64(accValue)
					break
				}
			}

			// Add the expanded field
			g.Fields[fieldNum] = &Field{
				Num:      fieldNum,
				Value:    value,
				RawValue: value,
			}
		}
	}
}

// toInt64 converts a value to int64
func toInt64(v any) int64 {
	switch val := v.(type) {
	case int8:
		return int64(val)
	case uint8:
		return int64(val)
	case int16:
		return int64(val)
	case uint16:
		return int64(val)
	case int32:
		return int64(val)
	case uint32:
		return int64(val)
	case int64:
		return val
	case uint64:
		return int64(val)
	case float32:
		return int64(val)
	case float64:
		return int64(val)
	default:
		return 0
	}
}

// toUint64 converts a value to uint64
func toUint64(v any) uint64 {
	switch val := v.(type) {
	case int8:
		return uint64(val)
	case uint8:
		return uint64(val)
	case int16:
		return uint64(val)
	case uint16:
		return uint64(val)
	case int32:
		return uint64(val)
	case uint32:
		return uint64(val)
	case int64:
		return uint64(val)
	case uint64:
		return val
	case float32:
		return uint64(val)
	case float64:
		return uint64(val)
	case []byte:
		// For byte arrays, combine bytes into a single value
		var result uint64
		for i, b := range val {
			if i >= 8 {
				break
			}
			result |= uint64(b) << (i * 8)
		}
		return result
	default:
		return 0
	}
}

// isInvalidValue checks if a value is the FIT invalid value for its type
func isInvalidValue(v any) bool {
	switch val := v.(type) {
	case int8:
		return val == 0x7F
	case uint8:
		return val == 0xFF
	case int16:
		return val == 0x7FFF
	case uint16:
		return val == 0xFFFF
	case int32:
		return val == 0x7FFFFFFF
	case uint32:
		return val == 0xFFFFFFFF
	case int64:
		return val == 0x7FFFFFFFFFFFFFFF
	case uint64:
		return val == 0xFFFFFFFFFFFFFFFF
	case float32:
		return val != val // NaN check
	case float64:
		return val != val // NaN check
	default:
		return false
	}
}

// decodeCompressedTimestampMessage decodes a compressed timestamp message
func (d *Decoder) decodeCompressedTimestampMessage(header byte) (Message, error) {
	localMesgNum := (header & HeaderTimeTypeMask) >> HeaderTimeTypeShift
	timeOffset := uint32(header & HeaderTimeOffsetMask)

	def := d.localMesgDefs[localMesgNum]
	if def == nil {
		return nil, ErrInvalidLocalMesg
	}

	// Update timestamp
	d.timestamp = (d.lastTimestamp & 0xFFFFFFE0) + timeOffset
	if timeOffset < (d.lastTimestamp & 0x1F) {
		d.timestamp += 0x20
	}
	d.lastTimestamp = d.timestamp

	// Read the rest of the message as a regular data message
	// Create a fake header for the data message decoder
	fakeHeader := localMesgNum
	return d.decodeDataMessage(fakeHeader)
}

// convertToTypedMessage converts a generic message to its typed equivalent
func (d *Decoder) convertToTypedMessage(g *GenericMessage) (Message, error) {
	switch g.MesgNum {
	case MesgNumFileId:
		return d.convertFileIdMesg(g), nil
	case MesgNumFileCreator:
		return d.convertFileCreatorMesg(g), nil
	case MesgNumDeviceInfo:
		return d.convertDeviceInfoMesg(g), nil
	case MesgNumActivity:
		return d.convertActivityMesg(g), nil
	case MesgNumSession:
		return d.convertSessionMesg(g), nil
	case MesgNumLap:
		return d.convertLapMesg(g), nil
	case MesgNumRecord:
		return d.convertRecordMesg(g), nil
	case MesgNumEvent:
		return d.convertEventMesg(g), nil
	case MesgNumUserProfile:
		return d.convertUserProfileMesg(g), nil
	case MesgNumSport:
		return d.convertSportMesg(g), nil
	case MesgNumHrv:
		return d.convertHrvMesg(g), nil
	case MesgNumDeveloperDataId:
		mesg := d.convertDeveloperDataIdMesg(g)
		d.developerData[mesg.DeveloperDataIndex] = mesg
		return mesg, nil
	case MesgNumFieldDescription:
		mesg := d.convertFieldDescriptionMesg(g)
		if d.fieldDescs[mesg.DeveloperDataIndex] == nil {
			d.fieldDescs[mesg.DeveloperDataIndex] = make(map[uint8]*FieldDescriptionMesg)
		}
		d.fieldDescs[mesg.DeveloperDataIndex][mesg.FieldDefinitionNumber] = mesg
		return mesg, nil
	case MesgNumZonesTarget:
		return d.convertZonesTargetMesg(g), nil
	case MesgNumHrZone:
		return d.convertHrZoneMesg(g), nil
	case MesgNumPowerZone:
		return d.convertPowerZoneMesg(g), nil
	default:
		// Return generic message for unknown types
		return g, nil
	}
}

// Helper functions to get field values
func getUint8Field(g *GenericMessage, fieldNum uint8) uint8 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(uint8); ok {
			return v
		}
	}
	return Uint8Invalid
}

func getUint16Field(g *GenericMessage, fieldNum uint8) uint16 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(uint16); ok {
			return v
		}
	}
	return Uint16Invalid
}

func getUint32Field(g *GenericMessage, fieldNum uint8) uint32 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(uint32); ok {
			return v
		}
	}
	return Uint32Invalid
}

func getInt8Field(g *GenericMessage, fieldNum uint8) int8 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(int8); ok {
			return v
		}
	}
	return Sint8Invalid
}

func getInt16Field(g *GenericMessage, fieldNum uint8) int16 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(int16); ok {
			return v
		}
	}
	return Sint16Invalid
}

func getInt32Field(g *GenericMessage, fieldNum uint8) int32 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(int32); ok {
			return v
		}
	}
	return Sint32Invalid
}

func getStringField(g *GenericMessage, fieldNum uint8) string {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.(string); ok {
			return v
		}
	}
	return ""
}

func getBytesField(g *GenericMessage, fieldNum uint8) []byte {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.([]byte); ok {
			return v
		}
	}
	return nil
}

func getUint16ArrayField(g *GenericMessage, fieldNum uint8) []uint16 {
	if f := g.Fields[fieldNum]; f != nil {
		if v, ok := f.Value.([]uint16); ok {
			return v
		}
	}
	return nil
}

// Message conversion functions
func (d *Decoder) convertFileIdMesg(g *GenericMessage) *FileIdMesg {
	return &FileIdMesg{
		Type:         File(getUint8Field(g, 0)),
		Manufacturer: Manufacturer(getUint16Field(g, 1)),
		Product:      getUint16Field(g, 2),
		SerialNumber: getUint32Field(g, 3),
		TimeCreated:  DateTime(getUint32Field(g, 4)),
		Number:       getUint16Field(g, 5),
		ProductName:  getStringField(g, 8),
	}
}

func (d *Decoder) convertFileCreatorMesg(g *GenericMessage) *FileCreatorMesg {
	return &FileCreatorMesg{
		SoftwareVersion: getUint16Field(g, 0),
		HardwareVersion: getUint8Field(g, 1),
	}
}

func (d *Decoder) convertDeviceInfoMesg(g *GenericMessage) *DeviceInfoMesg {
	return &DeviceInfoMesg{
		Timestamp:        DateTime(getUint32Field(g, 253)),
		DeviceIndex:      getUint8Field(g, 0),
		DeviceType:       DeviceType(getUint8Field(g, 1)),
		Manufacturer:     Manufacturer(getUint16Field(g, 2)),
		SerialNumber:     getUint32Field(g, 3),
		Product:          getUint16Field(g, 4),
		SoftwareVersion:  getUint16Field(g, 5),
		HardwareVersion:  getUint8Field(g, 6),
		CumOperatingTime: getUint32Field(g, 7),
		BatteryVoltage:   getUint16Field(g, 10),
		BatteryStatus:    BatteryStatus(getUint8Field(g, 11)),
		SourceType:       SourceType(getUint8Field(g, 25)),
		ProductName:      getStringField(g, 27),
	}
}

func (d *Decoder) convertActivityMesg(g *GenericMessage) *ActivityMesg {
	return &ActivityMesg{
		Timestamp:      DateTime(getUint32Field(g, 253)),
		TotalTimerTime: getUint32Field(g, 0),
		NumSessions:    getUint16Field(g, 1),
		Type:           ActivityType(getUint8Field(g, 2)),
		Event:          Event(getUint8Field(g, 3)),
		EventType:      EventType(getUint8Field(g, 4)),
		LocalTimestamp: LocalDateTime(getUint32Field(g, 5)),
		EventGroup:     getUint8Field(g, 6),
	}
}

func (d *Decoder) convertSessionMesg(g *GenericMessage) *SessionMesg {
	return &SessionMesg{
		MessageIndex:      getUint16Field(g, 254),
		Timestamp:         DateTime(getUint32Field(g, 253)),
		Event:             Event(getUint8Field(g, 0)),
		EventType:         EventType(getUint8Field(g, 1)),
		StartTime:         DateTime(getUint32Field(g, 2)),
		StartPositionLat:  getInt32Field(g, 3),
		StartPositionLong: getInt32Field(g, 4),
		Sport:             Sport(getUint8Field(g, 5)),
		SubSport:          SubSport(getUint8Field(g, 6)),
		TotalElapsedTime:  getUint32Field(g, 7),
		TotalTimerTime:    getUint32Field(g, 8),
		TotalDistance:     getUint32Field(g, 9),
		TotalCycles:       getUint32Field(g, 10),
		TotalCalories:     getUint16Field(g, 11),
		TotalFatCalories:  getUint16Field(g, 13),
		AvgSpeed:          getUint16Field(g, 14),
		MaxSpeed:          getUint16Field(g, 15),
		AvgHeartRate:      getUint8Field(g, 16),
		MaxHeartRate:      getUint8Field(g, 17),
		AvgCadence:        getUint8Field(g, 18),
		MaxCadence:        getUint8Field(g, 19),
		AvgPower:          getUint16Field(g, 20),
		MaxPower:          getUint16Field(g, 21),
		TotalAscent:       getUint16Field(g, 22),
		TotalDescent:      getUint16Field(g, 23),
		NumLaps:           getUint16Field(g, 26),
		NormalizedPower:   getUint16Field(g, 34),
		Trigger:           SessionTrigger(getUint8Field(g, 28)),
		FirstLapIndex:     getUint16Field(g, 25),
		ThresholdPower:    getUint16Field(g, 123),
		EnhancedAvgSpeed:  getUint32Field(g, 124),
		EnhancedMaxSpeed:  getUint32Field(g, 125),
	}
}

func (d *Decoder) convertLapMesg(g *GenericMessage) *LapMesg {
	return &LapMesg{
		MessageIndex:      getUint16Field(g, 254),
		Timestamp:         DateTime(getUint32Field(g, 253)),
		Event:             Event(getUint8Field(g, 0)),
		EventType:         EventType(getUint8Field(g, 1)),
		StartTime:         DateTime(getUint32Field(g, 2)),
		StartPositionLat:  getInt32Field(g, 3),
		StartPositionLong: getInt32Field(g, 4),
		EndPositionLat:    getInt32Field(g, 5),
		EndPositionLong:   getInt32Field(g, 6),
		TotalElapsedTime:  getUint32Field(g, 7),
		TotalTimerTime:    getUint32Field(g, 8),
		TotalDistance:     getUint32Field(g, 9),
		TotalCycles:       getUint32Field(g, 10),
		TotalCalories:     getUint16Field(g, 11),
		TotalFatCalories:  getUint16Field(g, 12),
		AvgSpeed:          getUint16Field(g, 13),
		MaxSpeed:          getUint16Field(g, 14),
		AvgHeartRate:      getUint8Field(g, 15),
		MaxHeartRate:      getUint8Field(g, 16),
		AvgCadence:        getUint8Field(g, 17),
		MaxCadence:        getUint8Field(g, 18),
		AvgPower:          getUint16Field(g, 19),
		MaxPower:          getUint16Field(g, 20),
		TotalAscent:       getUint16Field(g, 21),
		TotalDescent:      getUint16Field(g, 22),
		Intensity:         Intensity(getUint8Field(g, 23)),
		LapTrigger:        LapTrigger(getUint8Field(g, 24)),
		Sport:             Sport(getUint8Field(g, 25)),
		SubSport:          SubSport(getUint8Field(g, 73)),
		EventGroup:        getUint8Field(g, 26),
		NumLengths:        getUint16Field(g, 32),
		NormalizedPower:   getUint16Field(g, 33),
		SwimStroke:        SwimStroke(getUint8Field(g, 38)),
		EnhancedAvgSpeed:  getUint32Field(g, 110),
		EnhancedMaxSpeed:  getUint32Field(g, 111),
	}
}

func (d *Decoder) convertRecordMesg(g *GenericMessage) *RecordMesg {
	return &RecordMesg{
		Timestamp:                  DateTime(getUint32Field(g, 253)),
		PositionLat:                getInt32Field(g, 0),
		PositionLong:               getInt32Field(g, 1),
		Altitude:                   getUint16Field(g, 2),
		HeartRate:                  getUint8Field(g, 3),
		Cadence:                    getUint8Field(g, 4),
		Distance:                   getUint32Field(g, 5),
		Speed:                      getUint16Field(g, 6),
		Power:                      getUint16Field(g, 7),
		CompressedSpeedDistance:    getBytesField(g, 8),
		Grade:                      getInt16Field(g, 9),
		Resistance:                 getUint8Field(g, 10),
		TimeFromCourse:             getInt32Field(g, 11),
		CycleLength:                getUint8Field(g, 12),
		Temperature:                getInt8Field(g, 13),
		Cycles:                     getUint8Field(g, 18),
		TotalCycles:                getUint32Field(g, 19),
		CompressedAccumulatedPower: getUint16Field(g, 28),
		AccumulatedPower:           getUint32Field(g, 29),
		LeftRightBalance:           LeftRightBalance(getUint8Field(g, 30)),
		GpsAccuracy:                getUint8Field(g, 31),
		VerticalSpeed:              getInt16Field(g, 32),
		Calories:                   getUint16Field(g, 33),
		VerticalOscillation:        getUint16Field(g, 39),
		StanceTimePercent:          getUint16Field(g, 40),
		StanceTime:                 getUint16Field(g, 41),
		ActivityType:               ActivityType(getUint8Field(g, 42)),
		LeftTorqueEffectiveness:    getUint8Field(g, 43),
		RightTorqueEffectiveness:   getUint8Field(g, 44),
		LeftPedalSmoothness:        getUint8Field(g, 45),
		RightPedalSmoothness:       getUint8Field(g, 46),
		CombinedPedalSmoothness:    getUint8Field(g, 47),
		Time128:                    getUint8Field(g, 48),
		StrokeType:                 SwimStroke(getUint8Field(g, 49)),
		Zone:                       getUint8Field(g, 50),
		BallSpeed:                  getUint16Field(g, 51),
		Cadence256:                 getUint16Field(g, 52),
		FractionalCadence:          getUint8Field(g, 53),
		DeviceIndex:                getUint8Field(g, 62),
		LeftPco:                    getInt8Field(g, 67),
		RightPco:                   getInt8Field(g, 68),
		EnhancedSpeed:              getUint32Field(g, 73),
		EnhancedAltitude:           getUint32Field(g, 78),
		BatterySoc:                 getUint8Field(g, 81),
		MotorPower:                 getUint16Field(g, 82),
		VerticalRatio:              getUint16Field(g, 83),
		StanceTimeBalance:          getUint16Field(g, 84),
		StepLength:                 getUint16Field(g, 85),
		AbsolutePressure:           getUint32Field(g, 91),
		Depth:                      getUint32Field(g, 92),
		NextStopDepth:              getUint32Field(g, 93),
		NextStopTime:               getUint32Field(g, 94),
		TimeToSurface:              getUint32Field(g, 95),
		NdlTime:                    getUint32Field(g, 96),
		CnsLoad:                    getUint8Field(g, 97),
		N2Load:                     getUint16Field(g, 98),
		RespirationRate:            getUint8Field(g, 108),
		EnhancedRespirationRate:    getUint16Field(g, 109),
		Sdps:                       getUint16Field(g, 192), // Distance per stroke
		EbikeTravelRange:           getUint16Field(g, 117),
		EbikeAssistMode:            getUint8Field(g, 118),
		EbikeAssistLevelPercent:    getUint8Field(g, 119),
		CoreTemperature:            getUint16Field(g, 139),
	}
}

func (d *Decoder) convertEventMesg(g *GenericMessage) *EventMesg {
	return &EventMesg{
		Timestamp:     DateTime(getUint32Field(g, 253)),
		Event:         Event(getUint8Field(g, 0)),
		EventType:     EventType(getUint8Field(g, 1)),
		Data16:        getUint16Field(g, 2),
		Data:          getUint32Field(g, 3),
		EventGroup:    getUint8Field(g, 4),
		Score:         getUint16Field(g, 7),
		OpponentScore: getUint16Field(g, 8),
		FrontGearNum:  getUint8Field(g, 9),
		FrontGear:     getUint8Field(g, 10),
		RearGearNum:   getUint8Field(g, 11),
		RearGear:      getUint8Field(g, 12),
		DeviceIndex:   getUint8Field(g, 13),
	}
}

func (d *Decoder) convertUserProfileMesg(g *GenericMessage) *UserProfileMesg {
	return &UserProfileMesg{
		MessageIndex:               getUint16Field(g, 254),
		FriendlyName:               getStringField(g, 0),
		Gender:                     Gender(getUint8Field(g, 1)),
		Age:                        getUint8Field(g, 2),
		Height:                     getUint8Field(g, 3),
		Weight:                     getUint16Field(g, 4),
		Language:                   Language(getUint8Field(g, 5)),
		RestingHeartRate:           getUint8Field(g, 8),
		DefaultMaxRunningHeartRate: getUint8Field(g, 9),
		DefaultMaxBikingHeartRate:  getUint8Field(g, 10),
		DefaultMaxHeartRate:        getUint8Field(g, 11),
	}
}

func (d *Decoder) convertSportMesg(g *GenericMessage) *SportMesg {
	return &SportMesg{
		Sport:    Sport(getUint8Field(g, 0)),
		SubSport: SubSport(getUint8Field(g, 1)),
		Name:     getStringField(g, 3),
	}
}

func (d *Decoder) convertHrvMesg(g *GenericMessage) *HrvMesg {
	return &HrvMesg{
		Time: getUint16ArrayField(g, 0),
	}
}

func (d *Decoder) convertDeveloperDataIdMesg(g *GenericMessage) *DeveloperDataIdMesg {
	return &DeveloperDataIdMesg{
		DeveloperId:        getBytesField(g, 0),
		ApplicationId:      getBytesField(g, 1),
		ManufacturerId:     Manufacturer(getUint16Field(g, 2)),
		DeveloperDataIndex: getUint8Field(g, 3),
		ApplicationVersion: getUint32Field(g, 4),
	}
}

func (d *Decoder) convertFieldDescriptionMesg(g *GenericMessage) *FieldDescriptionMesg {
	return &FieldDescriptionMesg{
		DeveloperDataIndex:    getUint8Field(g, 0),
		FieldDefinitionNumber: getUint8Field(g, 1),
		FitBaseTypeId:         getUint8Field(g, 2),
		FieldName:             getStringField(g, 3),
		Array:                 getUint8Field(g, 4),
		Components:            getStringField(g, 5),
		Scale:                 getUint8Field(g, 6),
		Offset:                getInt8Field(g, 7),
		Units:                 getStringField(g, 8),
		Bits:                  getStringField(g, 9),
		Accumulate:            getStringField(g, 10),
		FitBaseUnitId:         FitBaseUnit(getUint16Field(g, 13)),
		NativeMesgNum:         MesgNum(getUint16Field(g, 14)),
		NativeFieldNum:        getUint8Field(g, 15),
	}
}

func (d *Decoder) convertZonesTargetMesg(g *GenericMessage) *ZonesTargetMesg {
	return &ZonesTargetMesg{
		MaxHeartRate:             getUint8Field(g, 1),
		ThresholdHeartRate:       getUint8Field(g, 2),
		FunctionalThresholdPower: getUint16Field(g, 3),
		HrCalcType:               getUint8Field(g, 5),
		PwrCalcType:              getUint8Field(g, 7),
	}
}

func (d *Decoder) convertHrZoneMesg(g *GenericMessage) *HrZoneMesg {
	return &HrZoneMesg{
		MessageIndex: getUint16Field(g, 254),
		HighBpm:      getUint8Field(g, 1),
		Name:         getStringField(g, 2),
	}
}

func (d *Decoder) convertPowerZoneMesg(g *GenericMessage) *PowerZoneMesg {
	return &PowerZoneMesg{
		MessageIndex: getUint16Field(g, 254),
		HighValue:    getUint16Field(g, 1),
		Name:         getStringField(g, 2),
	}
}

// addMessageToFile adds a decoded message to the appropriate slice in FitFile
func (d *Decoder) addMessageToFile(f *FitFile, mesg Message) {
	f.AllMessages = append(f.AllMessages, mesg)

	switch m := mesg.(type) {
	case *FileIdMesg:
		f.FileId = m
	case *FileCreatorMesg:
		f.FileCreator = m
	case *ActivityMesg:
		f.Activities = append(f.Activities, m)
	case *SessionMesg:
		f.Sessions = append(f.Sessions, m)
	case *LapMesg:
		f.Laps = append(f.Laps, m)
	case *RecordMesg:
		f.Records = append(f.Records, m)
	case *EventMesg:
		f.Events = append(f.Events, m)
	case *DeviceInfoMesg:
		f.DeviceInfos = append(f.DeviceInfos, m)
	case *UserProfileMesg:
		f.UserProfiles = append(f.UserProfiles, m)
	case *SportMesg:
		f.Sports = append(f.Sports, m)
	case *HrvMesg:
		f.Hrvs = append(f.Hrvs, m)
	case *HrZoneMesg:
		f.HrZones = append(f.HrZones, m)
	case *PowerZoneMesg:
		f.PowerZones = append(f.PowerZones, m)
	case *ZonesTargetMesg:
		f.ZonesTargets = append(f.ZonesTargets, m)
	case *DeveloperDataIdMesg:
		f.DeveloperDataIds = append(f.DeveloperDataIds, m)
	case *FieldDescriptionMesg:
		f.FieldDescriptions = append(f.FieldDescriptions, m)
	case *GenericMessage:
		f.UnknownMessages = append(f.UnknownMessages, m)
	}
}

// DecodeFile decodes a FIT file from bytes
func DecodeFile(data []byte) (*FitFile, error) {
	reader := bytes.NewReader(data)
	decoder := NewDecoder(reader)
	return decoder.Decode()
}
