package fit

// This file contains the FIT profile definitions for subfields and components
// Based on Profile Version 21.188

// Field number constants for commonly referenced fields
const (
	// Event message fields
	EventFieldEvent      = 0
	EventFieldEventType  = 1
	EventFieldData16     = 2
	EventFieldData       = 3
	EventFieldEventGroup = 4

	// DeviceInfo message fields
	DeviceInfoFieldDeviceIndex         = 0
	DeviceInfoFieldDeviceType          = 1
	DeviceInfoFieldManufacturer        = 2
	DeviceInfoFieldSerialNumber        = 3
	DeviceInfoFieldProduct             = 4
	DeviceInfoFieldSoftwareVersion     = 5
	DeviceInfoFieldHardwareVersion     = 6
	DeviceInfoFieldCumOperatingTime    = 7
	DeviceInfoFieldBatteryVoltage      = 10
	DeviceInfoFieldBatteryStatus       = 11
	DeviceInfoFieldSensorPosition      = 18
	DeviceInfoFieldDescriptor          = 19
	DeviceInfoFieldAntTransmissionType = 20
	DeviceInfoFieldAntDeviceNumber     = 21
	DeviceInfoFieldAntNetwork          = 22
	DeviceInfoFieldSourceType          = 25
	DeviceInfoFieldProductName         = 27

	// Record message fields
	RecordFieldTimestamp                  = 253
	RecordFieldPositionLat                = 0
	RecordFieldPositionLong               = 1
	RecordFieldAltitude                   = 2
	RecordFieldHeartRate                  = 3
	RecordFieldCadence                    = 4
	RecordFieldDistance                   = 5
	RecordFieldSpeed                      = 6
	RecordFieldPower                      = 7
	RecordFieldCompressedSpeedDistance    = 8
	RecordFieldGrade                      = 9
	RecordFieldResistance                 = 10
	RecordFieldTimeFromCourse             = 11
	RecordFieldCycleLength                = 12
	RecordFieldTemperature                = 13
	RecordFieldSpeed1s                    = 17
	RecordFieldCycles                     = 18
	RecordFieldTotalCycles                = 19
	RecordFieldCompressedAccumulatedPower = 28
	RecordFieldAccumulatedPower           = 29
	RecordFieldEnhancedSpeed              = 73
	RecordFieldEnhancedAltitude           = 78
)

