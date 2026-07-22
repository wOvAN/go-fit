package fit

import "time"

// Message is the interface that all FIT messages implement
type Message interface {
	GetMesgNum() MesgNum
	GetName() string
}

// FileHeader represents the FIT file header
type FileHeader struct {
	Size            uint8
	ProtocolVersion uint8
	ProfileVersion  uint16
	DataSize        uint32
	DataType        string
	CRC             uint16
}

// GetProtocolVersionMajor returns the major protocol version
func (h *FileHeader) GetProtocolVersionMajor() uint8 {
	return (h.ProtocolVersion >> ProtocolVersionMajorShift) & 0x0F
}

// GetProtocolVersionMinor returns the minor protocol version
func (h *FileHeader) GetProtocolVersionMinor() uint8 {
	return h.ProtocolVersion & 0x0F
}

// GetProfileVersionMajor returns the major profile version
func (h *FileHeader) GetProfileVersionMajor() uint16 {
	return h.ProfileVersion / ProfileVersionScale
}

// GetProfileVersionMinor returns the minor profile version
func (h *FileHeader) GetProfileVersionMinor() uint16 {
	return h.ProfileVersion % ProfileVersionScale
}

// FieldDefinition represents a field in a message definition
type FieldDefinition struct {
	FieldDefNum uint8
	Size        uint8
	BaseType    BaseType
}

// DeveloperFieldDefinition represents a developer field in a message definition
type DeveloperFieldDefinition struct {
	FieldNum           uint8
	Size               uint8
	DeveloperDataIndex uint8
}

// MessageDefinition represents a FIT message definition
type MessageDefinition struct {
	LocalMesgNum        uint8
	Reserved            uint8
	Architecture        uint8
	GlobalMesgNum       MesgNum
	NumFields           uint8
	FieldDefinitions    []FieldDefinition
	NumDevFields        uint8
	DevFieldDefinitions []DeveloperFieldDefinition
}

// Field represents a decoded field value
type Field struct {
	Num      uint8
	Name     string
	Value    any
	RawValue any
	Units    string
	Scale    float64
	Offset   float64
}

// GetScaledValue returns the value with scale and offset applied
func (f *Field) GetScaledValue() float64 {
	return ApplyScaleOffset(f.RawValue, f.Scale, f.Offset)
}

// DeveloperField represents a developer-defined field
type DeveloperField struct {
	Num                uint8
	DeveloperDataIndex uint8
	Name               string
	Value              any
	Units              string
}

// GenericMessage represents any FIT message with raw field values
type GenericMessage struct {
	MesgNum         MesgNum
	LocalMesgNum    uint8
	Fields          map[uint8]*Field
	DeveloperFields []*DeveloperField
}

// GetMesgNum implements the Message interface
func (m *GenericMessage) GetMesgNum() MesgNum {
	return m.MesgNum
}

// GetName implements the Message interface
func (m *GenericMessage) GetName() string {
	return GetMesgNumName(m.MesgNum)
}

// GetField returns a field by its field definition number
func (m *GenericMessage) GetField(fieldNum uint8) *Field {
	return m.Fields[fieldNum]
}

// GetFieldValue returns the value of a field by its number
func (m *GenericMessage) GetFieldValue(fieldNum uint8) any {
	if f := m.Fields[fieldNum]; f != nil {
		return f.Value
	}
	return nil
}

// FileIdMesg represents the file_id message (message 0)
type FileIdMesg struct {
	Type         File
	Manufacturer Manufacturer
	Product      uint16
	SerialNumber uint32
	TimeCreated  DateTime
	Number       uint16
	ProductName  string
}

// GetMesgNum implements the Message interface
func (m *FileIdMesg) GetMesgNum() MesgNum { return MesgNumFileId }

// GetName implements the Message interface
func (m *FileIdMesg) GetName() string { return "file_id" }

// GetTimeCreated returns the time created as time.Time
func (m *FileIdMesg) GetTimeCreated() time.Time {
	return m.TimeCreated.Time()
}

// FileCreatorMesg represents the file_creator message (message 49)
type FileCreatorMesg struct {
	SoftwareVersion uint16
	HardwareVersion uint8
}

