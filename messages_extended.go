package fit

// WorkoutStepMesg represents the workout_step message (message 27)
type WorkoutStepMesg struct {
	MessageIndex              uint16
	WktStepName               string
	DurationType              WktStepDuration
	DurationValue             uint32
	TargetType                WktStepTarget
	TargetValue               uint32
	CustomTargetValueLow      uint32
	CustomTargetValueHigh     uint32
	Intensity                 Intensity
	Notes                     string
	Equipment                 WorkoutEquipment
	ExerciseCategory          ExerciseCategory
	ExerciseName              uint16
	ExerciseWeight            uint16 // 100 * kg
	WeightDisplayUnit         FitBaseUnit
	SecondaryTargetType       WktStepTarget
	SecondaryTargetValue      uint32
	SecondaryCustomTargetLow  uint32
	SecondaryCustomTargetHigh uint32
}

// GetMesgNum implements the Message interface
func (m *WorkoutStepMesg) GetMesgNum() MesgNum { return MesgNumWorkoutStep }

// GetName implements the Message interface
func (m *WorkoutStepMesg) GetName() string { return "workout_step" }

// GetExerciseWeightScaled returns exercise weight in kg
func (m *WorkoutStepMesg) GetExerciseWeightScaled() float64 {
	return float64(m.ExerciseWeight) / 100.0
}

// ScheduleMesg represents the schedule message (message 28)
type ScheduleMesg struct {
	Manufacturer  Manufacturer
	Product       uint16
	SerialNumber  uint32
	TimeCreated   DateTime
	Completed     Bool
	Type          Schedule
	ScheduledTime DateTime
}

// GetMesgNum implements the Message interface
func (m *ScheduleMesg) GetMesgNum() MesgNum { return MesgNumSchedule }

// GetName implements the Message interface
func (m *ScheduleMesg) GetName() string { return "schedule" }

// TotalsMesg represents the totals message (message 33)
type TotalsMesg struct {
	MessageIndex uint16
	Timestamp    DateTime
	TimerTime    uint32 // s
	Distance     uint32 // m
	Calories     uint32 // kcal
	Sport        Sport
	ElapsedTime  uint32 // s
	Sessions     uint16
	ActiveTime   uint32 // s
}

// GetMesgNum implements the Message interface
func (m *TotalsMesg) GetMesgNum() MesgNum { return MesgNumTotals }

// GetName implements the Message interface
func (m *TotalsMesg) GetName() string { return "totals" }

// GoalMesg represents the goal message (message 15)
type GoalMesg struct {
	MessageIndex    uint16
	Sport           Sport
	SubSport        SubSport
	StartDate       DateTime
	EndDate         DateTime
	Type            Goal
	Value           uint32
	Repeat          Bool
	TargetValue     uint32
	Recurrence      GoalRecurrence
	RecurrenceValue uint16
	Enabled         Bool
	Source          GoalSource
}

// GetMesgNum implements the Message interface
func (m *GoalMesg) GetMesgNum() MesgNum { return MesgNumGoal }

// GetName implements the Message interface
func (m *GoalMesg) GetName() string { return "goal" }

// BloodPressureMesg represents the blood_pressure message (message 51)
type BloodPressureMesg struct {
	Timestamp            DateTime
	SystolicPressure     uint16 // mmHg
	DiastolicPressure    uint16 // mmHg
	MeanArterialPressure uint16 // mmHg
	Map3SampleMean       uint16 // mmHg
	MapMorningValues     uint16 // mmHg
	MapEveningValues     uint16 // mmHg
	HeartRate            uint8  // bpm
	HeartRateType        HrType
	Status               BpStatus
	UserProfileIndex     uint16
}

// GetMesgNum implements the Message interface
func (m *BloodPressureMesg) GetMesgNum() MesgNum { return MesgNumBloodPressure }

// GetName implements the Message interface
func (m *BloodPressureMesg) GetName() string { return "blood_pressure" }