// InitDefaultProfile creates a profile with common subfield definitions
func InitDefaultProfile() *Profile {
	profile := &Profile{
		Messages: make(map[MesgNum]MesgProfile),
	}

	// Event message profile
	profile.Messages[MesgNumEvent] = MesgProfile{
		Num:  MesgNumEvent,
		Name: "event",
		Fields: map[uint8]FieldProfile{
			EventFieldEvent: {
				Num:   EventFieldEvent,
				Name:  "event",
				Type:  BaseTypeEnum,
				Scale: 1,
			},
			EventFieldEventType: {
				Num:   EventFieldEventType,
				Name:  "event_type",
				Type:  BaseTypeEnum,
				Scale: 1,
			},
			EventFieldData16: {
				Num:   EventFieldData16,
				Name:  "data16",
				Type:  BaseTypeUint16,
				Scale: 1,
				Components: []FieldComponent{
					{FieldNum: EventFieldData, Bits: 16, Scale: 1, Offset: 0},
				},
			},
			EventFieldData: {
				Num:   EventFieldData,
				Name:  "data",
				Type:  BaseTypeUint32,
				Scale: 1,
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
					{
						Name:    "virtual_partner_speed",
						Type:    BaseTypeUint16,
						Scale:   1000,
						Units:   "m/s",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventVirtualPartnerPace)}},
					},
					{
						Name:    "hr_high_alert",
						Type:    BaseTypeUint8,
						Units:   "bpm",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventHrHighAlert)}},
					},
					{
						Name:    "hr_low_alert",
						Type:    BaseTypeUint8,
						Units:   "bpm",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventHrLowAlert)}},
					},
					{
						Name:    "speed_high_alert",
						Type:    BaseTypeUint32,
						Scale:   1000,
						Units:   "m/s",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventSpeedHighAlert)}},
					},
					{
						Name:    "speed_low_alert",
						Type:    BaseTypeUint32,
						Scale:   1000,
						Units:   "m/s",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventSpeedLowAlert)}},
					},
					{
						Name:    "cad_high_alert",
						Type:    BaseTypeUint16,
						Units:   "rpm",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventCadHighAlert)}},
					},
					{
						Name:    "cad_low_alert",
						Type:    BaseTypeUint16,
						Units:   "rpm",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventCadLowAlert)}},
					},
					{
						Name:    "power_high_alert",
						Type:    BaseTypeUint16,
						Units:   "watts",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventPowerHighAlert)}},
					},
					{
						Name:    "power_low_alert",
						Type:    BaseTypeUint16,
						Units:   "watts",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventPowerLowAlert)}},
					},
					{
						Name:    "time_duration_alert",
						Type:    BaseTypeFloat32,
						Scale:   1000,
						Units:   "s",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventTimeDurationAlert)}},
					},
					{
						Name:    "distance_duration_alert",
						Type:    BaseTypeFloat32,
						Scale:   100,
						Units:   "m",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventDistanceDurationAlert)}},
					},
					{
						Name:    "calorie_duration_alert",
						Type:    BaseTypeUint32,
						Units:   "kcal",
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventCalorieDurationAlert)}},
					},
					{
						Name:    "fitness_equipment_state",
						Type:    BaseTypeEnum,
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventFitnessEquipment)}},
					},
					{
						Name:    "sport_point",
						Type:    BaseTypeUint32,
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventSportPoint)}},
						Components: []FieldComponent{
							{FieldNum: 255, Bits: 16, Scale: 1}, // score
							{FieldNum: 254, Bits: 16, Scale: 1}, // opponent_score
						},
					},
					{
						Name: "gear_change_data",
						Type: BaseTypeUint32,
						RefMaps: []SubfieldMap{
							{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventFrontGearChange)},
							{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventRearGearChange)},
						},
						Components: []FieldComponent{
							{FieldNum: 253, Bits: 8, Scale: 1}, // rear_gear_num
							{FieldNum: 252, Bits: 8, Scale: 1}, // rear_gear
							{FieldNum: 251, Bits: 8, Scale: 1}, // front_gear_num
							{FieldNum: 250, Bits: 8, Scale: 1}, // front_gear
						},
					},
					{
						Name:    "rider_position",
						Type:    BaseTypeEnum,
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventRiderPositionChange)}},
					},
					{
						Name:    "comm_timeout",
						Type:    BaseTypeUint16,
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventCommTimeout)}},
					},
					{
						Name:    "radar_threat_alert",
						Type:    BaseTypeUint32,
						RefMaps: []SubfieldMap{{RefFieldNum: EventFieldEvent, RefFieldValue: int64(EventRadarThreatAlert)}},
					},
				},
			},
		},
	}

	// Record message profile with components
	profile.Messages[MesgNumRecord] = MesgProfile{
		Num:  MesgNumRecord,
		Name: "record",
		Fields: map[uint8]FieldProfile{
			RecordFieldCompressedSpeedDistance: {
				Num:  RecordFieldCompressedSpeedDistance,
				Name: "compressed_speed_distance",
				Type: BaseTypeByte,
				Components: []FieldComponent{
					{FieldNum: RecordFieldSpeed, Bits: 12, Scale: 100, Accumulate: false},
					{FieldNum: RecordFieldDistance, Bits: 12, Scale: 16, Accumulate: true, AccumulateBits: 12},
				},
			},
			RecordFieldSpeed: {
				Num:   RecordFieldSpeed,
				Name:  "speed",
				Type:  BaseTypeUint16,
				Scale: 1000,
				Units: "m/s",
			},
			RecordFieldDistance: {
				Num:   RecordFieldDistance,
				Name:  "distance",
				Type:  BaseTypeUint32,
				Scale: 100,
				Units: "m",
			},
			RecordFieldAltitude: {
				Num:    RecordFieldAltitude,
				Name:   "altitude",
				Type:   BaseTypeUint16,
				Scale:  5,
				Offset: 500,
				Units:  "m",
			},
			RecordFieldEnhancedSpeed: {
				Num:   RecordFieldEnhancedSpeed,
				Name:  "enhanced_speed",
				Type:  BaseTypeUint32,
				Scale: 1000,
				Units: "m/s",
			},
			RecordFieldEnhancedAltitude: {
				Num:    RecordFieldEnhancedAltitude,
				Name:   "enhanced_altitude",
				Type:   BaseTypeUint32,
				Scale:  5,
				Offset: 500,
				Units:  "m",
			},
			RecordFieldHeartRate: {
				Num:   RecordFieldHeartRate,
				Name:  "heart_rate",
				Type:  BaseTypeUint8,
				Units: "bpm",
			},
			RecordFieldCadence: {
				Num:   RecordFieldCadence,
				Name:  "cadence",
				Type:  BaseTypeUint8,
				Units: "rpm",
			},
			RecordFieldPower: {
				Num:   RecordFieldPower,
				Name:  "power",
				Type:  BaseTypeUint16,
				Units: "watts",
			},
			RecordFieldTemperature: {
				Num:   RecordFieldTemperature,
				Name:  "temperature",
				Type:  BaseTypeSint8,
				Units: "C",
			},
			RecordFieldCycles: {
				Num:  RecordFieldCycles,
				Name: "cycles",
				Type: BaseTypeUint8,
				Subfields: []Subfield{
					{
						Name:    "total_cycles",
						Type:    BaseTypeUint32,
						RefMaps: []SubfieldMap{}, // Dynamic based on sport
					},
					{
						Name:  "fractional_cadence",
						Type:  BaseTypeUint8,
						Scale: 128,
						Units: "rpm",
					},
				},
			},
			RecordFieldCompressedAccumulatedPower: {
				Num:  RecordFieldCompressedAccumulatedPower,
				Name: "compressed_accumulated_power",
				Type: BaseTypeUint16,
				Components: []FieldComponent{
					{FieldNum: RecordFieldAccumulatedPower, Bits: 16, Scale: 1, Accumulate: true, AccumulateBits: 16},
				},
			},
			RecordFieldAccumulatedPower: {
				Num:   RecordFieldAccumulatedPower,
				Name:  "accumulated_power",
				Type:  BaseTypeUint32,
				Units: "watts",
			},
		},
	}

	// DeviceInfo message profile with subfields
	profile.Messages[MesgNumDeviceInfo] = MesgProfile{
		Num:  MesgNumDeviceInfo,
		Name: "device_info",
		Fields: map[uint8]FieldProfile{
			DeviceInfoFieldDeviceType: {
				Num:  DeviceInfoFieldDeviceType,
				Name: "device_type",
				Type: BaseTypeUint8,
				Subfields: []Subfield{
					{
						Name: "antplus_device_type",
						Type: BaseTypeEnum,
						RefMaps: []SubfieldMap{
							{RefFieldNum: DeviceInfoFieldSourceType, RefFieldValue: 1}, // antplus
						},
					},
					{
						Name: "ant_device_type",
						Type: BaseTypeUint8,
						RefMaps: []SubfieldMap{
							{RefFieldNum: DeviceInfoFieldSourceType, RefFieldValue: 0}, // ant
						},
					},
				},
			},
			DeviceInfoFieldProduct: {
				Num:  DeviceInfoFieldProduct,
				Name: "product",
				Type: BaseTypeUint16,
				Subfields: []Subfield{
					{
						Name: "garmin_product",
						Type: BaseTypeUint16,
						RefMaps: []SubfieldMap{
							{RefFieldNum: DeviceInfoFieldManufacturer, RefFieldValue: int64(ManufacturerGarmin)},
							{RefFieldNum: DeviceInfoFieldManufacturer, RefFieldValue: int64(ManufacturerDynastreamOem)},
							{RefFieldNum: DeviceInfoFieldManufacturer, RefFieldValue: int64(ManufacturerTacx)},
						},
					},
				},
			},
			DeviceInfoFieldSourceType: {
				Num:  DeviceInfoFieldSourceType,
				Name: "source_type",
				Type: BaseTypeEnum,
			},
			DeviceInfoFieldManufacturer: {
				Num:  DeviceInfoFieldManufacturer,
				Name: "manufacturer",
				Type: BaseTypeUint16,
			},
		},
	}

	return profile
}

// DefaultProfile is the global default profile instance
var DefaultProfile = InitDefaultProfile()