// GetMesgNum implements the Message interface
func (m *FileCreatorMesg) GetMesgNum() MesgNum { return MesgNumFileCreator }

// GetName implements the Message interface
func (m *FileCreatorMesg) GetName() string { return "file_creator" }

// DeviceInfoMesg represents the device_info message (message 23)
type DeviceInfoMesg struct {
	Timestamp           DateTime
	DeviceIndex         uint8
	DeviceType          DeviceType
	Manufacturer        Manufacturer
	SerialNumber        uint32
	Product             uint16
	SoftwareVersion     uint16
	HardwareVersion     uint8
	CumOperatingTime    uint32
	BatteryVoltage      uint16
	BatteryStatus       BatteryStatus
	SensorPosition      uint8
	Descriptor          string
	AntTransmissionType uint8
	AntDeviceNumber     uint16
	AntNetwork          uint8
	SourceType          SourceType
	ProductName         string
}

// GetMesgNum implements the Message interface
func (m *DeviceInfoMesg) GetMesgNum() MesgNum { return MesgNumDeviceInfo }

// GetName implements the Message interface
func (m *DeviceInfoMesg) GetName() string { return "device_info" }

// GetTimestamp returns the timestamp as time.Time
func (m *DeviceInfoMesg) GetTimestamp() time.Time {
	return m.Timestamp.Time()
}

// GetSoftwareVersionScaled returns the software version scaled
func (m *DeviceInfoMesg) GetSoftwareVersionScaled() float64 {
	return float64(m.SoftwareVersion) / 100.0
}

// GetBatteryVoltageScaled returns battery voltage in volts
func (m *DeviceInfoMesg) GetBatteryVoltageScaled() float64 {
	return float64(m.BatteryVoltage) / 256.0
}

// ActivityMesg represents the activity message (message 34)
type ActivityMesg struct {
	Timestamp      DateTime
	TotalTimerTime uint32 // 1000 * s + 0
	NumSessions    uint16
	Type           ActivityType
	Event          Event
	EventType      EventType
	LocalTimestamp LocalDateTime
	EventGroup     uint8
}

// GetMesgNum implements the Message interface
func (m *ActivityMesg) GetMesgNum() MesgNum { return MesgNumActivity }

// GetName implements the Message interface
func (m *ActivityMesg) GetName() string { return "activity" }

// GetTimestamp returns the timestamp as time.Time
func (m *ActivityMesg) GetTimestamp() time.Time {
	return m.Timestamp.Time()
}

// GetTotalTimerTimeScaled returns total timer time in seconds
func (m *ActivityMesg) GetTotalTimerTimeScaled() float64 {
	return float64(m.TotalTimerTime) / 1000.0
}

// SessionMesg represents the session message (message 18)
type SessionMesg struct {
	MessageIndex                 uint16
	Timestamp                    DateTime
	Event                        Event
	EventType                    EventType
	StartTime                    DateTime
	StartPositionLat             int32
	StartPositionLong            int32
	Sport                        Sport
	SubSport                     SubSport
	TotalElapsedTime             uint32 // 1000 * s
	TotalTimerTime               uint32 // 1000 * s
	TotalDistance                uint32 // 100 * m
	TotalCycles                  uint32
	TotalCalories                uint16
	TotalFatCalories             uint16
	AvgSpeed                     uint16 // 1000 * m/s
	MaxSpeed                     uint16 // 1000 * m/s
	AvgHeartRate                 uint8
	MaxHeartRate                 uint8
	AvgCadence                   uint8
	MaxCadence                   uint8
	AvgPower                     uint16
	MaxPower                     uint16
	TotalAscent                  uint16
	TotalDescent                 uint16
	NumLaps                      uint16
	NormalizedPower              uint16
	TrainingStressScore          uint16 // 10 * tss
	IntensityFactor              uint16 // 1000 * if
	LeftRightBalance             uint16
	AvgLeftTorqueEffectiveness   float32
	AvgRightTorqueEffectiveness  float32
	AvgLeftPedalSmoothness       float32
	AvgRightPedalSmoothness      float32
	AvgCombinedPedalSmoothness   float32
	AvgTemperature               int8
	MaxTemperature               int8
	TotalWork                    uint32
	AvgAltitude                  uint16 // 5 * m + 500
	MaxAltitude                  uint16 // 5 * m + 500
	MinAltitude                  uint16 // 5 * m + 500
	AvgGrade                     int16  // 100 * %
	MaxPosGrade                  int16  // 100 * %
	MaxNegGrade                  int16  // 100 * %
	TotalTrainingEffect          float32
	TotalAnaerobicTrainingEffect float32
	Trigger                      SessionTrigger
	FirstLapIndex                uint16
	SwimStroke                   SwimStroke
	PoolLength                   uint16 // 100 * m
	PoolLengthUnit               DisplayMeasure
	ThresholdPower               uint16
	EnhancedAvgSpeed             uint32 // 1000 * m/s
	EnhancedMaxSpeed             uint32 // 1000 * m/s
	EnhancedAvgAltitude          uint32 // 5 * m + 500
	EnhancedMinAltitude          uint32 // 5 * m + 500
	EnhancedMaxAltitude          uint32 // 5 * m + 500
}