// MonitoringMesg represents the monitoring message (message 55)
type MonitoringMesg struct {
	Timestamp                    DateTime
	DeviceIndex                  uint8
	Calories                     uint16 // kcal
	Distance                     uint32 // 100 * m
	Cycles                       uint32 // 2 * cycles
	ActiveTime                   uint32 // 1000 * s
	ActivityType                 ActivityType
	ActivitySubtype              ActivitySubtype
	ActivityLevel                ActivityLevel
	Distance16                   uint16 // 100 * m
	Cycles16                     uint16 // 2 * cycles
	ActiveTime16                 uint16 // s
	LocalTimestamp               DateTime
	Temperature                  int16    // 100 * C
	TemperatureMin               int16    // 100 * C
	TemperatureMax               int16    // 100 * C
	ActivityTime                 []uint16 // minutes
	ActiveCalories               uint16   // kcal
	CurrentActivityTypeIntensity []byte
	TimestampMin8                uint8
	Timestamp16                  uint16
	HeartRate                    uint8 // bpm
	Intensity                    uint8 // 10 * intensity
	DurationMin                  uint16
	Duration                     uint32
	Ascent                       uint32 // 1000 * m
	Descent                      uint32 // 1000 * m
	ModerateActivityMinutes      uint16
	VigorousActivityMinutes      uint16
}

// GetMesgNum implements the Message interface
func (m *MonitoringMesg) GetMesgNum() MesgNum { return MesgNumMonitoring }

// GetName implements the Message interface
func (m *MonitoringMesg) GetName() string { return "monitoring" }

// GetDistanceScaled returns distance in meters
func (m *MonitoringMesg) GetDistanceScaled() float64 {
	return float64(m.Distance) / 100.0
}

// GetActiveTimeScaled returns active time in seconds
func (m *MonitoringMesg) GetActiveTimeScaled() float64 {
	return float64(m.ActiveTime) / 1000.0
}

// MonitoringInfoMesg represents the monitoring_info message (message 103)
type MonitoringInfoMesg struct {
	Timestamp            DateTime
	LocalTimestamp       DateTime
	ActivityType         []ActivityType
	CyclesToDistance     []uint16 // 5000 * m/cycle
	CyclesToCalories     []uint16 // 5000 * kcal/cycle
	RestingMetabolicRate uint16   // kcal/day
}

// GetMesgNum implements the Message interface
func (m *MonitoringInfoMesg) GetMesgNum() MesgNum { return MesgNumMonitoringInfo }

// GetName implements the Message interface
func (m *MonitoringInfoMesg) GetName() string { return "monitoring_info" }

// SegmentIdMesg represents the segment_id message (message 148)
type SegmentIdMesg struct {
	Name                  string
	UUID                  string
	Sport                 Sport
	Enabled               Bool
	UserProfilePrimaryKey uint32
	DeviceId              uint32
	DefaultRaceLeader     uint8
	DeleteStatus          SegmentDeleteStatus
	SelectionType         SegmentSelectionType
}

// GetMesgNum implements the Message interface
func (m *SegmentIdMesg) GetMesgNum() MesgNum { return MesgNumSegmentId }

// GetName implements the Message interface
func (m *SegmentIdMesg) GetName() string { return "segment_id" }

// SegmentLeaderboardEntryMesg represents the segment_leaderboard_entry message (message 149)
type SegmentLeaderboardEntryMesg struct {
	MessageIndex    uint16
	Name            string
	Type            SegmentLeaderboardType
	GroupPrimaryKey uint32
	ActivityId      uint32
	SegmentTime     uint32 // 1000 * s
}

// GetMesgNum implements the Message interface
func (m *SegmentLeaderboardEntryMesg) GetMesgNum() MesgNum { return MesgNumSegmentLeaderboardEntry }

// GetName implements the Message interface
func (m *SegmentLeaderboardEntryMesg) GetName() string { return "segment_leaderboard_entry" }

// SegmentPointMesg represents the segment_point message (message 150)
type SegmentPointMesg struct {
	MessageIndex uint16
	PositionLat  int32    // semicircles
	PositionLong int32    // semicircles
	Distance     uint32   // 100 * m
	Altitude     uint16   // 5 * m + 500
	LeaderTime   []uint32 // 1000 * s
}

