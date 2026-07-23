package fit

// Additional types for extended messages

// WktStepDuration defines the workout step duration type
type WktStepDuration uint8

const (
	WktStepDurationTime                               WktStepDuration = 0
	WktStepDurationDistance                           WktStepDuration = 1
	WktStepDurationHrLessThan                         WktStepDuration = 2
	WktStepDurationHrGreaterThan                      WktStepDuration = 3
	WktStepDurationCalories                           WktStepDuration = 4
	WktStepDurationOpen                               WktStepDuration = 5
	WktStepDurationRepeatUntilStepsCmplt              WktStepDuration = 6
	WktStepDurationRepeatUntilTime                    WktStepDuration = 7
	WktStepDurationRepeatUntilDistance                WktStepDuration = 8
	WktStepDurationRepeatUntilCalories                WktStepDuration = 9
	WktStepDurationRepeatUntilHrLessThan              WktStepDuration = 10
	WktStepDurationRepeatUntilHrGreaterThan           WktStepDuration = 11
	WktStepDurationRepeatUntilPowerLessThan           WktStepDuration = 12
	WktStepDurationRepeatUntilPowerGreaterThan        WktStepDuration = 13
	WktStepDurationPowerLessThan                      WktStepDuration = 14
	WktStepDurationPowerGreaterThan                   WktStepDuration = 15
	WktStepDurationTrainingPeaksTss                   WktStepDuration = 16
	WktStepDurationRepeatUntilPowerLastLapLessThan    WktStepDuration = 17
	WktStepDurationRepeatUntilMaxPowerLastLapLessThan WktStepDuration = 18
	WktStepDurationPower3sLessThan                    WktStepDuration = 19
	WktStepDurationPower10sLessThan                   WktStepDuration = 20
	WktStepDurationPower30sLessThan                   WktStepDuration = 21
	WktStepDurationPower3sGreaterThan                 WktStepDuration = 22
	WktStepDurationPower10sGreaterThan                WktStepDuration = 23
	WktStepDurationPower30sGreaterThan                WktStepDuration = 24
	WktStepDurationPowerLapLessThan                   WktStepDuration = 25
	WktStepDurationPowerLapGreaterThan                WktStepDuration = 26
	WktStepDurationRepeatUntilTrainingPeaksTss        WktStepDuration = 27
	WktStepDurationRepetitionTime                     WktStepDuration = 28
	WktStepDurationReps                               WktStepDuration = 29
	WktStepDurationTimeOnly                           WktStepDuration = 31
	WktStepDurationInvalid                            WktStepDuration = 0xFF
)

// WktStepTarget defines the workout step target type
type WktStepTarget uint8

const (
	WktStepTargetSpeed        WktStepTarget = 0
	WktStepTargetHeartRate    WktStepTarget = 1
	WktStepTargetOpen         WktStepTarget = 2
	WktStepTargetCadence      WktStepTarget = 3
	WktStepTargetPower        WktStepTarget = 4
	WktStepTargetGrade        WktStepTarget = 5
	WktStepTargetResistance   WktStepTarget = 6
	WktStepTargetPower3s      WktStepTarget = 7
	WktStepTargetPower10s     WktStepTarget = 8
	WktStepTargetPower30s     WktStepTarget = 9
	WktStepTargetPowerLap     WktStepTarget = 10
	WktStepTargetSwimStroke   WktStepTarget = 11
	WktStepTargetSpeedLap     WktStepTarget = 12
	WktStepTargetHeartRateLap WktStepTarget = 13
	WktStepTargetInvalid      WktStepTarget = 0xFF
)

// WorkoutEquipment defines workout equipment type
type WorkoutEquipment uint8

const (
	WorkoutEquipmentNone          WorkoutEquipment = 0
	WorkoutEquipmentSwimFins      WorkoutEquipment = 1
	WorkoutEquipmentSwimKickboard WorkoutEquipment = 2
	WorkoutEquipmentSwimPaddles   WorkoutEquipment = 3
	WorkoutEquipmentSwimPullBuoy  WorkoutEquipment = 4
	WorkoutEquipmentSwimSnorkel   WorkoutEquipment = 5
	WorkoutEquipmentInvalid       WorkoutEquipment = 0xFF
)

// ExerciseCategory defines exercise category type
type ExerciseCategory uint16

const (
	ExerciseCategoryBenchPress        ExerciseCategory = 0
	ExerciseCategoryCalfRaise         ExerciseCategory = 1
	ExerciseCategoryCardio            ExerciseCategory = 2
	ExerciseCategoryCarry             ExerciseCategory = 3
	ExerciseCategoryChop              ExerciseCategory = 4
	ExerciseCategoryCore              ExerciseCategory = 5
	ExerciseCategoryCrunch            ExerciseCategory = 6
	ExerciseCategoryCurl              ExerciseCategory = 7
	ExerciseCategoryDeadlift          ExerciseCategory = 8
	ExerciseCategoryFlye              ExerciseCategory = 9
	ExerciseCategoryHipRaise          ExerciseCategory = 10
	ExerciseCategoryHipStability      ExerciseCategory = 11
	ExerciseCategoryHipSwing          ExerciseCategory = 12
	ExerciseCategoryHyperextension    ExerciseCategory = 13
	ExerciseCategoryLateralRaise      ExerciseCategory = 14
	ExerciseCategoryLegCurl           ExerciseCategory = 15
	ExerciseCategoryLegRaise          ExerciseCategory = 16
	ExerciseCategoryLunge             ExerciseCategory = 17
	ExerciseCategoryOlympicLift       ExerciseCategory = 18
	ExerciseCategoryPlank             ExerciseCategory = 19
	ExerciseCategoryPlyo              ExerciseCategory = 20
	ExerciseCategoryPullUp            ExerciseCategory = 21
	ExerciseCategoryPushUp            ExerciseCategory = 22
	ExerciseCategoryRow               ExerciseCategory = 23
	ExerciseCategoryShoulderPress     ExerciseCategory = 24
	ExerciseCategoryShoulderStability ExerciseCategory = 25
	ExerciseCategoryShrug             ExerciseCategory = 26
	ExerciseCategorySitUp             ExerciseCategory = 27
	ExerciseCategorySquat             ExerciseCategory = 28
	ExerciseCategoryTotalBody         ExerciseCategory = 29
	ExerciseCategoryTricepsExtension  ExerciseCategory = 30
	ExerciseCategoryWarmUp            ExerciseCategory = 31
	ExerciseCategoryRun               ExerciseCategory = 32
	ExerciseCategoryUnknown           ExerciseCategory = 65534
	ExerciseCategoryInvalid           ExerciseCategory = 0xFFFF
)

// Schedule defines schedule type
type Schedule uint8

const (
	ScheduleWorkout Schedule = 0
	ScheduleCourse  Schedule = 1
	ScheduleInvalid Schedule = 0xFF
)

// Goal defines goal type
type Goal uint8

const (
	GoalTime          Goal = 0
	GoalDistance      Goal = 1
	GoalCalories      Goal = 2
	GoalFrequency     Goal = 3
	GoalSteps         Goal = 4
	GoalAscent        Goal = 5
	GoalActiveMinutes Goal = 6
	GoalInvalid       Goal = 0xFF
)

// GoalRecurrence defines goal recurrence type
type GoalRecurrence uint8

const (
	GoalRecurrenceOff     GoalRecurrence = 0
	GoalRecurrenceDaily   GoalRecurrence = 1
	GoalRecurrenceWeekly  GoalRecurrence = 2
	GoalRecurrenceMonthly GoalRecurrence = 3
	GoalRecurrenceYearly  GoalRecurrence = 4
	GoalRecurrenceCustom  GoalRecurrence = 5
	GoalRecurrenceInvalid GoalRecurrence = 0xFF
)

// GoalSource defines goal source type
type GoalSource uint8

const (
	GoalSourceAuto      GoalSource = 0
	GoalSourceCommunity GoalSource = 1
	GoalSourceUser      GoalSource = 2
	GoalSourceInvalid   GoalSource = 0xFF
)

// HrType defines HR type
type HrType uint8

const (
	HrTypeNormal    HrType = 0
	HrTypeIrregular HrType = 1
	HrTypeInvalid   HrType = 0xFF
)

// BpStatus defines blood pressure status
type BpStatus uint8

const (
	BpStatusNoError                 BpStatus = 0
	BpStatusErrorIncompleteData     BpStatus = 1
	BpStatusErrorNoMeasurement      BpStatus = 2
	BpStatusErrorDataOutOfRange     BpStatus = 3
	BpStatusErrorIrregularHeartRate BpStatus = 4
	BpStatusInvalid                 BpStatus = 0xFF
)

// ActivitySubtype defines activity subtype
type ActivitySubtype uint8

const (
	ActivitySubtypeGeneric       ActivitySubtype = 0
	ActivitySubtypeTreadmill     ActivitySubtype = 1
	ActivitySubtypeStreet        ActivitySubtype = 2
	ActivitySubtypeTrail         ActivitySubtype = 3
	ActivitySubtypeTrack         ActivitySubtype = 4
	ActivitySubtypeSpin          ActivitySubtype = 5
	ActivitySubtypeIndoorCycling ActivitySubtype = 6
	ActivitySubtypeRoad          ActivitySubtype = 7
	ActivitySubtypeMountain      ActivitySubtype = 8
	ActivitySubtypeDownhill      ActivitySubtype = 9
	ActivitySubtypeRecumbent     ActivitySubtype = 10
	ActivitySubtypeCyclocross    ActivitySubtype = 11
	ActivitySubtypeHandCycling   ActivitySubtype = 12
	ActivitySubtypeTrackCycling  ActivitySubtype = 13
	ActivitySubtypeIndoorRowing  ActivitySubtype = 14
	ActivitySubtypeElliptical    ActivitySubtype = 15
	ActivitySubtypeStairClimbing ActivitySubtype = 16
	ActivitySubtypeLapSwimming   ActivitySubtype = 17
	ActivitySubtypeOpenWater     ActivitySubtype = 18
	ActivitySubtypeAll           ActivitySubtype = 254
	ActivitySubtypeInvalid       ActivitySubtype = 0xFF
)

// ActivityLevel defines activity level
type ActivityLevel uint8

const (
	ActivityLevelLow     ActivityLevel = 0
	ActivityLevelMedium  ActivityLevel = 1
	ActivityLevelHigh    ActivityLevel = 2
	ActivityLevelInvalid ActivityLevel = 0xFF
)

// SegmentDeleteStatus defines segment delete status
type SegmentDeleteStatus uint8

const (
	SegmentDeleteStatusDoNotDelete SegmentDeleteStatus = 0
	SegmentDeleteStatusDeleteOne   SegmentDeleteStatus = 1
	SegmentDeleteStatusDeleteAll   SegmentDeleteStatus = 2
	SegmentDeleteStatusInvalid     SegmentDeleteStatus = 0xFF
)