// GetMesgNum implements the Message interface
func (m *SessionMesg) GetMesgNum() MesgNum { return MesgNumSession }

// GetName implements the Message interface
func (m *SessionMesg) GetName() string { return "session" }

// GetTimestamp returns the timestamp as time.Time
func (m *SessionMesg) GetTimestamp() time.Time {
	return m.Timestamp.Time()
}

// GetStartTime returns the start time as time.Time
func (m *SessionMesg) GetStartTime() time.Time {
	return m.StartTime.Time()
}

// GetTotalElapsedTimeScaled returns total elapsed time in seconds
func (m *SessionMesg) GetTotalElapsedTimeScaled() float64 {
	return float64(m.TotalElapsedTime) / 1000.0
}

// GetTotalTimerTimeScaled returns total timer time in seconds
func (m *SessionMesg) GetTotalTimerTimeScaled() float64 {
	return float64(m.TotalTimerTime) / 1000.0
}

// GetTotalDistanceScaled returns total distance in meters
func (m *SessionMesg) GetTotalDistanceScaled() float64 {
	return float64(m.TotalDistance) / 100.0
}

// GetAvgSpeedScaled returns average speed in m/s
func (m *SessionMesg) GetAvgSpeedScaled() float64 {
	if m.EnhancedAvgSpeed != Uint32Invalid && m.EnhancedAvgSpeed != 0 {
		return float64(m.EnhancedAvgSpeed) / 1000.0
	}
	return float64(m.AvgSpeed) / 1000.0
}

// GetMaxSpeedScaled returns max speed in m/s
func (m *SessionMesg) GetMaxSpeedScaled() float64 {
	if m.EnhancedMaxSpeed != Uint32Invalid && m.EnhancedMaxSpeed != 0 {
		return float64(m.EnhancedMaxSpeed) / 1000.0
	}
	return float64(m.MaxSpeed) / 1000.0
}

// GetStartPositionLatDegrees returns start latitude in degrees
func (m *SessionMesg) GetStartPositionLatDegrees() float64 {
	return SemicirclesToDegrees(m.StartPositionLat)
}

// GetStartPositionLongDegrees returns start longitude in degrees
func (m *SessionMesg) GetStartPositionLongDegrees() float64 {
	return SemicirclesToDegrees(m.StartPositionLong)
}