// GetMesgNum implements the Message interface
func (m *SegmentPointMesg) GetMesgNum() MesgNum { return MesgNumSegmentPoint }

// GetName implements the Message interface
func (m *SegmentPointMesg) GetName() string { return "segment_point" }

// SegmentLapMesg represents the segment_lap message (message 142)
type SegmentLapMesg struct {
	MessageIndex                uint16
	Timestamp                   DateTime
	Event                       Event
	EventType                   EventType
	StartTime                   DateTime
	StartPositionLat            int32  // semicircles
	StartPositionLong           int32  // semicircles
	EndPositionLat              int32  // semicircles
	EndPositionLong             int32  // semicircles
	TotalElapsedTime            uint32 // 1000 * s
	TotalTimerTime              uint32 // 1000 * s
	TotalDistance               uint32 // 100 * m
	TotalCycles                 uint32
	TotalCalories               uint16
	TotalFatCalories            uint16
	AvgSpeed                    uint16 // 1000 * m/s
	MaxSpeed                    uint16 // 1000 * m/s
	AvgHeartRate                uint8
	MaxHeartRate                uint8
	AvgCadence                  uint8
	MaxCadence                  uint8
	AvgPower                    uint16 // watts
	MaxPower                    uint16 // watts
	TotalAscent                 uint16 // m
	TotalDescent                uint16 // m
	Sport                       Sport
	EventGroup                  uint8
	NecLat                      int32 // semicircles
	NecLong                     int32 // semicircles
	SwcLat                      int32 // semicircles
	SwcLong                     int32 // semicircles
	Name                        string
	NormalizedPower             uint16 // watts
	LeftRightBalance            LeftRightBalance100
	SubSport                    SubSport
	TotalWork                   uint32   // J
	AvgAltitude                 uint16   // 5 * m + 500
	MaxAltitude                 uint16   // 5 * m + 500
	GpsAccuracy                 uint8    // m
	AvgGrade                    int16    // 100 * %
	AvgPosGrade                 int16    // 100 * %
	AvgNegGrade                 int16    // 100 * %
	MaxPosGrade                 int16    // 100 * %
	MaxNegGrade                 int16    // 100 * %
	AvgTemperature              int8     // C
	MaxTemperature              int8     // C
	TotalMovingTime             uint32   // 1000 * s
	AvgPosVerticalSpeed         int16    // 1000 * m/s
	AvgNegVerticalSpeed         int16    // 1000 * m/s
	MaxPosVerticalSpeed         int16    // 1000 * m/s
	MaxNegVerticalSpeed         int16    // 1000 * m/s
	TimeInHrZone                []uint32 // 1000 * s
	TimeInSpeedZone             []uint32 // 1000 * s
	TimeInCadenceZone           []uint32 // 1000 * s
	TimeInPowerZone             []uint32 // 1000 * s
	RepetitionNum               uint16
	MinAltitude                 uint16 // 5 * m + 500
	MinHeartRate                uint8
	ActiveTime                  uint32 // 1000 * s
	WktStepIndex                uint16
	SportEvent                  SportEvent
	AvgLeftTorqueEffectiveness  uint8 // 2 * %
	AvgRightTorqueEffectiveness uint8 // 2 * %
	AvgLeftPedalSmoothness      uint8 // 2 * %
	AvgRightPedalSmoothness     uint8 // 2 * %
	AvgCombinedPedalSmoothness  uint8 // 2 * %
	Status                      SegmentLapStatus
	UUID                        string
	AvgFractionalCadence        uint8 // 128 * rpm
	MaxFractionalCadence        uint8 // 128 * rpm
	TotalFractionalCycles       uint8 // 128 * cycles
	FrontGearShiftCount         uint16
	RearGearShiftCount          uint16
	TimeStanding                uint32 // 1000 * s
	StandCount                  uint16
	AvgLeftPco                  int8     // mm
	AvgRightPco                 int8     // mm
	AvgLeftPowerPhase           []uint8  // 0.7111111 * degrees
	AvgLeftPowerPhasePeak       []uint8  // 0.7111111 * degrees
	AvgRightPowerPhase          []uint8  // 0.7111111 * degrees
	AvgRightPowerPhasePeak      []uint8  // 0.7111111 * degrees
	AvgPowerPosition            []uint16 // watts
	MaxPowerPosition            []uint16 // watts
	AvgCadencePosition          []uint8  // rpm
	MaxCadencePosition          []uint8  // rpm
	Manufacturer                Manufacturer
}