// SegmentSelectionType defines segment selection type
type SegmentSelectionType uint8

const (
	SegmentSelectionTypeStarred   SegmentSelectionType = 0
	SegmentSelectionTypeSuggested SegmentSelectionType = 1
	SegmentSelectionTypeInvalid   SegmentSelectionType = 0xFF
)

// SegmentLeaderboardType defines segment leaderboard type
type SegmentLeaderboardType uint8

const (
	SegmentLeaderboardTypeOverall      SegmentLeaderboardType = 0
	SegmentLeaderboardTypePersonalBest SegmentLeaderboardType = 1
	SegmentLeaderboardTypeConnections  SegmentLeaderboardType = 2
	SegmentLeaderboardTypeGroup        SegmentLeaderboardType = 3
	SegmentLeaderboardTypeChallenger   SegmentLeaderboardType = 4
	SegmentLeaderboardTypeKom          SegmentLeaderboardType = 5
	SegmentLeaderboardTypeQom          SegmentLeaderboardType = 6
	SegmentLeaderboardTypePr           SegmentLeaderboardType = 7
	SegmentLeaderboardTypeGoal         SegmentLeaderboardType = 8
	SegmentLeaderboardTypeRival        SegmentLeaderboardType = 9
	SegmentLeaderboardTypeClubLeader   SegmentLeaderboardType = 10
	SegmentLeaderboardTypeInvalid      SegmentLeaderboardType = 0xFF
)

// LeftRightBalance100 defines left-right balance with 100 offset
type LeftRightBalance100 uint16

const (
	LeftRightBalance100Mask  LeftRightBalance100 = 0x3FFF
	LeftRightBalance100Right LeftRightBalance100 = 0x8000
)

// SportEvent defines sport event type
type SportEvent uint8

const (
	SportEventUncategorized  SportEvent = 0
	SportEventGeocaching     SportEvent = 1
	SportEventFitness        SportEvent = 2
	SportEventRecreation     SportEvent = 3
	SportEventRace           SportEvent = 4
	SportEventSpecialEvent   SportEvent = 5
	SportEventTraining       SportEvent = 6
	SportEventTransportation SportEvent = 7
	SportEventTouring        SportEvent = 8
	SportEventInvalid        SportEvent = 0xFF
)

// SegmentLapStatus defines segment lap status
type SegmentLapStatus uint8

const (
	SegmentLapStatusEnd     SegmentLapStatus = 0
	SegmentLapStatusFail    SegmentLapStatus = 1
	SegmentLapStatusInvalid SegmentLapStatus = 0xFF
)

// FileFlags defines file flags type
type FileFlags uint8

const (
	FileFlagsRead    FileFlags = 0x02
	FileFlagsWrite   FileFlags = 0x04
	FileFlagsErase   FileFlags = 0x08
	FileFlagsInvalid FileFlags = 0xFF
)

// MesgCount defines message count type
type MesgCount uint8

const (
	MesgCountNumPerFile     MesgCount = 0
	MesgCountMaxPerFile     MesgCount = 1
	MesgCountMaxPerFileType MesgCount = 2
	MesgCountInvalid        MesgCount = 0xFF
)

// TimeMode defines time mode type
type TimeMode uint8

const (
	TimeModeHour12            TimeMode = 0
	TimeModeHour24            TimeMode = 1
	TimeModeMilitary          TimeMode = 2
	TimeModeHour12WithSeconds TimeMode = 3
	TimeModeHour24WithSeconds TimeMode = 4
	TimeModeUtc               TimeMode = 5
	TimeModeInvalid           TimeMode = 0xFF
)

// BacklightMode defines backlight mode type
type BacklightMode uint8

const (
	BacklightModeOff                                 BacklightMode = 0
	BacklightModeManual                              BacklightMode = 1
	BacklightModeKeyAndMessages                      BacklightMode = 2
	BacklightModeAutoBrightness                      BacklightMode = 3
	BacklightModeSmartNotifications                  BacklightMode = 4
	BacklightModeKeyAndMessagesNight                 BacklightMode = 5
	BacklightModeKeyAndMessagesAndSmartNotifications BacklightMode = 6
	BacklightModeInvalid                             BacklightMode = 0xFF
)

// DateMode defines date mode type
type DateMode uint8

const (
	DateModeDayMonth DateMode = 0
	DateModeMonthDay DateMode = 1
	DateModeInvalid  DateMode = 0xFF
)

// DisplayOrientation defines display orientation type
type DisplayOrientation uint8

const (
	DisplayOrientationAuto             DisplayOrientation = 0
	DisplayOrientationPortrait         DisplayOrientation = 1
	DisplayOrientationLandscape        DisplayOrientation = 2
	DisplayOrientationPortraitFlipped  DisplayOrientation = 3
	DisplayOrientationLandscapeFlipped DisplayOrientation = 4
	DisplayOrientationInvalid          DisplayOrientation = 0xFF
)

// Side defines side type
type Side uint8

const (
	SideRight   Side = 0
	SideLeft    Side = 1
	SideInvalid Side = 0xFF
)

// AutoSyncFrequency defines auto sync frequency type
type AutoSyncFrequency uint8

const (
	AutoSyncFrequencyNever        AutoSyncFrequency = 0
	AutoSyncFrequencyOccasionally AutoSyncFrequency = 1
	AutoSyncFrequencyFrequent     AutoSyncFrequency = 2
	AutoSyncFrequencyOnceADay     AutoSyncFrequency = 3
	AutoSyncFrequencyRemote       AutoSyncFrequency = 4
	AutoSyncFrequencyInvalid      AutoSyncFrequency = 0xFF
)

// AutoActivityDetect defines auto activity detect type
type AutoActivityDetect uint32

const (
	AutoActivityDetectNone       AutoActivityDetect = 0x00000000
	AutoActivityDetectRunning    AutoActivityDetect = 0x00000001
	AutoActivityDetectCycling    AutoActivityDetect = 0x00000002
	AutoActivityDetectSwimming   AutoActivityDetect = 0x00000004
	AutoActivityDetectWalking    AutoActivityDetect = 0x00000008
	AutoActivityDetectElliptical AutoActivityDetect = 0x00000020
	AutoActivityDetectSedentary  AutoActivityDetect = 0x00000400
)

// SportBits0 defines sport bits 0 type
type SportBits0 uint8

const (
	SportBits0Generic          SportBits0 = 0x01
	SportBits0Running          SportBits0 = 0x02
	SportBits0Cycling          SportBits0 = 0x04
	SportBits0Transition       SportBits0 = 0x08
	SportBits0FitnessEquipment SportBits0 = 0x10
	SportBits0Swimming         SportBits0 = 0x20
	SportBits0Basketball       SportBits0 = 0x40
	SportBits0Soccer           SportBits0 = 0x80
)

// WorkoutCapabilities already defined in types.go

// ConnectivityCapabilities defines connectivity capabilities type
type ConnectivityCapabilities uint32

const (
	ConnectivityCapabilitiesBluetooth                       ConnectivityCapabilities = 0x00000001
	ConnectivityCapabilitiesBluetoothLe                     ConnectivityCapabilities = 0x00000002
	ConnectivityCapabilitiesAnt                             ConnectivityCapabilities = 0x00000004
	ConnectivityCapabilitiesActivityUpload                  ConnectivityCapabilities = 0x00000008
	ConnectivityCapabilitiesCourseDownload                  ConnectivityCapabilities = 0x00000010
	ConnectivityCapabilitiesWorkoutDownload                 ConnectivityCapabilities = 0x00000020
	ConnectivityCapabilitiesLiveTrack                       ConnectivityCapabilities = 0x00000040
	ConnectivityCapabilitiesWeatherConditions               ConnectivityCapabilities = 0x00000080
	ConnectivityCapabilitiesWeatherAlerts                   ConnectivityCapabilities = 0x00000100
	ConnectivityCapabilitiesGpsEphemerisDownload            ConnectivityCapabilities = 0x00000200
	ConnectivityCapabilitiesExplicitArchive                 ConnectivityCapabilities = 0x00000400
	ConnectivityCapabilitiesSetupIncomplete                 ConnectivityCapabilities = 0x00000800
	ConnectivityCapabilitiesContinueSyncAfterSoftwareUpdate ConnectivityCapabilities = 0x00001000
	ConnectivityCapabilitiesConnectIqAppDownload            ConnectivityCapabilities = 0x00002000
	ConnectivityCapabilitiesGolfCourseDownload              ConnectivityCapabilities = 0x00004000
	ConnectivityCapabilitiesDeviceInitiatesSync             ConnectivityCapabilities = 0x00008000
	ConnectivityCapabilitiesConnectIqWatchAppDownload       ConnectivityCapabilities = 0x00010000
	ConnectivityCapabilitiesConnectIqWidgetDownload         ConnectivityCapabilities = 0x00020000
	ConnectivityCapabilitiesConnectIqWatchFaceDownload      ConnectivityCapabilities = 0x00040000
	ConnectivityCapabilitiesConnectIqDataFieldDownload      ConnectivityCapabilities = 0x00080000
	ConnectivityCapabilitiesConnectIqAppManagment           ConnectivityCapabilities = 0x00100000
	ConnectivityCapabilitiesSwingSensor                     ConnectivityCapabilities = 0x00200000
	ConnectivityCapabilitiesSwingSensorRemote               ConnectivityCapabilities = 0x00400000
	ConnectivityCapabilitiesIncidentDetection               ConnectivityCapabilities = 0x00800000
	ConnectivityCapabilitiesAudioPrompts                    ConnectivityCapabilities = 0x01000000
	ConnectivityCapabilitiesWifiVerification                ConnectivityCapabilities = 0x02000000
	ConnectivityCapabilitiesTrueUp                          ConnectivityCapabilities = 0x04000000
	ConnectivityCapabilitiesFindMyWatch                     ConnectivityCapabilities = 0x08000000
	ConnectivityCapabilitiesRemoteManualSync                ConnectivityCapabilities = 0x10000000
	ConnectivityCapabilitiesLiveTrackAutoStart              ConnectivityCapabilities = 0x20000000
	ConnectivityCapabilitiesLiveTrackMessaging              ConnectivityCapabilities = 0x40000000
	ConnectivityCapabilitiesInstantInput                    ConnectivityCapabilities = 0x80000000
)

// WatchfaceMode defines watchface mode type
type WatchfaceMode uint8

const (
	WatchfaceModeDigital   WatchfaceMode = 0
	WatchfaceModeAnalog    WatchfaceMode = 1
	WatchfaceModeConnectIq WatchfaceMode = 2
	WatchfaceModeDisabled  WatchfaceMode = 3
	WatchfaceModeInvalid   WatchfaceMode = 0xFF
)