// LapMesg represents the lap message (message 19)
type LapMesg struct {
	MessageIndex        uint16
	Timestamp           DateTime
	Event               Event
	EventType           EventType
	StartTime           DateTime
	StartPositionLat    int32
	StartPositionLong   int32
	EndPositionLat      int32
	EndPositionLong     int32
	TotalElapsedTime    uint32 // 1000 * s
	TotalTimerTime      uint32 // 1000 * s
	TotalDistance       uint32 // 100 * m
	TotalCycles         uint32
	TotalCalories       uint16
	TotalFatCalories    uint16
	AvgSpeed            uint16 // 1000 * m/s
	MaxSpeed            uint16 // 1000 * m/s
	AvgHeartRate        uint8
	MaxHeartRate        uint8
	AvgCadence          uint8
	MaxCadence          uint8
	AvgPower            uint16
	MaxPower            uint16
	TotalAscent         uint16
	TotalDescent        uint16
	Intensity           Intensity
	LapTrigger          LapTrigger
	Sport               Sport
	SubSport            SubSport
	EventGroup          uint8
	NumLengths          uint16
	NormalizedPower     uint16
	LeftRightBalance    uint16
	FirstLengthIndex    uint16
	AvgStrokeDistance   uint16 // 100 * m
	SwimStroke          SwimStroke
	NumActiveLengths    uint16
	TotalWork           uint32
	AvgAltitude         uint16 // 5 * m + 500
	MaxAltitude         uint16 // 5 * m + 500
	MinAltitude         uint16 // 5 * m + 500
	GpsAccuracy         uint8
	AvgGrade            int16 // 100 * %
	AvgPosGrade         int16 // 100 * %
	AvgNegGrade         int16 // 100 * %
	MaxPosGrade         int16 // 100 * %
	MaxNegGrade         int16 // 100 * %
	AvgTemperature      int8
	MaxTemperature      int8
	EnhancedAvgSpeed    uint32 // 1000 * m/s
	EnhancedMaxSpeed    uint32 // 1000 * m/s
	EnhancedAvgAltitude uint32 // 5 * m + 500
	EnhancedMinAltitude uint32 // 5 * m + 500
	EnhancedMaxAltitude uint32 // 5 * m + 500
}

// GetMesgNum implements the Message interface
func (m *LapMesg) GetMesgNum() MesgNum { return MesgNumLap }

// GetName implements the Message interface
func (m *LapMesg) GetName() string { return "lap" }

// GetTimestamp returns the timestamp as time.Time
func (m *LapMesg) GetTimestamp() time.Time {
	return m.Timestamp.Time()
}

// GetStartTime returns the start time as time.Time
func (m *LapMesg) GetStartTime() time.Time {
	return m.StartTime.Time()
}

// GetTotalElapsedTimeScaled returns total elapsed time in seconds
func (m *LapMesg) GetTotalElapsedTimeScaled() float64 {
	return float64(m.TotalElapsedTime) / 1000.0
}

// GetTotalTimerTimeScaled returns total timer time in seconds
func (m *LapMesg) GetTotalTimerTimeScaled() float64 {
	return float64(m.TotalTimerTime) / 1000.0
}

// GetTotalDistanceScaled returns total distance in meters
func (m *LapMesg) GetTotalDistanceScaled() float64 {
	return float64(m.TotalDistance) / 100.0
}

// GetAvgSpeedScaled returns average speed in m/s
func (m *LapMesg) GetAvgSpeedScaled() float64 {
	if m.EnhancedAvgSpeed != Uint32Invalid && m.EnhancedAvgSpeed != 0 {
		return float64(m.EnhancedAvgSpeed) / 1000.0
	}
	return float64(m.AvgSpeed) / 1000.0
}

// GetMaxSpeedScaled returns max speed in m/s
func (m *LapMesg) GetMaxSpeedScaled() float64 {
	if m.EnhancedMaxSpeed != Uint32Invalid && m.EnhancedMaxSpeed != 0 {
		return float64(m.EnhancedMaxSpeed) / 1000.0
	}
	return float64(m.MaxSpeed) / 1000.0
}