// GetMesgNum implements the Message interface
func (m *SegmentLapMesg) GetMesgNum() MesgNum { return MesgNumSegmentLap }

// GetName implements the Message interface
func (m *SegmentLapMesg) GetName() string { return "segment_lap" }

// GetTotalElapsedTimeScaled returns total elapsed time in seconds
func (m *SegmentLapMesg) GetTotalElapsedTimeScaled() float64 {
	return float64(m.TotalElapsedTime) / 1000.0
}

// GetTotalDistanceScaled returns total distance in meters
func (m *SegmentLapMesg) GetTotalDistanceScaled() float64 {
	return float64(m.TotalDistance) / 100.0
}

// SegmentFileMesg represents the segment_file message (message 151)
type SegmentFileMesg struct {
	MessageIndex           uint16
	FileUUID               string
	Enabled                Bool
	UserProfilePrimaryKey  uint32
	LeaderType             []SegmentLeaderboardType
	LeaderGroupPrimaryKey  []uint32
	LeaderActivityId       []uint32
	LeaderActivityIdString string
	DefaultRaceLeader      uint8
}

// GetMesgNum implements the Message interface
func (m *SegmentFileMesg) GetMesgNum() MesgNum { return MesgNumSegmentFile }

// GetName implements the Message interface
func (m *SegmentFileMesg) GetName() string { return "segment_file" }

// TimestampCorrelationMesg represents the timestamp_correlation message (message 162)
type TimestampCorrelationMesg struct {
	Timestamp                 DateTime
	FractionalTimestamp       uint16 // 32768 * s
	SystemTimestamp           DateTime
	FractionalSystemTimestamp uint16 // 32768 * s
	LocalTimestamp            DateTime
	TimestampMs               uint16 // ms
	SystemTimestampMs         uint16 // ms
}

// GetMesgNum implements the Message interface
func (m *TimestampCorrelationMesg) GetMesgNum() MesgNum { return MesgNumTimestampCorrelation }

// GetName implements the Message interface
func (m *TimestampCorrelationMesg) GetName() string { return "timestamp_correlation" }

// SoftwareMesg represents the software message (message 35)
type SoftwareMesg struct {
	MessageIndex uint16
	Version      uint16 // 100 * version
	PartNumber   string
}

// GetMesgNum implements the Message interface
func (m *SoftwareMesg) GetMesgNum() MesgNum { return MesgNumSoftware }

// GetName implements the Message interface
func (m *SoftwareMesg) GetName() string { return "software" }

// GetVersionScaled returns software version
func (m *SoftwareMesg) GetVersionScaled() float64 {
	return float64(m.Version) / 100.0
}

// SlaveDeviceMesg represents the slave_device message (message 106)
type SlaveDeviceMesg struct {
	Manufacturer Manufacturer
	Product      uint16
}

// GetMesgNum implements the Message interface
func (m *SlaveDeviceMesg) GetMesgNum() MesgNum { return MesgNumSlaveDevice }

// GetName implements the Message interface
func (m *SlaveDeviceMesg) GetName() string { return "slave_device" }

// CapabilitiesMesg represents the capabilities message (message 1)
type CapabilitiesMesg struct {
	Languages             []uint8
	Sports                []SportBits0
	WorkoutsSupported     WorkoutCapabilities
	ConnectivitySupported ConnectivityCapabilities
}

// GetMesgNum implements the Message interface
func (m *CapabilitiesMesg) GetMesgNum() MesgNum { return MesgNumCapabilities }