// Switch defines switch type
type Switch uint8

const (
	SwitchOff     Switch = 0
	SwitchOn      Switch = 1
	SwitchAuto    Switch = 2
	SwitchInvalid Switch = 0xFF
)

// HrZoneCalc defines HR zone calculation type
type HrZoneCalc uint8

const (
	HrZoneCalcCustom       HrZoneCalc = 0
	HrZoneCalcPercentMaxHr HrZoneCalc = 1
	HrZoneCalcPercentHrr   HrZoneCalc = 2
	HrZoneCalcPercentLthr  HrZoneCalc = 3
	HrZoneCalcInvalid      HrZoneCalc = 0xFF
)

// PwrZoneCalc defines power zone calculation type
type PwrZoneCalc uint8

const (
	PwrZoneCalcCustom     PwrZoneCalc = 0
	PwrZoneCalcPercentFtp PwrZoneCalc = 1
	PwrZoneCalcInvalid    PwrZoneCalc = 0xFF
)

// SplitType defines split type
type SplitType uint8

const (
	SplitTypeAscentSplit      SplitType = 1
	SplitTypeDescentSplit     SplitType = 2
	SplitTypeIntervalActive   SplitType = 3
	SplitTypeIntervalRest     SplitType = 4
	SplitTypeIntervalWarmup   SplitType = 5
	SplitTypeIntervalCooldown SplitType = 6
	SplitTypeIntervalRecovery SplitType = 7
	SplitTypeIntervalOther    SplitType = 8
	SplitTypeClimbActive      SplitType = 9
	SplitTypeClimbRest        SplitType = 10
	SplitTypeSurfActive       SplitType = 11
	SplitTypeRunActive        SplitType = 12
	SplitTypeRunRest          SplitType = 13
	SplitTypeWorkoutRound     SplitType = 14
	SplitTypeRwdRun           SplitType = 17
	SplitTypeRwdWalk          SplitType = 18
	SplitTypeWindsurfActive   SplitType = 21
	SplitTypeRwdStand         SplitType = 22
	SplitTypeTransition       SplitType = 23
	SplitTypeSkiLiftActive    SplitType = 28
	SplitTypeSkiRunActive     SplitType = 29
	SplitTypeInvalid          SplitType = 0xFF
)

// ClimbProEvent defines ClimbPro event type
type ClimbProEvent uint8

const (
	ClimbProEventApproach ClimbProEvent = 0
	ClimbProEventStart    ClimbProEvent = 1
	ClimbProEventComplete ClimbProEvent = 2
	ClimbProEventInvalid  ClimbProEvent = 0xFF
)

// Bool is the FIT boolean type
type Bool uint8

const (
	BoolFalse   Bool = 0
	BoolTrue    Bool = 1
	BoolInvalid Bool = 0xFF
)
// Activityclass type
type ActivityClass byte

const (
	ActivityClassLevel ActivityClass = 0x7F // 0 to 100
	ActivityClassLevelMax ActivityClass = 100
	ActivityClassAthlete ActivityClass = 0x80
	ActivityClassInvalid ActivityClass = 0xFF
)

// Analogwatchfacelayout type
type AnalogWatchfaceLayout byte

const (
	AnalogWatchfaceLayoutMinimal AnalogWatchfaceLayout = 0
	AnalogWatchfaceLayoutTraditional AnalogWatchfaceLayout = 1
	AnalogWatchfaceLayoutModern AnalogWatchfaceLayout = 2
	AnalogWatchfaceLayoutInvalid AnalogWatchfaceLayout = 0xFF
)

// Antnetwork type
type AntNetwork byte

const (
	AntNetworkPublic AntNetwork = 0
	AntNetworkAntplus AntNetwork = 1
	AntNetworkAntfs AntNetwork = 2
	AntNetworkPrivate AntNetwork = 3
	AntNetworkInvalid AntNetwork = 0xFF
)

// Antplusdevicetype type
type AntplusDeviceType uint8

const (
	AntplusDeviceTypeAntfs AntplusDeviceType = 1
	AntplusDeviceTypeBikePower AntplusDeviceType = 11
	AntplusDeviceTypeEnvironmentSensorLegacy AntplusDeviceType = 12
	AntplusDeviceTypeMultiSportSpeedDistance AntplusDeviceType = 15
	AntplusDeviceTypeControl AntplusDeviceType = 16
	AntplusDeviceTypeFitnessEquipment AntplusDeviceType = 17
	AntplusDeviceTypeBloodPressure AntplusDeviceType = 18
	AntplusDeviceTypeGeocacheNode AntplusDeviceType = 19
	AntplusDeviceTypeLightElectricVehicle AntplusDeviceType = 20
	AntplusDeviceTypeEnvSensor AntplusDeviceType = 25
	AntplusDeviceTypeRacquet AntplusDeviceType = 26
	AntplusDeviceTypeControlHub AntplusDeviceType = 27
	AntplusDeviceTypeMuscleOxygen AntplusDeviceType = 31
	AntplusDeviceTypeShifting AntplusDeviceType = 34
	AntplusDeviceTypeBikeLightMain AntplusDeviceType = 35
	AntplusDeviceTypeBikeLightShared AntplusDeviceType = 36
	AntplusDeviceTypeExd AntplusDeviceType = 38
	AntplusDeviceTypeBikeRadar AntplusDeviceType = 40
	AntplusDeviceTypeBikeAero AntplusDeviceType = 46
	AntplusDeviceTypeWeightScale AntplusDeviceType = 119
	AntplusDeviceTypeHeartRate AntplusDeviceType = 120
	AntplusDeviceTypeBikeSpeedCadence AntplusDeviceType = 121
	AntplusDeviceTypeBikeCadence AntplusDeviceType = 122
	AntplusDeviceTypeBikeSpeed AntplusDeviceType = 123
	AntplusDeviceTypeStrideSpeedDistance AntplusDeviceType = 124
	AntplusDeviceTypeInvalid AntplusDeviceType = 0xFF
)

// Attitudestage type
type AttitudeStage byte

const (
	AttitudeStageFailed AttitudeStage = 0
	AttitudeStageAligning AttitudeStage = 1
	AttitudeStageDegraded AttitudeStage = 2
	AttitudeStageValid AttitudeStage = 3
	AttitudeStageInvalid AttitudeStage = 0xFF
)

// Attitudevalidity type
type AttitudeValidity uint16

const (
	AttitudeValidityTrackAngleHeadingValid AttitudeValidity = 0x0001
	AttitudeValidityPitchValid AttitudeValidity = 0x0002
	AttitudeValidityRollValid AttitudeValidity = 0x0004
	AttitudeValidityLateralBodyAccelValid AttitudeValidity = 0x0008
	AttitudeValidityNormalBodyAccelValid AttitudeValidity = 0x0010
	AttitudeValidityTurnRateValid AttitudeValidity = 0x0020
	AttitudeValidityHwFail AttitudeValidity = 0x0040
	AttitudeValidityMagInvalid AttitudeValidity = 0x0080
	AttitudeValidityNoGps AttitudeValidity = 0x0100
	AttitudeValidityGpsInvalid AttitudeValidity = 0x0200
	AttitudeValiditySolutionCoasting AttitudeValidity = 0x0400
	AttitudeValidityTrueTrackAngle AttitudeValidity = 0x0800
	AttitudeValidityMagneticHeading AttitudeValidity = 0x1000
	AttitudeValidityInvalid AttitudeValidity = 0xFFFF
)

// Autolaptrigger type
type AutolapTrigger byte

const (
	AutolapTriggerTime AutolapTrigger = 0
	AutolapTriggerDistance AutolapTrigger = 1
	AutolapTriggerPositionStart AutolapTrigger = 2
	AutolapTriggerPositionLap AutolapTrigger = 3
	AutolapTriggerPositionWaypoint AutolapTrigger = 4
	AutolapTriggerPositionMarked AutolapTrigger = 5
	AutolapTriggerOff AutolapTrigger = 6
	AutolapTriggerAutoSelect AutolapTrigger = 13
	AutolapTriggerInvalid AutolapTrigger = 0xFF
)

// Autoscroll type
type Autoscroll byte

const (
	AutoscrollNone Autoscroll = 0
	AutoscrollSlow Autoscroll = 1
	AutoscrollMedium Autoscroll = 2
	AutoscrollFast Autoscroll = 3
	AutoscrollInvalid Autoscroll = 0xFF
)

// Backlighttimeout type
type BacklightTimeout uint8

const (
	BacklightTimeoutInfinite BacklightTimeout = 0 // Backlight stays on forever.
	BacklightTimeoutInvalid BacklightTimeout = 0xFF
)

// Bodylocation type
type BodyLocation byte

const (
	BodyLocationLeftLeg BodyLocation = 0
	BodyLocationLeftCalf BodyLocation = 1
	BodyLocationLeftShin BodyLocation = 2
	BodyLocationLeftHamstring BodyLocation = 3
	BodyLocationLeftQuad BodyLocation = 4
	BodyLocationLeftGlute BodyLocation = 5
	BodyLocationRightLeg BodyLocation = 6
	BodyLocationRightCalf BodyLocation = 7
	BodyLocationRightShin BodyLocation = 8
	BodyLocationRightHamstring BodyLocation = 9
	BodyLocationRightQuad BodyLocation = 10
	BodyLocationRightGlute BodyLocation = 11
	BodyLocationTorsoBack BodyLocation = 12
	BodyLocationLeftLowerBack BodyLocation = 13
	BodyLocationLeftUpperBack BodyLocation = 14
	BodyLocationRightLowerBack BodyLocation = 15
	BodyLocationRightUpperBack BodyLocation = 16
	BodyLocationTorsoFront BodyLocation = 17
	BodyLocationLeftAbdomen BodyLocation = 18
	BodyLocationLeftChest BodyLocation = 19
	BodyLocationRightAbdomen BodyLocation = 20
	BodyLocationRightChest BodyLocation = 21
	BodyLocationLeftArm BodyLocation = 22
	BodyLocationLeftShoulder BodyLocation = 23
	BodyLocationLeftBicep BodyLocation = 24
	BodyLocationLeftTricep BodyLocation = 25
	BodyLocationLeftBrachioradialis BodyLocation = 26 // Left anterior forearm
	BodyLocationLeftForearmExtensors BodyLocation = 27 // Left posterior forearm
	BodyLocationRightArm BodyLocation = 28
	BodyLocationRightShoulder BodyLocation = 29
	BodyLocationRightBicep BodyLocation = 30
	BodyLocationRightTricep BodyLocation = 31
	BodyLocationRightBrachioradialis BodyLocation = 32 // Right anterior forearm
	BodyLocationRightForearmExtensors BodyLocation = 33 // Right posterior forearm
	BodyLocationNeck BodyLocation = 34
	BodyLocationThroat BodyLocation = 35
	BodyLocationWaistMidBack BodyLocation = 36
	BodyLocationWaistFront BodyLocation = 37
	BodyLocationWaistLeft BodyLocation = 38
	BodyLocationWaistRight BodyLocation = 39
	BodyLocationInvalid BodyLocation = 0xFF
)