// RecordMesg represents the record message (message 20)
type RecordMesg struct {
	Timestamp                     DateTime
	PositionLat                   int32  // semicircles
	PositionLong                  int32  // semicircles
	Altitude                      uint16 // 5 * m + 500
	HeartRate                     uint8  // bpm
	Cadence                       uint8  // rpm
	Distance                      uint32 // 100 * m
	Speed                         uint16 // 1000 * m/s
	Power                         uint16 // watts
	CompressedSpeedDistance       []byte
	Grade                         int16 // 100 * %
	Resistance                    uint8
	TimeFromCourse                int32 // 1000 * s
	CycleLength                   uint8 // 100 * m
	Temperature                   int8  // C
	Speed1s                       []uint8
	Cycles                        uint8
	TotalCycles                   uint32
	CompressedAccumulatedPower    uint16
	AccumulatedPower              uint32 // watts
	LeftRightBalance              LeftRightBalance
	GpsAccuracy                   uint8 // m
	VerticalSpeed                 int16 // 1000 * m/s
	Calories                      uint16
	VerticalOscillation           uint16 // 10 * mm
	StanceTimePercent             uint16 // 100 * %
	StanceTime                    uint16 // 10 * ms
	ActivityType                  ActivityType
	LeftTorqueEffectiveness       uint8 // 2 * %
	RightTorqueEffectiveness      uint8 // 2 * %
	LeftPedalSmoothness           uint8 // 2 * %
	RightPedalSmoothness          uint8 // 2 * %
	CombinedPedalSmoothness       uint8 // 2 * %
	Time128                       uint8
	StrokeType                    SwimStroke
	Zone                          uint8
	BallSpeed                     uint16 // 100 * m/s
	Cadence256                    uint16 // 256 * rpm
	FractionalCadence             uint8  // 128 * rpm
	TotalHemoglobinConc           uint16 // 100 * g/dL
	TotalHemoglobinConcMin        uint16 // 100 * g/dL
	TotalHemoglobinConcMax        uint16 // 100 * g/dL
	SaturatedHemoglobinPercent    uint16 // 10 * %
	SaturatedHemoglobinPercentMin uint16 // 10 * %
	SaturatedHemoglobinPercentMax uint16 // 10 * %
	DeviceIndex                   uint8
	LeftPco                       int8 // mm
	RightPco                      int8 // mm
	LeftPowerPhase                []uint8
	LeftPowerPhasePeak            []uint8
	RightPowerPhase               []uint8
	RightPowerPhasePeak           []uint8
	EnhancedSpeed                 uint32 // 1000 * m/s
	EnhancedAltitude              uint32 // 5 * m + 500
	BatterySoc                    uint8  // 2 * %
	MotorPower                    uint16 // watts
	VerticalRatio                 uint16 // 100 * %
	StanceTimeBalance             uint16 // 100 * %
	StepLength                    uint16 // 10 * mm
	AbsolutePressure              uint32 // Pa
	Depth                         uint32 // 1000 * m
	NextStopDepth                 uint32 // 1000 * m
	NextStopTime                  uint32 // 1 * s
	TimeToSurface                 uint32 // 1 * s
	NdlTime                       uint32 // 1 * s
	CnsLoad                       uint8  // %
	N2Load                        uint16 // 1 * %
	RespirationRate               uint8  // breaths per minute
	EnhancedRespirationRate       uint16 // 100 * breaths/min
	Sdps                          uint16 // 100 * cm (Distance per stroke - Vaaka sensor)
	Grit                          float32
	Flow                          float32
	EbikeTravelRange              uint16 // km
	EbikeAssistMode               uint8
	EbikeAssistLevelPercent       uint8  // %
	AirTimeRemaining              uint32 // s
	PressureSac                   uint16 // 100 * L/min
	VolumeSac                     uint16 // 100 * L/min
	RmvPercentage                 uint16 // %
	CoreTemperature               uint16 // 100 * C
}

// GetMesgNum implements the Message interface
func (m *RecordMesg) GetMesgNum() MesgNum { return MesgNumRecord }

// GetName implements the Message interface
func (m *RecordMesg) GetName() string { return "record" }

// GetTimestamp returns the timestamp as time.Time
func (m *RecordMesg) GetTimestamp() time.Time {
	return m.Timestamp.Time()
}

// GetPositionLatDegrees returns latitude in degrees
func (m *RecordMesg) GetPositionLatDegrees() float64 {
	if m.PositionLat == Sint32Invalid {
		return 0
	}
	return SemicirclesToDegrees(m.PositionLat)
}

// GetPositionLongDegrees returns longitude in degrees
func (m *RecordMesg) GetPositionLongDegrees() float64 {
	if m.PositionLong == Sint32Invalid {
		return 0
	}
	return SemicirclesToDegrees(m.PositionLong)
}

// GetAltitudeScaled returns altitude in meters
func (m *RecordMesg) GetAltitudeScaled() float64 {
	if m.EnhancedAltitude != Uint32Invalid && m.EnhancedAltitude != 0 {
		return float64(m.EnhancedAltitude)/5.0 - 500.0
	}
	if m.Altitude == Uint16Invalid {
		return 0
	}
	return float64(m.Altitude)/5.0 - 500.0
}