// GetName implements the Message interface
func (m *CapabilitiesMesg) GetName() string { return "capabilities" }

// FileCapabilitiesMesg represents the file_capabilities message (message 37)
type FileCapabilitiesMesg struct {
	MessageIndex uint16
	Type         File
	Flags        FileFlags
	Directory    string
	MaxCount     uint16
	MaxSize      uint32
}

// GetMesgNum implements the Message interface
func (m *FileCapabilitiesMesg) GetMesgNum() MesgNum { return MesgNumFileCapabilities }

// GetName implements the Message interface
func (m *FileCapabilitiesMesg) GetName() string { return "file_capabilities" }

// MesgCapabilitiesMesg represents the mesg_capabilities message (message 38)
type MesgCapabilitiesMesg struct {
	MessageIndex uint16
	File         File
	MesgNum      MesgNum
	CountType    MesgCount
	Count        uint16
}

// GetMesgNum implements the Message interface
func (m *MesgCapabilitiesMesg) GetMesgNum() MesgNum { return MesgNumMesgCapabilities }

// GetName implements the Message interface
func (m *MesgCapabilitiesMesg) GetName() string { return "mesg_capabilities" }

// FieldCapabilitiesMesg represents the field_capabilities message (message 39)
type FieldCapabilitiesMesg struct {
	MessageIndex uint16
	File         File
	MesgNum      MesgNum
	FieldNum     uint8
	Count        uint16
}

// GetMesgNum implements the Message interface
func (m *FieldCapabilitiesMesg) GetMesgNum() MesgNum { return MesgNumFieldCapabilities }

// GetName implements the Message interface
func (m *FieldCapabilitiesMesg) GetName() string { return "field_capabilities" }

// DeviceSettingsMesg represents the device_settings message (message 2)
type DeviceSettingsMesg struct {
	ActiveTimeZone                      uint8
	UTCOffset                           uint32
	TimeOffset                          []uint32 // s
	TimeMode                            []TimeMode
	TimeZoneOffset                      []int8 // 4 * hr
	BacklightMode                       BacklightMode
	ActivityTrackerEnabled              Bool
	ClockTime                           DateTime
	PagesEnabled                        []uint16
	MoveAlertEnabled                    Bool
	DateMode                            DateMode
	DisplayOrientation                  DisplayOrientation
	MountingSide                        Side
	DefaultPage                         []uint16
	AutosyncMinSteps                    uint16
	AutosyncMinTime                     uint16 // minutes
	LactateThresholdAutodetectEnabled   Bool
	BleAutoUploadEnabled                Bool
	AutoSyncFrequency                   AutoSyncFrequency
	AutoActivityDetect                  AutoActivityDetect
	NumberOfScreens                     uint8
	SmartNotificationDisplayOrientation DisplayOrientation
	TapInterface                        Switch
}

// GetMesgNum implements the Message interface
func (m *DeviceSettingsMesg) GetMesgNum() MesgNum { return MesgNumDeviceSettings }

// GetName implements the Message interface
func (m *DeviceSettingsMesg) GetName() string { return "device_settings" }

// UserProfileFullMesg represents the user_profile message with all fields (message 3)
// Extends UserProfileMesg with additional fields
type HrmProfileMesg struct {
	MessageIndex      uint16
	Enabled           Bool
	HrmAntId          uint16
	LogHrv            Bool
	HrmAntIdTransType uint8
}

// GetMesgNum implements the Message interface
func (m *HrmProfileMesg) GetMesgNum() MesgNum { return MesgNumHrmProfile }

// GetName implements the Message interface
func (m *HrmProfileMesg) GetName() string { return "hrm_profile" }

// SdmProfileMesg represents the sdm_profile message (message 5)
type SdmProfileMesg struct {
	MessageIndex      uint16
	Enabled           Bool
	SdmAntId          uint16
	SdmCalFactor      uint16 // 10 * %
	Odometer          uint32 // 100 * m
	SpeedSource       Bool
	SdmAntIdTransType uint8
	OdometerRollover  uint8
}