// Cameraeventtype type
type CameraEventType byte

const (
	CameraEventTypeVideoStart CameraEventType = 0 // Start of video recording
	CameraEventTypeVideoSplit CameraEventType = 1 // Mark of video file split (end of one file, beginning of the other)
	CameraEventTypeVideoEnd CameraEventType = 2 // End of video recording
	CameraEventTypePhotoTaken CameraEventType = 3 // Still photo taken
	CameraEventTypeVideoSecondStreamStart CameraEventType = 4
	CameraEventTypeVideoSecondStreamSplit CameraEventType = 5
	CameraEventTypeVideoSecondStreamEnd CameraEventType = 6
	CameraEventTypeVideoSplitStart CameraEventType = 7 // Mark of video file split start
	CameraEventTypeVideoSecondStreamSplitStart CameraEventType = 8
	CameraEventTypeVideoPause CameraEventType = 11 // Mark when a video recording has been paused
	CameraEventTypeVideoSecondStreamPause CameraEventType = 12
	CameraEventTypeVideoResume CameraEventType = 13 // Mark when a video recording has been resumed
	CameraEventTypeVideoSecondStreamResume CameraEventType = 14
	CameraEventTypeInvalid CameraEventType = 0xFF
)

// Cameraorientationtype type
type CameraOrientationType byte

const (
	CameraOrientationTypeCameraOrientation0 CameraOrientationType = 0
	CameraOrientationTypeCameraOrientation90 CameraOrientationType = 1
	CameraOrientationTypeCameraOrientation180 CameraOrientationType = 2
	CameraOrientationTypeCameraOrientation270 CameraOrientationType = 3
	CameraOrientationTypeInvalid CameraOrientationType = 0xFF
)

// Commtimeouttype type
type CommTimeoutType uint16

const (
	CommTimeoutTypeWildcardPairingTimeout CommTimeoutType = 0 // Timeout pairing to any device
	CommTimeoutTypePairingTimeout CommTimeoutType = 1 // Timeout pairing to previously paired device
	CommTimeoutTypeConnectionLost CommTimeoutType = 2 // Temporary loss of communications
	CommTimeoutTypeConnectionTimeout CommTimeoutType = 3 // Connection closed due to extended bad communications
	CommTimeoutTypeInvalid CommTimeoutType = 0xFFFF
)

// Dayofweek type
type DayOfWeek byte

const (
	DayOfWeekSunday DayOfWeek = 0
	DayOfWeekMonday DayOfWeek = 1
	DayOfWeekTuesday DayOfWeek = 2
	DayOfWeekWednesday DayOfWeek = 3
	DayOfWeekThursday DayOfWeek = 4
	DayOfWeekFriday DayOfWeek = 5
	DayOfWeekSaturday DayOfWeek = 6
	DayOfWeekInvalid DayOfWeek = 0xFF
)

// Deviceindex type
type DeviceIndex uint8

const (
	DeviceIndexCreator DeviceIndex = 0 // Creator of the file is always device index 0.
	DeviceIndexInvalid DeviceIndex = 0xFF
)

// Digitalwatchfacelayout type
type DigitalWatchfaceLayout byte

const (
	DigitalWatchfaceLayoutTraditional DigitalWatchfaceLayout = 0
	DigitalWatchfaceLayoutModern DigitalWatchfaceLayout = 1
	DigitalWatchfaceLayoutBold DigitalWatchfaceLayout = 2
	DigitalWatchfaceLayoutInvalid DigitalWatchfaceLayout = 0xFF
)

// Displayheart type
type DisplayHeart byte

const (
	DisplayHeartBpm DisplayHeart = 0
	DisplayHeartMax DisplayHeart = 1
	DisplayHeartReserve DisplayHeart = 2
	DisplayHeartInvalid DisplayHeart = 0xFF
)

// Displayposition type
type DisplayPosition byte

const (
	DisplayPositionDegree DisplayPosition = 0  // dd.dddddd
	DisplayPositionDegreeMinute DisplayPosition = 1  // dddmm.mmm
	DisplayPositionDegreeMinuteSecond DisplayPosition = 2  // dddmmss
	DisplayPositionAustrianGrid DisplayPosition = 3  // Austrian Grid (BMN)
	DisplayPositionBritishGrid DisplayPosition = 4  // British National Grid
	DisplayPositionDutchGrid DisplayPosition = 5  // Dutch grid system
	DisplayPositionHungarianGrid DisplayPosition = 6  // Hungarian grid system
	DisplayPositionFinnishGrid DisplayPosition = 7  // Finnish grid system Zone3 KKJ27
	DisplayPositionGermanGrid DisplayPosition = 8  // Gausss Krueger (German)
	DisplayPositionIcelandicGrid DisplayPosition = 9  // Icelandic Grid
	DisplayPositionIndonesianEquatorial DisplayPosition = 10 // Indonesian Equatorial LCO
	DisplayPositionIndonesianIrian DisplayPosition = 11 // Indonesian Irian LCO
	DisplayPositionIndonesianSouthern DisplayPosition = 12 // Indonesian Southern LCO
	DisplayPositionIndiaZone0 DisplayPosition = 13 // India zone 0
	DisplayPositionIndiaZoneIa DisplayPosition = 14 // India zone IA
	DisplayPositionIndiaZoneIb DisplayPosition = 15 // India zone IB
	DisplayPositionIndiaZoneIia DisplayPosition = 16 // India zone IIA
	DisplayPositionIndiaZoneIib DisplayPosition = 17 // India zone IIB
	DisplayPositionIndiaZoneIiia DisplayPosition = 18 // India zone IIIA
	DisplayPositionIndiaZoneIiib DisplayPosition = 19 // India zone IIIB
	DisplayPositionIndiaZoneIva DisplayPosition = 20 // India zone IVA
	DisplayPositionIndiaZoneIvb DisplayPosition = 21 // India zone IVB
	DisplayPositionIrishTransverse DisplayPosition = 22 // Irish Transverse Mercator
	DisplayPositionIrishGrid DisplayPosition = 23 // Irish Grid
	DisplayPositionLoran DisplayPosition = 24 // Loran TD
	DisplayPositionMaidenheadGrid DisplayPosition = 25 // Maidenhead grid system
	DisplayPositionMgrsGrid DisplayPosition = 26 // MGRS grid system
	DisplayPositionNewZealandGrid DisplayPosition = 27 // New Zealand grid system
	DisplayPositionNewZealandTransverse DisplayPosition = 28 // New Zealand Transverse Mercator
	DisplayPositionQatarGrid DisplayPosition = 29 // Qatar National Grid
	DisplayPositionModifiedSwedishGrid DisplayPosition = 30 // Modified RT-90 (Sweden)
	DisplayPositionSwedishGrid DisplayPosition = 31 // RT-90 (Sweden)
	DisplayPositionSouthAfricanGrid DisplayPosition = 32 // South African Grid
	DisplayPositionSwissGrid DisplayPosition = 33 // Swiss CH-1903 grid
	DisplayPositionTaiwanGrid DisplayPosition = 34 // Taiwan Grid
	DisplayPositionUnitedStatesGrid DisplayPosition = 35 // United States National Grid
	DisplayPositionUtmUpsGrid DisplayPosition = 36 // UTM/UPS grid system
	DisplayPositionWestMalayan DisplayPosition = 37 // West Malayan RSO
	DisplayPositionBorneoRso DisplayPosition = 38 // Borneo RSO
	DisplayPositionEstonianGrid DisplayPosition = 39 // Estonian grid system
	DisplayPositionLatvianGrid DisplayPosition = 40 // Latvian Transverse Mercator
	DisplayPositionSwedishRef99Grid DisplayPosition = 41 // Reference Grid 99 TM (Swedish)
	DisplayPositionInvalid DisplayPosition = 0xFF
)

// Displaypower type
type DisplayPower byte

const (
	DisplayPowerWatts DisplayPower = 0
	DisplayPowerPercentFtp DisplayPower = 1
	DisplayPowerInvalid DisplayPower = 0xFF
)

// Divealarmtype type
type DiveAlarmType byte

const (
	DiveAlarmTypeDepth DiveAlarmType = 0 // Alarm when a certain depth is crossed
	DiveAlarmTypeTime DiveAlarmType = 1 // Alarm when a certain time has transpired
	DiveAlarmTypeSpeed DiveAlarmType = 2 // Alarm when a certain ascent or descent rate is exceeded
	DiveAlarmTypeInvalid DiveAlarmType = 0xFF
)

// Divealert type
type DiveAlert byte

const (
	DiveAlertNdlReached DiveAlert = 0
	DiveAlertGasSwitchPrompted DiveAlert = 1
	DiveAlertNearSurface DiveAlert = 2
	DiveAlertApproachingNdl DiveAlert = 3
	DiveAlertPo2Warn DiveAlert = 4
	DiveAlertPo2CritHigh DiveAlert = 5
	DiveAlertPo2CritLow DiveAlert = 6
	DiveAlertTimeAlert DiveAlert = 7
	DiveAlertDepthAlert DiveAlert = 8
	DiveAlertDecoCeilingBroken DiveAlert = 9
	DiveAlertDecoComplete DiveAlert = 10
	DiveAlertSafetyStopBroken DiveAlert = 11
	DiveAlertSafetyStopComplete DiveAlert = 12
	DiveAlertCnsWarning DiveAlert = 13
	DiveAlertCnsCritical DiveAlert = 14
	DiveAlertOtuWarning DiveAlert = 15
	DiveAlertOtuCritical DiveAlert = 16
	DiveAlertAscentCritical DiveAlert = 17
	DiveAlertAlertDismissedByKey DiveAlert = 18
	DiveAlertAlertDismissedByTimeout DiveAlert = 19
	DiveAlertBatteryLow DiveAlert = 20
	DiveAlertBatteryCritical DiveAlert = 21
	DiveAlertSafetyStopStarted DiveAlert = 22
	DiveAlertApproachingFirstDecoStop DiveAlert = 23
	DiveAlertSetpointSwitchAutoLow DiveAlert = 24
	DiveAlertSetpointSwitchAutoHigh DiveAlert = 25
	DiveAlertSetpointSwitchManualLow DiveAlert = 26
	DiveAlertSetpointSwitchManualHigh DiveAlert = 27
	DiveAlertAutoSetpointSwitchIgnored DiveAlert = 28
	DiveAlertSwitchedToOpenCircuit DiveAlert = 29
	DiveAlertSwitchedToClosedCircuit DiveAlert = 30
	DiveAlertTankBatteryLow DiveAlert = 32
	DiveAlertPo2CcrDilLow DiveAlert = 33 // ccr diluent has low po2
	DiveAlertDecoStopCleared DiveAlert = 34 // a deco stop has been cleared
	DiveAlertApneaNeutralBuoyancy DiveAlert = 35 // Target Depth Apnea Alarm triggered
	DiveAlertApneaTargetDepth DiveAlert = 36 // Neutral Buoyance Apnea Alarm triggered
	DiveAlertApneaSurface DiveAlert = 37 // Surface Apnea Alarm triggered
	DiveAlertApneaHighSpeed DiveAlert = 38 // High Speed Apnea Alarm triggered
	DiveAlertApneaLowSpeed DiveAlert = 39 // Low Speed Apnea Alarm triggered
	DiveAlertInvalid DiveAlert = 0xFF
)