// GetDistanceScaled returns distance in meters
func (m *RecordMesg) GetDistanceScaled() float64 {
	if m.Distance == Uint32Invalid {
		return 0
	}
	return float64(m.Distance) / 100.0
}

// GetSpeedScaled returns speed in m/s
func (m *RecordMesg) GetSpeedScaled() float64 {
	if m.EnhancedSpeed != Uint32Invalid && m.EnhancedSpeed != 0 {
		return float64(m.EnhancedSpeed) / 1000.0
	}
	if m.Speed == Uint16Invalid {
		return 0
	}
	return float64(m.Speed) / 1000.0
}

// GetGradeScaled returns grade as percentage
func (m *RecordMesg) GetGradeScaled() float64 {
	if m.Grade == Sint16Invalid {
		return 0
	}
	return float64(m.Grade) / 100.0
}

// GetVerticalSpeedScaled returns vertical speed in m/s
func (m *RecordMesg) GetVerticalSpeedScaled() float64 {
	if m.VerticalSpeed == Sint16Invalid {
		return 0
	}
	return float64(m.VerticalSpeed) / 1000.0
}

// GetCadence256Scaled returns cadence from the 256 scale
func (m *RecordMesg) GetCadence256Scaled() float64 {
	if m.Cadence256 == Uint16Invalid {
		return float64(m.Cadence)
	}
	return float64(m.Cadence256) / 256.0
}

// HasPosition returns true if the record has valid GPS coordinates
func (m *RecordMesg) HasPosition() bool {
	return m.PositionLat != Sint32Invalid && m.PositionLong != Sint32Invalid
}

// EventMesg represents the event message (message 21)
type EventMesg struct {
	Timestamp           DateTime
	Event               Event
	EventType           EventType
	Data16              uint16
	Data                uint32
	EventGroup          uint8
	Score               uint16
	OpponentScore       uint16
	FrontGearNum        uint8
	FrontGear           uint8
	RearGearNum         uint8
	RearGear            uint8
	DeviceIndex         uint8
	RadarThreatLevelMax uint8
	RadarThreatCount    uint8
}

// GetMesgNum implements the Message interface
func (m *EventMesg) GetMesgNum() MesgNum { return MesgNumEvent }

// GetName implements the Message interface
func (m *EventMesg) GetName() string { return "event" }

// GetTimestamp returns the timestamp as time.Time
func (m *EventMesg) GetTimestamp() time.Time {
	return m.Timestamp.Time()
}

// UserProfileMesg represents the user_profile message (message 3)
type UserProfileMesg struct {
	MessageIndex               uint16
	FriendlyName               string
	Gender                     Gender
	Age                        uint8
	Height                     uint8  // cm
	Weight                     uint16 // 10 * kg
	Language                   Language
	ElevSetting                DisplayMeasure
	WeightSetting              DisplayMeasure
	RestingHeartRate           uint8
	DefaultMaxRunningHeartRate uint8
	DefaultMaxBikingHeartRate  uint8
	DefaultMaxHeartRate        uint8
	HrSetting                  DisplayMeasure
	SpeedSetting               DisplayMeasure
	DistSetting                DisplayMeasure
	PowerSetting               DisplayMeasure
	ActivityClass              uint8
	PositionSetting            DisplayMeasure
	TemperatureSetting         DisplayMeasure
	LocalId                    uint16
	GlobalId                   []byte
	HeightSetting              DisplayMeasure
	UserRunningStepLength      uint16 // 1000 * m
	UserWalkingStepLength      uint16 // 1000 * m
	SleepTime                  uint32 // time of day in seconds
	WakeTime                   uint32 // time of day in seconds
}

// GetMesgNum implements the Message interface
func (m *UserProfileMesg) GetMesgNum() MesgNum { return MesgNumUserProfile }

// GetName implements the Message interface
func (m *UserProfileMesg) GetName() string { return "user_profile" }