// GetMesgNum implements the Message interface
func (m *SdmProfileMesg) GetMesgNum() MesgNum { return MesgNumSdmProfile }

// GetName implements the Message interface
func (m *SdmProfileMesg) GetName() string { return "sdm_profile" }

// BikeProfileMesg represents the bike_profile message (message 6)
type BikeProfileMesg struct {
	MessageIndex             uint16
	Name                     string
	Sport                    Sport
	SubSport                 SubSport
	Odometer                 uint32 // 100 * m
	BikeSpdAntId             uint16
	BikeCadAntId             uint16
	BikeSpdcadAntId          uint16
	BikePowerAntId           uint16
	CustomWheelsize          uint16 // 1000 * m
	AutoWheelsize            uint16 // 1000 * m
	BikeWeight               uint16 // 10 * kg
	PowerCalFactor           uint16 // 10 * %
	AutoWheelCal             Bool
	AutoPowerZero            Bool
	ID                       uint8
	SpdEnabled               Bool
	CadEnabled               Bool
	SpdcadEnabled            Bool
	PowerEnabled             Bool
	CrankLength              uint8 // 2 * mm - 110
	Enabled                  Bool
	BikeSpdAntIdTransType    uint8
	BikeCadAntIdTransType    uint8
	BikeSpdcadAntIdTransType uint8
	BikePowerAntIdTransType  uint8
	OdometerRollover         uint8
	FrontGearNum             uint8
	FrontGear                []uint8
	RearGearNum              uint8
	RearGear                 []uint8
	ShimanoDi2Enabled        Bool
}

// GetMesgNum implements the Message interface
func (m *BikeProfileMesg) GetMesgNum() MesgNum { return MesgNumBikeProfile }

// GetName implements the Message interface
func (m *BikeProfileMesg) GetName() string { return "bike_profile" }

// GetBikeWeightScaled returns bike weight in kg
func (m *BikeProfileMesg) GetBikeWeightScaled() float64 {
	return float64(m.BikeWeight) / 10.0
}

// ConnectivityMesg represents the connectivity message (message 127)
type ConnectivityMesg struct {
	BluetoothEnabled            Bool
	BluetoothLeEnabled          Bool
	AntEnabled                  Bool
	Name                        string
	LiveTrackingEnabled         Bool
	WeatherConditionsEnabled    Bool
	WeatherAlertsEnabled        Bool
	AutoActivityUploadEnabled   Bool
	CourseDownloadEnabled       Bool
	WorkoutDownloadEnabled      Bool
	GpsEphemerisDownloadEnabled Bool
	IncidentDetectionEnabled    Bool
	GrouptrackEnabled           Bool
}

// GetMesgNum implements the Message interface
func (m *ConnectivityMesg) GetMesgNum() MesgNum { return MesgNumConnectivity }

// GetName implements the Message interface
func (m *ConnectivityMesg) GetName() string { return "connectivity" }

// WatchfaceSettingsMesg represents the watchface_settings message (message 159)
type WatchfaceSettingsMesg struct {
	MessageIndex uint16
	Mode         WatchfaceMode
	Layout       []byte
}

// GetMesgNum implements the Message interface
func (m *WatchfaceSettingsMesg) GetMesgNum() MesgNum { return MesgNumWatchfaceSettings }

// GetName implements the Message interface
func (m *WatchfaceSettingsMesg) GetName() string { return "watchface_settings" }

// OhrSettingsMesg represents the ohr_settings message (message 188)
type OhrSettingsMesg struct {
	Enabled Switch
}

// GetMesgNum implements the Message interface
func (m *OhrSettingsMesg) GetMesgNum() MesgNum { return MesgNumOhrSettings }

// GetName implements the Message interface
func (m *OhrSettingsMesg) GetName() string { return "ohr_settings" }