// Divebacklightmode type
type DiveBacklightMode byte

const (
	DiveBacklightModeAtDepth DiveBacklightMode = 0
	DiveBacklightModeAlwaysOn DiveBacklightMode = 1
	DiveBacklightModeInvalid DiveBacklightMode = 0xFF
)

// Divegasmode type
type DiveGasMode byte

const (
	DiveGasModeOpenCircuit DiveGasMode = 0
	DiveGasModeClosedCircuitDiluent DiveGasMode = 1
	DiveGasModeInvalid DiveGasMode = 0xFF
)

// Divegasstatus type
type DiveGasStatus byte

const (
	DiveGasStatusDisabled DiveGasStatus = 0
	DiveGasStatusEnabled DiveGasStatus = 1
	DiveGasStatusBackupOnly DiveGasStatus = 2
	DiveGasStatusInvalid DiveGasStatus = 0xFF
)

// Exddataunits type
type ExdDataUnits byte

const (
	ExdDataUnitsNoUnits ExdDataUnits = 0
	ExdDataUnitsLaps ExdDataUnits = 1
	ExdDataUnitsMilesPerHour ExdDataUnits = 2
	ExdDataUnitsKilometersPerHour ExdDataUnits = 3
	ExdDataUnitsFeetPerHour ExdDataUnits = 4
	ExdDataUnitsMetersPerHour ExdDataUnits = 5
	ExdDataUnitsDegreesCelsius ExdDataUnits = 6
	ExdDataUnitsDegreesFahrenheit ExdDataUnits = 7
	ExdDataUnitsZone ExdDataUnits = 8
	ExdDataUnitsGear ExdDataUnits = 9
	ExdDataUnitsRpm ExdDataUnits = 10
	ExdDataUnitsBpm ExdDataUnits = 11
	ExdDataUnitsDegrees ExdDataUnits = 12
	ExdDataUnitsMillimeters ExdDataUnits = 13
	ExdDataUnitsMeters ExdDataUnits = 14
	ExdDataUnitsKilometers ExdDataUnits = 15
	ExdDataUnitsFeet ExdDataUnits = 16
	ExdDataUnitsYards ExdDataUnits = 17
	ExdDataUnitsKilofeet ExdDataUnits = 18
	ExdDataUnitsMiles ExdDataUnits = 19
	ExdDataUnitsTime ExdDataUnits = 20
	ExdDataUnitsEnumTurnType ExdDataUnits = 21
	ExdDataUnitsPercent ExdDataUnits = 22
	ExdDataUnitsWatts ExdDataUnits = 23
	ExdDataUnitsWattsPerKilogram ExdDataUnits = 24
	ExdDataUnitsEnumBatteryStatus ExdDataUnits = 25
	ExdDataUnitsEnumBikeLightBeamAngleMode ExdDataUnits = 26
	ExdDataUnitsEnumBikeLightBatteryStatus ExdDataUnits = 27
	ExdDataUnitsEnumBikeLightNetworkConfigType ExdDataUnits = 28
	ExdDataUnitsLights ExdDataUnits = 29
	ExdDataUnitsSeconds ExdDataUnits = 30
	ExdDataUnitsMinutes ExdDataUnits = 31
	ExdDataUnitsHours ExdDataUnits = 32
	ExdDataUnitsCalories ExdDataUnits = 33
	ExdDataUnitsKilojoules ExdDataUnits = 34
	ExdDataUnitsMilliseconds ExdDataUnits = 35
	ExdDataUnitsSecondPerMile ExdDataUnits = 36
	ExdDataUnitsSecondPerKilometer ExdDataUnits = 37
	ExdDataUnitsCentimeter ExdDataUnits = 38
	ExdDataUnitsEnumCoursePoint ExdDataUnits = 39
	ExdDataUnitsBradians ExdDataUnits = 40
	ExdDataUnitsEnumSport ExdDataUnits = 41
	ExdDataUnitsInchesHg ExdDataUnits = 42
	ExdDataUnitsMmHg ExdDataUnits = 43
	ExdDataUnitsMbars ExdDataUnits = 44
	ExdDataUnitsHectoPascals ExdDataUnits = 45
	ExdDataUnitsFeetPerMin ExdDataUnits = 46
	ExdDataUnitsMetersPerMin ExdDataUnits = 47
	ExdDataUnitsMetersPerSec ExdDataUnits = 48
	ExdDataUnitsEightCardinal ExdDataUnits = 49
	ExdDataUnitsInvalid ExdDataUnits = 0xFF
)

// Exddescriptors type
type ExdDescriptors byte

const (
	ExdDescriptorsBikeLightBatteryStatus ExdDescriptors = 0
	ExdDescriptorsBeamAngleStatus ExdDescriptors = 1
	ExdDescriptorsBateryLevel ExdDescriptors = 2
	ExdDescriptorsLightNetworkMode ExdDescriptors = 3
	ExdDescriptorsNumberLightsConnected ExdDescriptors = 4
	ExdDescriptorsCadence ExdDescriptors = 5
	ExdDescriptorsDistance ExdDescriptors = 6
	ExdDescriptorsEstimatedTimeOfArrival ExdDescriptors = 7
	ExdDescriptorsHeading ExdDescriptors = 8
	ExdDescriptorsTime ExdDescriptors = 9
	ExdDescriptorsBatteryLevel ExdDescriptors = 10
	ExdDescriptorsTrainerResistance ExdDescriptors = 11
	ExdDescriptorsTrainerTargetPower ExdDescriptors = 12
	ExdDescriptorsTimeSeated ExdDescriptors = 13
	ExdDescriptorsTimeStanding ExdDescriptors = 14
	ExdDescriptorsElevation ExdDescriptors = 15
	ExdDescriptorsGrade ExdDescriptors = 16
	ExdDescriptorsAscent ExdDescriptors = 17
	ExdDescriptorsDescent ExdDescriptors = 18
	ExdDescriptorsVerticalSpeed ExdDescriptors = 19
	ExdDescriptorsDi2BatteryLevel ExdDescriptors = 20
	ExdDescriptorsFrontGear ExdDescriptors = 21
	ExdDescriptorsRearGear ExdDescriptors = 22
	ExdDescriptorsGearRatio ExdDescriptors = 23
	ExdDescriptorsHeartRate ExdDescriptors = 24
	ExdDescriptorsHeartRateZone ExdDescriptors = 25
	ExdDescriptorsTimeInHeartRateZone ExdDescriptors = 26
	ExdDescriptorsHeartRateReserve ExdDescriptors = 27
	ExdDescriptorsCalories ExdDescriptors = 28
	ExdDescriptorsGpsAccuracy ExdDescriptors = 29
	ExdDescriptorsGpsSignalStrength ExdDescriptors = 30
	ExdDescriptorsTemperature ExdDescriptors = 31
	ExdDescriptorsTimeOfDay ExdDescriptors = 32
	ExdDescriptorsBalance ExdDescriptors = 33
	ExdDescriptorsPedalSmoothness ExdDescriptors = 34
	ExdDescriptorsPower ExdDescriptors = 35
	ExdDescriptorsFunctionalThresholdPower ExdDescriptors = 36
	ExdDescriptorsIntensityFactor ExdDescriptors = 37
	ExdDescriptorsWork ExdDescriptors = 38
	ExdDescriptorsPowerRatio ExdDescriptors = 39
	ExdDescriptorsNormalizedPower ExdDescriptors = 40
	ExdDescriptorsTrainingStressScore ExdDescriptors = 41
	ExdDescriptorsTimeOnZone ExdDescriptors = 42
	ExdDescriptorsSpeed ExdDescriptors = 43
	ExdDescriptorsLaps ExdDescriptors = 44
	ExdDescriptorsReps ExdDescriptors = 45
	ExdDescriptorsWorkoutStep ExdDescriptors = 46
	ExdDescriptorsCourseDistance ExdDescriptors = 47
	ExdDescriptorsNavigationDistance ExdDescriptors = 48
	ExdDescriptorsCourseEstimatedTimeOfArrival ExdDescriptors = 49
	ExdDescriptorsNavigationEstimatedTimeOfArrival ExdDescriptors = 50
	ExdDescriptorsCourseTime ExdDescriptors = 51
	ExdDescriptorsNavigationTime ExdDescriptors = 52
	ExdDescriptorsCourseHeading ExdDescriptors = 53
	ExdDescriptorsNavigationHeading ExdDescriptors = 54
	ExdDescriptorsPowerZone ExdDescriptors = 55
	ExdDescriptorsTorqueEffectiveness ExdDescriptors = 56
	ExdDescriptorsTimerTime ExdDescriptors = 57
	ExdDescriptorsPowerWeightRatio ExdDescriptors = 58
	ExdDescriptorsLeftPlatformCenterOffset ExdDescriptors = 59
	ExdDescriptorsRightPlatformCenterOffset ExdDescriptors = 60
	ExdDescriptorsLeftPowerPhaseStartAngle ExdDescriptors = 61
	ExdDescriptorsRightPowerPhaseStartAngle ExdDescriptors = 62
	ExdDescriptorsLeftPowerPhaseFinishAngle ExdDescriptors = 63
	ExdDescriptorsRightPowerPhaseFinishAngle ExdDescriptors = 64
	ExdDescriptorsGears ExdDescriptors = 65 // Combined gear information
	ExdDescriptorsPace ExdDescriptors = 66
	ExdDescriptorsTrainingEffect ExdDescriptors = 67
	ExdDescriptorsVerticalOscillation ExdDescriptors = 68
	ExdDescriptorsVerticalRatio ExdDescriptors = 69
	ExdDescriptorsGroundContactTime ExdDescriptors = 70
	ExdDescriptorsLeftGroundContactTimeBalance ExdDescriptors = 71
	ExdDescriptorsRightGroundContactTimeBalance ExdDescriptors = 72
	ExdDescriptorsStrideLength ExdDescriptors = 73
	ExdDescriptorsRunningCadence ExdDescriptors = 74
	ExdDescriptorsPerformanceCondition ExdDescriptors = 75
	ExdDescriptorsCourseType ExdDescriptors = 76
	ExdDescriptorsTimeInPowerZone ExdDescriptors = 77
	ExdDescriptorsNavigationTurn ExdDescriptors = 78
	ExdDescriptorsCourseLocation ExdDescriptors = 79
	ExdDescriptorsNavigationLocation ExdDescriptors = 80
	ExdDescriptorsCompass ExdDescriptors = 81
	ExdDescriptorsGearCombo ExdDescriptors = 82
	ExdDescriptorsMuscleOxygen ExdDescriptors = 83
	ExdDescriptorsIcon ExdDescriptors = 84
	ExdDescriptorsCompassHeading ExdDescriptors = 85
	ExdDescriptorsGpsHeading ExdDescriptors = 86
	ExdDescriptorsGpsElevation ExdDescriptors = 87
	ExdDescriptorsAnaerobicTrainingEffect ExdDescriptors = 88
	ExdDescriptorsCourse ExdDescriptors = 89
	ExdDescriptorsOffCourse ExdDescriptors = 90
	ExdDescriptorsGlideRatio ExdDescriptors = 91
	ExdDescriptorsVerticalDistance ExdDescriptors = 92
	ExdDescriptorsVmg ExdDescriptors = 93
	ExdDescriptorsAmbientPressure ExdDescriptors = 94
	ExdDescriptorsPressure ExdDescriptors = 95
	ExdDescriptorsVam ExdDescriptors = 96
	ExdDescriptorsInvalid ExdDescriptors = 0xFF
)