// GetWeightScaled returns weight in kg
func (m *UserProfileMesg) GetWeightScaled() float64 {
	return float64(m.Weight) / 10.0
}

// SportMesg represents the sport message (message 12)
type SportMesg struct {
	Sport    Sport
	SubSport SubSport
	Name     string
}

// GetMesgNum implements the Message interface
func (m *SportMesg) GetMesgNum() MesgNum { return MesgNumSport }

// GetName implements the Message interface
func (m *SportMesg) GetName() string { return "sport" }

// WorkoutMesg represents the workout message (message 26)
type WorkoutMesg struct {
	Sport          Sport
	Capabilities   WorkoutCapabilities
	NumValidSteps  uint16
	WktName        string
	SubSport       SubSport
	PoolLength     uint16 // 100 * m
	PoolLengthUnit DisplayMeasure
}

// GetMesgNum implements the Message interface
func (m *WorkoutMesg) GetMesgNum() MesgNum { return MesgNumWorkout }

// GetName implements the Message interface
func (m *WorkoutMesg) GetName() string { return "workout" }

// CourseMesg represents the course message (message 31)
type CourseMesg struct {
	Sport        Sport
	Name         string
	Capabilities uint32
	SubSport     SubSport
}

// GetMesgNum implements the Message interface
func (m *CourseMesg) GetMesgNum() MesgNum { return MesgNumCourse }

// GetName implements the Message interface
func (m *CourseMesg) GetName() string { return "course" }

// CoursePointMesg represents the course_point message (message 32)
type CoursePointMesg struct {
	MessageIndex uint16
	Timestamp    DateTime
	PositionLat  int32
	PositionLong int32
	Distance     uint32 // 100 * m
	Type         CoursePoint
	Name         string
	Favorite     uint8
}

// GetMesgNum implements the Message interface
func (m *CoursePointMesg) GetMesgNum() MesgNum { return MesgNumCoursePoint }

// GetName implements the Message interface
func (m *CoursePointMesg) GetName() string { return "course_point" }

// GetPositionLatDegrees returns latitude in degrees
func (m *CoursePointMesg) GetPositionLatDegrees() float64 {
	return SemicirclesToDegrees(m.PositionLat)
}

// GetPositionLongDegrees returns longitude in degrees
func (m *CoursePointMesg) GetPositionLongDegrees() float64 {
	return SemicirclesToDegrees(m.PositionLong)
}

// GetDistanceScaled returns distance in meters
func (m *CoursePointMesg) GetDistanceScaled() float64 {
	return float64(m.Distance) / 100.0
}

// HrvMesg represents the hrv message (message 78)
type HrvMesg struct {
	Time []uint16 // 1000 * s - RR intervals
}

// GetMesgNum implements the Message interface
func (m *HrvMesg) GetMesgNum() MesgNum { return MesgNumHrv }

// GetName implements the Message interface
func (m *HrvMesg) GetName() string { return "hrv" }

// GetTimeScaled returns RR intervals in milliseconds
func (m *HrvMesg) GetTimeScaled() []float64 {
	result := make([]float64, len(m.Time))
	for i, t := range m.Time {
		if t != Uint16Invalid {
			result[i] = float64(t) / 1000.0 * 1000.0 // Convert to ms
		}
	}
	return result
}

// DeveloperDataIdMesg represents the developer_data_id message (message 207)
type DeveloperDataIdMesg struct {
	DeveloperId        []byte
	ApplicationId      []byte
	ManufacturerId     Manufacturer
	DeveloperDataIndex uint8
	ApplicationVersion uint32
}

// GetMesgNum implements the Message interface
func (m *DeveloperDataIdMesg) GetMesgNum() MesgNum { return MesgNumDeveloperDataId }

// GetName implements the Message interface
func (m *DeveloperDataIdMesg) GetName() string { return "developer_data_id" }

// FieldDescriptionMesg represents the field_description message (message 206)
type FieldDescriptionMesg struct {
	DeveloperDataIndex    uint8
	FieldDefinitionNumber uint8
	FitBaseTypeId         uint8
	FieldName             string
	Array                 uint8
	Components            string
	Scale                 uint8
	Offset                int8
	Units                 string
	Bits                  string
	Accumulate            string
	FitBaseUnitId         FitBaseUnit
	NativeMesgNum         MesgNum
	NativeFieldNum        uint8
}