// TimeInZoneMesg represents the time_in_zone message (message 216)
type TimeInZoneMesg struct {
	MessageIndex             uint16
	Timestamp                DateTime
	ReferenceMesg            MesgNum
	ReferenceIndex           uint16
	TimeInHrZone             []uint32 // 1000 * s
	TimeInSpeedZone          []uint32 // 1000 * s
	TimeInCadenceZone        []uint32 // 1000 * s
	TimeInPowerZone          []uint32 // 1000 * s
	HrZoneHighBoundary       []uint8  // bpm
	SpeedZoneHighBoundary    []uint16 // 1000 * m/s
	CadenceZoneHighBndry     []uint8  // rpm
	PowerZoneHighBoundary    []uint16 // watts
	HrCalcType               HrZoneCalc
	MaxHeartRate             uint8
	RestingHeartRate         uint8
	ThresholdHeartRate       uint8
	PwrCalcType              PwrZoneCalc
	FunctionalThresholdPower uint16 // watts
}

// GetMesgNum implements the Message interface
func (m *TimeInZoneMesg) GetMesgNum() MesgNum { return MesgNumTimeInZone }

// GetName implements the Message interface
func (m *TimeInZoneMesg) GetName() string { return "time_in_zone" }

// SplitMesg represents the split message (message 312)
type SplitMesg struct {
	MessageIndex      uint16
	SplitType         SplitType
	TotalElapsedTime  uint32 // 1000 * s
	TotalTimerTime    uint32 // 1000 * s
	TotalDistance     uint32 // 100 * m
	AvgSpeed          uint32 // 1000 * m/s
	StartTime         DateTime
	TotalAscent       uint16 // m
	TotalDescent      uint16 // m
	StartPositionLat  int32  // semicircles
	StartPositionLong int32  // semicircles
	EndPositionLat    int32  // semicircles
	EndPositionLong   int32  // semicircles
	MaxSpeed          uint32 // 1000 * m/s
	AvgVertSpeed      int32  // 1000 * m/s
	EndTime           DateTime
	TotalCalories     uint32 // kcal
	StartElevation    uint32 // 5 * m + 500
	TotalMovingTime   uint32 // 1000 * s
}

// GetMesgNum implements the Message interface
func (m *SplitMesg) GetMesgNum() MesgNum { return MesgNumSplit }

// GetName implements the Message interface
func (m *SplitMesg) GetName() string { return "split" }

// GetTotalElapsedTimeScaled returns total elapsed time in seconds
func (m *SplitMesg) GetTotalElapsedTimeScaled() float64 {
	return float64(m.TotalElapsedTime) / 1000.0
}

// GetTotalDistanceScaled returns total distance in meters
func (m *SplitMesg) GetTotalDistanceScaled() float64 {
	return float64(m.TotalDistance) / 100.0
}

// SplitSummaryMesg represents the split_summary message (message 313)
type SplitSummaryMesg struct {
	MessageIndex    uint16
	SplitType       SplitType
	NumSplits       uint16
	TotalTimerTime  uint32 // 1000 * s
	TotalDistance   uint32 // 100 * m
	AvgSpeed        uint32 // 1000 * m/s
	MaxSpeed        uint32 // 1000 * m/s
	TotalAscent     uint16 // m
	TotalDescent    uint16 // m
	AvgHeartRate    uint8
	MaxHeartRate    uint8
	AvgVertSpeed    int32  // 1000 * m/s
	TotalCalories   uint32 // kcal
	TotalMovingTime uint32 // 1000 * s
}

// GetMesgNum implements the Message interface
func (m *SplitSummaryMesg) GetMesgNum() MesgNum { return MesgNumSplitSummary }

// GetName implements the Message interface
func (m *SplitSummaryMesg) GetName() string { return "split_summary" }

// ClimbProMesg represents the climb_pro message (message 317)
type ClimbProMesg struct {
	Timestamp     DateTime
	PositionLat   int32 // semicircles
	PositionLong  int32 // semicircles
	ClimbProEvent ClimbProEvent
	ClimbNumber   uint16
	ClimbCategory uint8
	CurrentDist   float32 // m
}

// GetMesgNum implements the Message interface
func (m *ClimbProMesg) GetMesgNum() MesgNum { return MesgNumClimbPro }

// GetName implements the Message interface
func (m *ClimbProMesg) GetName() string { return "climb_pro" }