// Exddisplaytype type
type ExdDisplayType byte

const (
	ExdDisplayTypeNumerical ExdDisplayType = 0
	ExdDisplayTypeSimple ExdDisplayType = 1
	ExdDisplayTypeGraph ExdDisplayType = 2
	ExdDisplayTypeBar ExdDisplayType = 3
	ExdDisplayTypeCircleGraph ExdDisplayType = 4
	ExdDisplayTypeVirtualPartner ExdDisplayType = 5
	ExdDisplayTypeBalance ExdDisplayType = 6
	ExdDisplayTypeStringList ExdDisplayType = 7
	ExdDisplayTypeString ExdDisplayType = 8
	ExdDisplayTypeSimpleDynamicIcon ExdDisplayType = 9
	ExdDisplayTypeGauge ExdDisplayType = 10
	ExdDisplayTypeInvalid ExdDisplayType = 0xFF
)

// Exdlayout type
type ExdLayout byte

const (
	ExdLayoutFullScreen ExdLayout = 0
	ExdLayoutHalfVertical ExdLayout = 1
	ExdLayoutHalfHorizontal ExdLayout = 2
	ExdLayoutHalfVerticalRightSplit ExdLayout = 3
	ExdLayoutHalfHorizontalBottomSplit ExdLayout = 4
	ExdLayoutFullQuarterSplit ExdLayout = 5
	ExdLayoutHalfVerticalLeftSplit ExdLayout = 6
	ExdLayoutHalfHorizontalTopSplit ExdLayout = 7
	ExdLayoutDynamic ExdLayout = 8 // The EXD may display the configured concepts in any layout it sees fit.
	ExdLayoutInvalid ExdLayout = 0xFF
)

// Exdqualifiers type
type ExdQualifiers byte

const (
	ExdQualifiersNoQualifier ExdQualifiers = 0
	ExdQualifiersInstantaneous ExdQualifiers = 1
	ExdQualifiersAverage ExdQualifiers = 2
	ExdQualifiersLap ExdQualifiers = 3
	ExdQualifiersMaximum ExdQualifiers = 4
	ExdQualifiersMaximumAverage ExdQualifiers = 5
	ExdQualifiersMaximumLap ExdQualifiers = 6
	ExdQualifiersLastLap ExdQualifiers = 7
	ExdQualifiersAverageLap ExdQualifiers = 8
	ExdQualifiersToDestination ExdQualifiers = 9
	ExdQualifiersToGo ExdQualifiers = 10
	ExdQualifiersToNext ExdQualifiers = 11
	ExdQualifiersNextCoursePoint ExdQualifiers = 12
	ExdQualifiersTotal ExdQualifiers = 13
	ExdQualifiersThreeSecondAverage ExdQualifiers = 14
	ExdQualifiersTenSecondAverage ExdQualifiers = 15
	ExdQualifiersThirtySecondAverage ExdQualifiers = 16
	ExdQualifiersPercentMaximum ExdQualifiers = 17
	ExdQualifiersPercentMaximumAverage ExdQualifiers = 18
	ExdQualifiersLapPercentMaximum ExdQualifiers = 19
	ExdQualifiersElapsed ExdQualifiers = 20
	ExdQualifiersSunrise ExdQualifiers = 21
	ExdQualifiersSunset ExdQualifiers = 22
	ExdQualifiersComparedToVirtualPartner ExdQualifiers = 23
	ExdQualifiersMaximum24H ExdQualifiers = 24
	ExdQualifiersMinimum24H ExdQualifiers = 25
	ExdQualifiersMinimum ExdQualifiers = 26
	ExdQualifiersFirst ExdQualifiers = 27
	ExdQualifiersSecond ExdQualifiers = 28
	ExdQualifiersThird ExdQualifiers = 29
	ExdQualifiersShifter ExdQualifiers = 30
	ExdQualifiersLastSport ExdQualifiers = 31
	ExdQualifiersMoving ExdQualifiers = 32
	ExdQualifiersStopped ExdQualifiers = 33
	ExdQualifiersEstimatedTotal ExdQualifiers = 34
	ExdQualifiersZone9 ExdQualifiers = 242
	ExdQualifiersZone8 ExdQualifiers = 243
	ExdQualifiersZone7 ExdQualifiers = 244
	ExdQualifiersZone6 ExdQualifiers = 245
	ExdQualifiersZone5 ExdQualifiers = 246
	ExdQualifiersZone4 ExdQualifiers = 247
	ExdQualifiersZone3 ExdQualifiers = 248
	ExdQualifiersZone2 ExdQualifiers = 249
	ExdQualifiersZone1 ExdQualifiers = 250
	ExdQualifiersInvalid ExdQualifiers = 0xFF
)

// Fitnessequipmentstate type
type FitnessEquipmentState byte

const (
	FitnessEquipmentStateReady FitnessEquipmentState = 0
	FitnessEquipmentStateInUse FitnessEquipmentState = 1
	FitnessEquipmentStatePaused FitnessEquipmentState = 2
	FitnessEquipmentStateUnknown FitnessEquipmentState = 3 // lost connection to fitness equipment
	FitnessEquipmentStateInvalid FitnessEquipmentState = 0xFF
)

// Hrvstatus type
type HrvStatus byte

const (
	HrvStatusNone HrvStatus = 0
	HrvStatusPoor HrvStatus = 1
	HrvStatusLow HrvStatus = 2
	HrvStatusUnbalanced HrvStatus = 3
	HrvStatusBalanced HrvStatus = 4
	HrvStatusInvalid HrvStatus = 0xFF
)

// Lengthtype type
type LengthType byte

const (
	LengthTypeIdle LengthType = 0 // Rest period. Length with no strokes
	LengthTypeActive LengthType = 1 // Length with strokes.
	LengthTypeInvalid LengthType = 0xFF
)

// Localdevicetype type
type LocalDeviceType uint8

const (
	LocalDeviceTypeGps LocalDeviceType = 0  // Onboard gps receiver
	LocalDeviceTypeGlonass LocalDeviceType = 1  // Onboard glonass receiver
	LocalDeviceTypeGpsGlonass LocalDeviceType = 2  // Onboard gps glonass receiver
	LocalDeviceTypeAccelerometer LocalDeviceType = 3  // Onboard sensor
	LocalDeviceTypeBarometer LocalDeviceType = 4  // Onboard sensor
	LocalDeviceTypeTemperature LocalDeviceType = 5  // Onboard sensor
	LocalDeviceTypeWhr LocalDeviceType = 10 // Onboard wrist HR sensor
	LocalDeviceTypeSensorHub LocalDeviceType = 12 // Onboard software package
	LocalDeviceTypeInvalid LocalDeviceType = 0xFF
)

// Maxmetcategory type
type MaxMetCategory byte

const (
	MaxMetCategoryGeneric MaxMetCategory = 0
	MaxMetCategoryCycling MaxMetCategory = 1
	MaxMetCategoryInvalid MaxMetCategory = 0xFF
)

// Messageindex type
type MessageIndex uint16

const (
	MessageIndexSelected MessageIndex = 0x8000 // message is selected if set
	MessageIndexReserved MessageIndex = 0x7000 // reserved (default 0)
	MessageIndexMask MessageIndex = 0x0FFF // index
	MessageIndexInvalid MessageIndex = 0xFFFF
)

// Napperiodfeedback type
type NapPeriodFeedback byte

const (
	NapPeriodFeedbackNone NapPeriodFeedback = 0
	NapPeriodFeedbackMultipleNapsDuringDay NapPeriodFeedback = 1
	NapPeriodFeedbackJetlagIdealTimingIdealDuration NapPeriodFeedback = 2
	NapPeriodFeedbackJetlagIdealTimingLongDuration NapPeriodFeedback = 3
	NapPeriodFeedbackJetlagLateTimingIdealDuration NapPeriodFeedback = 4
	NapPeriodFeedbackJetlagLateTimingLongDuration NapPeriodFeedback = 5
	NapPeriodFeedbackIdealTimingIdealDurationLowNeed NapPeriodFeedback = 6
	NapPeriodFeedbackIdealTimingIdealDurationHighNeed NapPeriodFeedback = 7
	NapPeriodFeedbackIdealTimingLongDurationLowNeed NapPeriodFeedback = 8
	NapPeriodFeedbackIdealTimingLongDurationHighNeed NapPeriodFeedback = 9
	NapPeriodFeedbackLateTimingIdealDurationLowNeed NapPeriodFeedback = 10
	NapPeriodFeedbackLateTimingIdealDurationHighNeed NapPeriodFeedback = 11
	NapPeriodFeedbackLateTimingLongDurationLowNeed NapPeriodFeedback = 12
	NapPeriodFeedbackLateTimingLongDurationHighNeed NapPeriodFeedback = 13
	NapPeriodFeedbackIdealDurationLowNeed NapPeriodFeedback = 14
	NapPeriodFeedbackIdealDurationHighNeed NapPeriodFeedback = 15
	NapPeriodFeedbackLongDurationLowNeed NapPeriodFeedback = 16
	NapPeriodFeedbackLongDurationHighNeed NapPeriodFeedback = 17
	NapPeriodFeedbackInvalid NapPeriodFeedback = 0xFF
)

// Napsource type
type NapSource byte