// GetMesgNum implements the Message interface
func (m *FieldDescriptionMesg) GetMesgNum() MesgNum { return MesgNumFieldDescription }

// GetName implements the Message interface
func (m *FieldDescriptionMesg) GetName() string { return "field_description" }

// ZonesTargetMesg represents the zones_target message (message 7)
type ZonesTargetMesg struct {
	MaxHeartRate             uint8
	ThresholdHeartRate       uint8
	FunctionalThresholdPower uint16
	HrCalcType               uint8
	PwrCalcType              uint8
}

// GetMesgNum implements the Message interface
func (m *ZonesTargetMesg) GetMesgNum() MesgNum { return MesgNumZonesTarget }

// GetName implements the Message interface
func (m *ZonesTargetMesg) GetName() string { return "zones_target" }

// HrZoneMesg represents the hr_zone message (message 8)
type HrZoneMesg struct {
	MessageIndex uint16
	HighBpm      uint8
	Name         string
}

// GetMesgNum implements the Message interface
func (m *HrZoneMesg) GetMesgNum() MesgNum { return MesgNumHrZone }

// GetName implements the Message interface
func (m *HrZoneMesg) GetName() string { return "hr_zone" }

// PowerZoneMesg represents the power_zone message (message 9)
type PowerZoneMesg struct {
	MessageIndex uint16
	HighValue    uint16
	Name         string
}

// GetMesgNum implements the Message interface
func (m *PowerZoneMesg) GetMesgNum() MesgNum { return MesgNumPowerZone }

// GetName implements the Message interface
func (m *PowerZoneMesg) GetName() string { return "power_zone" }

// WeightScaleMesg represents the weight_scale message (message 30)
type WeightScaleMesg struct {
	Timestamp         DateTime
	Weight            uint16 // 100 * kg
	PercentFat        uint16 // 100 * %
	PercentHydration  uint16 // 100 * %
	VisceralFatMass   uint16 // 100 * kg
	BoneMass          uint16 // 100 * kg
	MuscleMass        uint16 // 100 * kg
	BasalMet          uint16 // 4 * kcal/day
	PhysiqueRating    uint8
	ActiveMet         uint16 // 4 * kcal/day
	MetabolicAge      uint8
	VisceralFatRating uint8
	UserProfileIndex  uint16
}

// GetMesgNum implements the Message interface
func (m *WeightScaleMesg) GetMesgNum() MesgNum { return MesgNumWeightScale }

// GetName implements the Message interface
func (m *WeightScaleMesg) GetName() string { return "weight_scale" }

// GetWeightScaled returns weight in kg
func (m *WeightScaleMesg) GetWeightScaled() float64 {
	return float64(m.Weight) / 100.0
}

// GetPercentFatScaled returns body fat percentage
func (m *WeightScaleMesg) GetPercentFatScaled() float64 {
	return float64(m.PercentFat) / 100.0
}

// LengthMesg represents the length message for swimming (message 101)
type LengthMesg struct {
	MessageIndex               uint16
	Timestamp                  DateTime
	Event                      Event
	EventType                  EventType
	StartTime                  DateTime
	TotalElapsedTime           uint32 // 1000 * s
	TotalTimerTime             uint32 // 1000 * s
	TotalStrokes               uint16
	AvgSpeed                   uint16 // 1000 * m/s
	SwimStroke                 SwimStroke
	AvgSwimmingCadence         uint8
	EventGroup                 uint8
	TotalCalories              uint16
	LengthType                 uint8
	PlayerScore                uint16
	OpponentScore              uint16
	StrokeCount                []uint16
	ZoneCount                  []uint16
	EnhancedAvgRespirationRate uint16 // 100 * breaths/min
	EnhancedMaxRespirationRate uint16 // 100 * breaths/min
	AvgRespirationRate         uint8
	MaxRespirationRate         uint8
}

// GetMesgNum implements the Message interface
func (m *LengthMesg) GetMesgNum() MesgNum { return MesgNumLength }

// GetName implements the Message interface
func (m *LengthMesg) GetName() string { return "length" }