const (
	NapSourceAutomatic NapSource = 0
	NapSourceManualDevice NapSource = 1
	NapSourceManualGc NapSource = 2
	NapSourceInvalid NapSource = 0xFF
)

// Noflytimemode type
type NoFlyTimeMode byte

const (
	NoFlyTimeModeStandard NoFlyTimeMode = 0 // Standard Diver Alert Network no-fly guidance
	NoFlyTimeModeFlat24Hours NoFlyTimeMode = 1 // Flat 24 hour no-fly guidance
	NoFlyTimeModeInvalid NoFlyTimeMode = 0xFF
)

// Radarthreatleveltype type
type RadarThreatLevelType byte

const (
	RadarThreatLevelTypeThreatUnknown RadarThreatLevelType = 0
	RadarThreatLevelTypeThreatNone RadarThreatLevelType = 1
	RadarThreatLevelTypeThreatApproaching RadarThreatLevelType = 2
	RadarThreatLevelTypeThreatApproachingFast RadarThreatLevelType = 3
	RadarThreatLevelTypeInvalid RadarThreatLevelType = 0xFF
)

// Riderpositiontype type
type RiderPositionType byte

const (
	RiderPositionTypeSeated RiderPositionType = 0
	RiderPositionTypeStanding RiderPositionType = 1
	RiderPositionTypeTransitionToSeated RiderPositionType = 2
	RiderPositionTypeTransitionToStanding RiderPositionType = 3
	RiderPositionTypeInvalid RiderPositionType = 0xFF
)

// Sensortype type
type SensorType byte

const (
	SensorTypeAccelerometer SensorType = 0
	SensorTypeGyroscope SensorType = 1
	SensorTypeCompass SensorType = 2 // Magnetometer
	SensorTypeBarometer SensorType = 3
	SensorTypeInvalid SensorType = 0xFF
)

// Settype type
type SetType uint8

const (
	SetTypeRest SetType = 0
	SetTypeActive SetType = 1
	SetTypeInvalid SetType = 0xFF
)

// Spo2Measurementtype type
type Spo2MeasurementType byte

const (
	Spo2MeasurementTypeOffWrist Spo2MeasurementType = 0
	Spo2MeasurementTypeSpotCheck Spo2MeasurementType = 1
	Spo2MeasurementTypeContinuousCheck Spo2MeasurementType = 2
	Spo2MeasurementTypePeriodic Spo2MeasurementType = 3
	Spo2MeasurementTypeInvalid Spo2MeasurementType = 0xFF
)

// Stroketype type
type StrokeType byte

const (
	StrokeTypeNoEvent StrokeType = 0
	StrokeTypeOther StrokeType = 1 // stroke was detected but cannot be identified
	StrokeTypeServe StrokeType = 2
	StrokeTypeForehand StrokeType = 3
	StrokeTypeBackhand StrokeType = 4
	StrokeTypeSmash StrokeType = 5
	StrokeTypeInvalid StrokeType = 0xFF
)

// Tapsensitivity type
type TapSensitivity byte

const (
	TapSensitivityHigh TapSensitivity = 0
	TapSensitivityMedium TapSensitivity = 1
	TapSensitivityLow TapSensitivity = 2
	TapSensitivityInvalid TapSensitivity = 0xFF
)

// Timeintoday type
type TimeIntoDay uint32

const (
	TimeIntoDayInvalid TimeIntoDay = 0xFFFFFFFF
)

// Timezone type
type TimeZone byte

const (
	TimeZoneAlmaty TimeZone = 0
	TimeZoneBangkok TimeZone = 1
	TimeZoneBombay TimeZone = 2
	TimeZoneBrasilia TimeZone = 3
	TimeZoneCairo TimeZone = 4
	TimeZoneCapeVerdeIs TimeZone = 5
	TimeZoneDarwin TimeZone = 6
	TimeZoneEniwetok TimeZone = 7
	TimeZoneFiji TimeZone = 8
	TimeZoneHongKong TimeZone = 9
	TimeZoneIslamabad TimeZone = 10
	TimeZoneKabul TimeZone = 11
	TimeZoneMagadan TimeZone = 12
	TimeZoneMidAtlantic TimeZone = 13
	TimeZoneMoscow TimeZone = 14
	TimeZoneMuscat TimeZone = 15
	TimeZoneNewfoundland TimeZone = 16
	TimeZoneSamoa TimeZone = 17
	TimeZoneSydney TimeZone = 18
	TimeZoneTehran TimeZone = 19
	TimeZoneTokyo TimeZone = 20
	TimeZoneUsAlaska TimeZone = 21
	TimeZoneUsAtlantic TimeZone = 22
	TimeZoneUsCentral TimeZone = 23
	TimeZoneUsEastern TimeZone = 24
	TimeZoneUsHawaii TimeZone = 25
	TimeZoneUsMountain TimeZone = 26
	TimeZoneUsPacific TimeZone = 27
	TimeZoneOther TimeZone = 28
	TimeZoneAuckland TimeZone = 29
	TimeZoneKathmandu TimeZone = 30
	TimeZoneEuropeWesternWet TimeZone = 31
	TimeZoneEuropeCentralCet TimeZone = 32
	TimeZoneEuropeEasternEet TimeZone = 33
	TimeZoneJakarta TimeZone = 34
	TimeZonePerth TimeZone = 35
	TimeZoneAdelaide TimeZone = 36
	TimeZoneBrisbane TimeZone = 37
	TimeZoneTasmania TimeZone = 38
	TimeZoneIceland TimeZone = 39
	TimeZoneAmsterdam TimeZone = 40
	TimeZoneAthens TimeZone = 41
	TimeZoneBarcelona TimeZone = 42
	TimeZoneBerlin TimeZone = 43
	TimeZoneBrussels TimeZone = 44
	TimeZoneBudapest TimeZone = 45
	TimeZoneCopenhagen TimeZone = 46
	TimeZoneDublin TimeZone = 47
	TimeZoneHelsinki TimeZone = 48
	TimeZoneLisbon TimeZone = 49
	TimeZoneLondon TimeZone = 50
	TimeZoneMadrid TimeZone = 51
	TimeZoneMunich TimeZone = 52
	TimeZoneOslo TimeZone = 53
	TimeZoneParis TimeZone = 54
	TimeZonePrague TimeZone = 55
	TimeZoneReykjavik TimeZone = 56
	TimeZoneRome TimeZone = 57
	TimeZoneStockholm TimeZone = 58
	TimeZoneVienna TimeZone = 59
	TimeZoneWarsaw TimeZone = 60
	TimeZoneZurich TimeZone = 61
	TimeZoneQuebec TimeZone = 62
	TimeZoneOntario TimeZone = 63
	TimeZoneManitoba TimeZone = 64
	TimeZoneSaskatchewan TimeZone = 65
	TimeZoneAlberta TimeZone = 66
	TimeZoneBritishColumbia TimeZone = 67
	TimeZoneBoise TimeZone = 68
	TimeZoneBoston TimeZone = 69
	TimeZoneChicago TimeZone = 70
	TimeZoneDallas TimeZone = 71
	TimeZoneDenver TimeZone = 72
	TimeZoneKansasCity TimeZone = 73
	TimeZoneLasVegas TimeZone = 74
	TimeZoneLosAngeles TimeZone = 75
	TimeZoneMiami TimeZone = 76
	TimeZoneMinneapolis TimeZone = 77
	TimeZoneNewYork TimeZone = 78
	TimeZoneNewOrleans TimeZone = 79
	TimeZonePhoenix TimeZone = 80
	TimeZoneSantaFe TimeZone = 81
	TimeZoneSeattle TimeZone = 82
	TimeZoneWashingtonDc TimeZone = 83
	TimeZoneUsArizona TimeZone = 84
	TimeZoneChita TimeZone = 85
	TimeZoneEkaterinburg TimeZone = 86
	TimeZoneIrkutsk TimeZone = 87
	TimeZoneKaliningrad TimeZone = 88
	TimeZoneKrasnoyarsk TimeZone = 89
	TimeZoneNovosibirsk TimeZone = 90
	TimeZonePetropavlovskKamchatskiy TimeZone = 91
	TimeZoneSamara TimeZone = 92
	TimeZoneVladivostok TimeZone = 93
	TimeZoneMexicoCentral TimeZone = 94
	TimeZoneMexicoMountain TimeZone = 95
	TimeZoneMexicoPacific TimeZone = 96
	TimeZoneCapeTown TimeZone = 97
	TimeZoneWinkhoek TimeZone = 98
	TimeZoneLagos TimeZone = 99
	TimeZoneRiyahd TimeZone = 100
	TimeZoneVenezuela TimeZone = 101
	TimeZoneAustraliaLh TimeZone = 102
	TimeZoneSantiago TimeZone = 103
	TimeZoneManual TimeZone = 253
	TimeZoneAutomatic TimeZone = 254
	TimeZoneInvalid TimeZone = 0xFF
)

// Timertrigger type
type TimerTrigger byte

const (
	TimerTriggerManual TimerTrigger = 0
	TimerTriggerAuto TimerTrigger = 1
	TimerTriggerFitnessEquipment TimerTrigger = 2
	TimerTriggerInvalid TimerTrigger = 0xFF
)

// Tone type
type Tone byte

const (
	ToneOff Tone = 0
	ToneTone Tone = 1
	ToneVibrate Tone = 2
	ToneToneAndVibrate Tone = 3
	ToneInvalid Tone = 0xFF
)

// Turntype type
type TurnType byte

const (
	TurnTypeArrivingIdx TurnType = 0
	TurnTypeArrivingLeftIdx TurnType = 1
	TurnTypeArrivingRightIdx TurnType = 2
	TurnTypeArrivingViaIdx TurnType = 3
	TurnTypeArrivingViaLeftIdx TurnType = 4
	TurnTypeArrivingViaRightIdx TurnType = 5
	TurnTypeBearKeepLeftIdx TurnType = 6
	TurnTypeBearKeepRightIdx TurnType = 7
	TurnTypeContinueIdx TurnType = 8
	TurnTypeExitLeftIdx TurnType = 9
	TurnTypeExitRightIdx TurnType = 10
	TurnTypeFerryIdx TurnType = 11
	TurnTypeRoundabout45Idx TurnType = 12
	TurnTypeRoundabout90Idx TurnType = 13
	TurnTypeRoundabout135Idx TurnType = 14
	TurnTypeRoundabout180Idx TurnType = 15
	TurnTypeRoundabout225Idx TurnType = 16
	TurnTypeRoundabout270Idx TurnType = 17
	TurnTypeRoundabout315Idx TurnType = 18
	TurnTypeRoundabout360Idx TurnType = 19
	TurnTypeRoundaboutNeg45Idx TurnType = 20
	TurnTypeRoundaboutNeg90Idx TurnType = 21
	TurnTypeRoundaboutNeg135Idx TurnType = 22
	TurnTypeRoundaboutNeg180Idx TurnType = 23
	TurnTypeRoundaboutNeg225Idx TurnType = 24
	TurnTypeRoundaboutNeg270Idx TurnType = 25
	TurnTypeRoundaboutNeg315Idx TurnType = 26
	TurnTypeRoundaboutNeg360Idx TurnType = 27
	TurnTypeRoundaboutGenericIdx TurnType = 28
	TurnTypeRoundaboutNegGenericIdx TurnType = 29
	TurnTypeSharpTurnLeftIdx TurnType = 30
	TurnTypeSharpTurnRightIdx TurnType = 31
	TurnTypeTurnLeftIdx TurnType = 32
	TurnTypeTurnRightIdx TurnType = 33
	TurnTypeUturnLeftIdx TurnType = 34
	TurnTypeUturnRightIdx TurnType = 35
	TurnTypeIconInvIdx TurnType = 36
	TurnTypeIconIdxCnt TurnType = 37
	TurnTypeInvalid TurnType = 0xFF
)

// Userlocalid type
type UserLocalId uint16

const (
	UserLocalIdLocalMin UserLocalId = 0x0000
	UserLocalIdLocalMax UserLocalId = 0x000F
	UserLocalIdStationaryMin UserLocalId = 0x0010
	UserLocalIdStationaryMax UserLocalId = 0x00FF
	UserLocalIdPortableMin UserLocalId = 0x0100
	UserLocalIdPortableMax UserLocalId = 0xFFFE
	UserLocalIdInvalid UserLocalId = 0xFFFF
)

// Watertype type
type WaterType byte

const (
	WaterTypeFresh WaterType = 0
	WaterTypeSalt WaterType = 1
	WaterTypeEn13319 WaterType = 2
	WaterTypeCustom WaterType = 3
	WaterTypeInvalid WaterType = 0xFF
)

// Weatherreport type
type WeatherReport byte

const (
	WeatherReportCurrent WeatherReport = 0
	WeatherReportHourlyForecast WeatherReport = 1
	WeatherReportDailyForecast WeatherReport = 2
	WeatherReportInvalid WeatherReport = 0xFF
)

// Weatherseveretype type
type WeatherSevereType byte

const (
	WeatherSevereTypeUnspecified WeatherSevereType = 0
	WeatherSevereTypeTornado WeatherSevereType = 1
	WeatherSevereTypeTsunami WeatherSevereType = 2
	WeatherSevereTypeHurricane WeatherSevereType = 3
	WeatherSevereTypeExtremeWind WeatherSevereType = 4
	WeatherSevereTypeTyphoon WeatherSevereType = 5
	WeatherSevereTypeInlandHurricane WeatherSevereType = 6
	WeatherSevereTypeHurricaneForceWind WeatherSevereType = 7
	WeatherSevereTypeWaterspout WeatherSevereType = 8
	WeatherSevereTypeSevereThunderstorm WeatherSevereType = 9
	WeatherSevereTypeWreckhouseWinds WeatherSevereType = 10
	WeatherSevereTypeLesSuetesWind WeatherSevereType = 11
	WeatherSevereTypeAvalanche WeatherSevereType = 12
	WeatherSevereTypeFlashFlood WeatherSevereType = 13
	WeatherSevereTypeTropicalStorm WeatherSevereType = 14
	WeatherSevereTypeInlandTropicalStorm WeatherSevereType = 15
	WeatherSevereTypeBlizzard WeatherSevereType = 16
	WeatherSevereTypeIceStorm WeatherSevereType = 17
	WeatherSevereTypeFreezingRain WeatherSevereType = 18
	WeatherSevereTypeDebrisFlow WeatherSevereType = 19
	WeatherSevereTypeFlashFreeze WeatherSevereType = 20
	WeatherSevereTypeDustStorm WeatherSevereType = 21
	WeatherSevereTypeHighWind WeatherSevereType = 22
	WeatherSevereTypeWinterStorm WeatherSevereType = 23
	WeatherSevereTypeHeavyFreezingSpray WeatherSevereType = 24
	WeatherSevereTypeExtremeCold WeatherSevereType = 25
	WeatherSevereTypeWindChill WeatherSevereType = 26
	WeatherSevereTypeColdWave WeatherSevereType = 27
	WeatherSevereTypeHeavySnowAlert WeatherSevereType = 28
	WeatherSevereTypeLakeEffectBlowingSnow WeatherSevereType = 29
	WeatherSevereTypeSnowSquall WeatherSevereType = 30
	WeatherSevereTypeLakeEffectSnow WeatherSevereType = 31
	WeatherSevereTypeWinterWeather WeatherSevereType = 32
	WeatherSevereTypeSleet WeatherSevereType = 33
	WeatherSevereTypeSnowfall WeatherSevereType = 34
	WeatherSevereTypeSnowAndBlowingSnow WeatherSevereType = 35
	WeatherSevereTypeBlowingSnow WeatherSevereType = 36
	WeatherSevereTypeSnowAlert WeatherSevereType = 37
	WeatherSevereTypeArcticOutflow WeatherSevereType = 38
	WeatherSevereTypeFreezingDrizzle WeatherSevereType = 39
	WeatherSevereTypeStorm WeatherSevereType = 40
	WeatherSevereTypeStormSurge WeatherSevereType = 41
	WeatherSevereTypeRainfall WeatherSevereType = 42
	WeatherSevereTypeArealFlood WeatherSevereType = 43
	WeatherSevereTypeCoastalFlood WeatherSevereType = 44
	WeatherSevereTypeLakeshoreFlood WeatherSevereType = 45
	WeatherSevereTypeExcessiveHeat WeatherSevereType = 46
	WeatherSevereTypeHeat WeatherSevereType = 47
	WeatherSevereTypeWeather WeatherSevereType = 48
	WeatherSevereTypeHighHeatAndHumidity WeatherSevereType = 49
	WeatherSevereTypeHumidexAndHealth WeatherSevereType = 50
	WeatherSevereTypeHumidex WeatherSevereType = 51
	WeatherSevereTypeGale WeatherSevereType = 52
	WeatherSevereTypeFreezingSpray WeatherSevereType = 53
	WeatherSevereTypeSpecialMarine WeatherSevereType = 54
	WeatherSevereTypeSquall WeatherSevereType = 55
	WeatherSevereTypeStrongWind WeatherSevereType = 56
	WeatherSevereTypeLakeWind WeatherSevereType = 57
	WeatherSevereTypeMarineWeather WeatherSevereType = 58
	WeatherSevereTypeWind WeatherSevereType = 59
	WeatherSevereTypeSmallCraftHazardousSeas WeatherSevereType = 60
	WeatherSevereTypeHazardousSeas WeatherSevereType = 61
	WeatherSevereTypeSmallCraft WeatherSevereType = 62
	WeatherSevereTypeSmallCraftWinds WeatherSevereType = 63
	WeatherSevereTypeSmallCraftRoughBar WeatherSevereType = 64
	WeatherSevereTypeHighWaterLevel WeatherSevereType = 65
	WeatherSevereTypeAshfall WeatherSevereType = 66
	WeatherSevereTypeFreezingFog WeatherSevereType = 67
	WeatherSevereTypeDenseFog WeatherSevereType = 68
	WeatherSevereTypeDenseSmoke WeatherSevereType = 69
	WeatherSevereTypeBlowingDust WeatherSevereType = 70
	WeatherSevereTypeHardFreeze WeatherSevereType = 71
	WeatherSevereTypeFreeze WeatherSevereType = 72
	WeatherSevereTypeFrost WeatherSevereType = 73
	WeatherSevereTypeFireWeather WeatherSevereType = 74
	WeatherSevereTypeFlood WeatherSevereType = 75
	WeatherSevereTypeRipTide WeatherSevereType = 76
	WeatherSevereTypeHighSurf WeatherSevereType = 77
	WeatherSevereTypeSmog WeatherSevereType = 78
	WeatherSevereTypeAirQuality WeatherSevereType = 79
	WeatherSevereTypeBriskWind WeatherSevereType = 80
	WeatherSevereTypeAirStagnation WeatherSevereType = 81
	WeatherSevereTypeLowWater WeatherSevereType = 82
	WeatherSevereTypeHydrological WeatherSevereType = 83
	WeatherSevereTypeSpecialWeather WeatherSevereType = 84
	WeatherSevereTypeInvalid WeatherSevereType = 0xFF
)

// Weatherseverity type
type WeatherSeverity byte

const (
	WeatherSeverityUnknown WeatherSeverity = 0
	WeatherSeverityWarning WeatherSeverity = 1
	WeatherSeverityWatch WeatherSeverity = 2
	WeatherSeverityAdvisory WeatherSeverity = 3
	WeatherSeverityStatement WeatherSeverity = 4
	WeatherSeverityInvalid WeatherSeverity = 0xFF
)

// Weatherstatus type
type WeatherStatus byte

const (
	WeatherStatusClear WeatherStatus = 0
	WeatherStatusPartlyCloudy WeatherStatus = 1
	WeatherStatusMostlyCloudy WeatherStatus = 2
	WeatherStatusRain WeatherStatus = 3
	WeatherStatusSnow WeatherStatus = 4
	WeatherStatusWindy WeatherStatus = 5
	WeatherStatusThunderstorms WeatherStatus = 6
	WeatherStatusWintryMix WeatherStatus = 7
	WeatherStatusFog WeatherStatus = 8
	WeatherStatusHazy WeatherStatus = 11
	WeatherStatusHail WeatherStatus = 12
	WeatherStatusScatteredShowers WeatherStatus = 13
	WeatherStatusScatteredThunderstorms WeatherStatus = 14
	WeatherStatusUnknownPrecipitation WeatherStatus = 15
	WeatherStatusLightRain WeatherStatus = 16
	WeatherStatusHeavyRain WeatherStatus = 17
	WeatherStatusLightSnow WeatherStatus = 18
	WeatherStatusHeavySnow WeatherStatus = 19
	WeatherStatusLightRainSnow WeatherStatus = 20
	WeatherStatusHeavyRainSnow WeatherStatus = 21
	WeatherStatusCloudy WeatherStatus = 22
	WeatherStatusInvalid WeatherStatus = 0xFF
)

// Weight type
type Weight uint16

const (
	WeightCalculating Weight = 0xFFFE
	WeightInvalid Weight = 0xFFFF
)

// Workouthr type
type WorkoutHr uint32

const (
	WorkoutHrBpmOffset WorkoutHr = 100
	WorkoutHrInvalid WorkoutHr = 0xFFFFFFFF
)

// Workoutpower type
type WorkoutPower uint32

const (
	WorkoutPowerWattsOffset WorkoutPower = 1000
	WorkoutPowerInvalid WorkoutPower = 0xFFFFFFFF
)
