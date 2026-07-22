package fit

// File type constants
type File uint8

const (
	FileDevice           File = 1
	FileSettings         File = 2
	FileSport            File = 3
	FileActivity         File = 4
	FileWorkout          File = 5
	FileCourse           File = 6
	FileSchedules        File = 7
	FileWeight           File = 9
	FileTotals           File = 10
	FileGoals            File = 11
	FileBloodPressure    File = 14
	FileMonitoringA      File = 15
	FileActivitySummary  File = 20
	FileMonitoringDaily  File = 28
	FileMonitoringB      File = 32
	FileSegment          File = 34
	FileSegmentList      File = 35
	FileExdConfiguration File = 40
	FileMfgRangeMin      File = 0xF7
	FileMfgRangeMax      File = 0xFE
	FileInvalid          File = 0xFF
)

// FileNames maps file types to their names
var FileNames = map[File]string{
	FileDevice:           "device",
	FileSettings:         "settings",
	FileSport:            "sport",
	FileActivity:         "activity",
	FileWorkout:          "workout",
	FileCourse:           "course",
	FileSchedules:        "schedules",
	FileWeight:           "weight",
	FileTotals:           "totals",
	FileGoals:            "goals",
	FileBloodPressure:    "blood_pressure",
	FileMonitoringA:      "monitoring_a",
	FileActivitySummary:  "activity_summary",
	FileMonitoringDaily:  "monitoring_daily",
	FileMonitoringB:      "monitoring_b",
	FileSegment:          "segment",
	FileSegmentList:      "segment_list",
	FileExdConfiguration: "exd_configuration",
}

// Manufacturer type constants
type Manufacturer uint16

const (
	ManufacturerGarmin                 Manufacturer = 1
	ManufacturerGarminFr405Antfs       Manufacturer = 2
	ManufacturerZephyr                 Manufacturer = 3
	ManufacturerDayton                 Manufacturer = 4
	ManufacturerIdt                    Manufacturer = 5
	ManufacturerSrm                    Manufacturer = 6
	ManufacturerQuarq                  Manufacturer = 7
	ManufacturerIbike                  Manufacturer = 8
	ManufacturerSaris                  Manufacturer = 9
	ManufacturerSparkHk                Manufacturer = 10
	ManufacturerTanita                 Manufacturer = 11
	ManufacturerEchowell               Manufacturer = 12
	ManufacturerDynastreamOem          Manufacturer = 13
	ManufacturerNautilus               Manufacturer = 14
	ManufacturerDynastrem              Manufacturer = 15
	ManufacturerTimex                  Manufacturer = 16
	ManufacturerMetrigear              Manufacturer = 17
	ManufacturerXelic                  Manufacturer = 18
	ManufacturerBeurer                 Manufacturer = 19
	ManufacturerCardioSport            Manufacturer = 20
	ManufacturerAAndD                  Manufacturer = 21
	ManufacturerHmm                    Manufacturer = 22
	ManufacturerSuunto                 Manufacturer = 23
	ManufacturerThitaElektronik        Manufacturer = 24
	ManufacturerGpulse                 Manufacturer = 25
	ManufacturerCleanMobile            Manufacturer = 26
	ManufacturerPedalBrain             Manufacturer = 27
	ManufacturerPeaksware              Manufacturer = 28
	ManufacturerSaxonar                Manufacturer = 29
	ManufacturerLemondFitness          Manufacturer = 30
	ManufacturerDexcom                 Manufacturer = 31
	ManufacturerWahooFitness           Manufacturer = 32
	ManufacturerOctaneFitness          Manufacturer = 33
	ManufacturerArchinoetics           Manufacturer = 34
	ManufacturerTheHurtBox             Manufacturer = 35
	ManufacturerCitizenSystems         Manufacturer = 36
	ManufacturerMagellan               Manufacturer = 37
	ManufacturerOsynce                 Manufacturer = 38
	ManufacturerHolux                  Manufacturer = 39
	ManufacturerConcept2               Manufacturer = 40
	ManufacturerShimano                Manufacturer = 41
	ManufacturerOneGiantLeap           Manufacturer = 42
	ManufacturerAceSensor              Manufacturer = 43
	ManufacturerBrimBrothers           Manufacturer = 44
	ManufacturerXplova                 Manufacturer = 45
	ManufacturerPerceptionDigital      Manufacturer = 46
	ManufacturerBf1systems             Manufacturer = 47
	ManufacturerPioneer                Manufacturer = 48
	ManufacturerSpantec                Manufacturer = 49
	ManufacturerMetalogics             Manufacturer = 50
	Manufacturer4iiiis                 Manufacturer = 51
	ManufacturerSeikoEpson             Manufacturer = 52
	ManufacturerSeikoEpsonOem          Manufacturer = 53
	ManufacturerIforPowell             Manufacturer = 54
	ManufacturerMaxwellGuider          Manufacturer = 55
	ManufacturerStarTrac               Manufacturer = 56
	ManufacturerBreakaway              Manufacturer = 57
	ManufacturerAlatechTechnologyLtd   Manufacturer = 58
	ManufacturerMioTechnologyEurope    Manufacturer = 59
	ManufacturerRotor                  Manufacturer = 60
	ManufacturerGeonaute               Manufacturer = 61
	ManufacturerIdBike                 Manufacturer = 62
	ManufacturerSpecialized            Manufacturer = 63
	ManufacturerWtek                   Manufacturer = 64
	ManufacturerPhysicalEnterprises    Manufacturer = 65
	ManufacturerNorthPoleEngineering   Manufacturer = 66
	ManufacturerBkool                  Manufacturer = 67
	ManufacturerCateye                 Manufacturer = 68
	ManufacturerStagesCycling          Manufacturer = 69
	ManufacturerSigmasport             Manufacturer = 70
	ManufacturerTomtom                 Manufacturer = 71
	ManufacturerPeripedal              Manufacturer = 72
	ManufacturerWattbike               Manufacturer = 73
	ManufacturerMoxy                   Manufacturer = 76
	ManufacturerCiclosport             Manufacturer = 77
	ManufacturerPowerbahn              Manufacturer = 78
	ManufacturerAcornProjectsAps       Manufacturer = 79
	ManufacturerLifebeam               Manufacturer = 80
	ManufacturerBontrager              Manufacturer = 81
	ManufacturerWellgo                 Manufacturer = 82
	ManufacturerScosche                Manufacturer = 83
	ManufacturerMagura                 Manufacturer = 84
	ManufacturerWoodway                Manufacturer = 85
	ManufacturerElite                  Manufacturer = 86
	ManufacturerNielsenKellerman       Manufacturer = 87
	ManufacturerDkCity                 Manufacturer = 88
	ManufacturerTacx                   Manufacturer = 89
	ManufacturerDirectionTechnology    Manufacturer = 90
	ManufacturerMagtonic               Manufacturer = 91
	Manufacturer1partcarbon            Manufacturer = 92
	ManufacturerInsideRideTechnologies Manufacturer = 93
	ManufacturerSoundOfMotion          Manufacturer = 94
	ManufacturerStryd                  Manufacturer = 95
	ManufacturerIcg                    Manufacturer = 96
	ManufacturerMiPulse                Manufacturer = 97
	ManufacturerBsxAthletics           Manufacturer = 98
	ManufacturerLook                   Manufacturer = 99
	ManufacturerCampagnoloSrl          Manufacturer = 100
	ManufacturerBodyBikeSmart          Manufacturer = 101
	ManufacturerPraxisworks            Manufacturer = 102
	ManufacturerLimitsTechnology       Manufacturer = 103
	ManufacturerTopactionTechnology    Manufacturer = 104
	ManufacturerCosinuss               Manufacturer = 105
	ManufacturerFitcare                Manufacturer = 106
	ManufacturerMagene                 Manufacturer = 107
	ManufacturerGiantManufacturingCo   Manufacturer = 108
	ManufacturerTigrasport             Manufacturer = 109
	ManufacturerSalutron               Manufacturer = 110
	ManufacturerTechnogym              Manufacturer = 111
	ManufacturerBrytonSensors          Manufacturer = 112
	ManufacturerLatitudeLimited        Manufacturer = 113
	ManufacturerSoaringTechnology      Manufacturer = 114
	ManufacturerIgpsport               Manufacturer = 115
	ManufacturerThinkrider             Manufacturer = 116
	ManufacturerGopherSport            Manufacturer = 117
	ManufacturerWaterRower             Manufacturer = 118
	ManufacturerOrangetheory           Manufacturer = 119
	ManufacturerInpeak                 Manufacturer = 120
	ManufacturerKinetic                Manufacturer = 121
	ManufacturerJohnsonHealthTech      Manufacturer = 122
	ManufacturerPolarElectro           Manufacturer = 123
	ManufacturerSeesense               Manufacturer = 124
	ManufacturerNciTechnology          Manufacturer = 125
	ManufacturerIqsquare               Manufacturer = 126
	ManufacturerLeomo                  Manufacturer = 127
	ManufacturerIfitCom                Manufacturer = 128
	ManufacturerCorosByte              Manufacturer = 129
	ManufacturerVersaDesign            Manufacturer = 130
	ManufacturerChileaf                Manufacturer = 131
	ManufacturerCycplus                Manufacturer = 132
	ManufacturerGravaaByte             Manufacturer = 133
	ManufacturerSigeyi                 Manufacturer = 134
	ManufacturerCoospo                 Manufacturer = 135
	ManufacturerGeoid                  Manufacturer = 136
	ManufacturerBosch                  Manufacturer = 137
	ManufacturerKyto                   Manufacturer = 138
	ManufacturerKineticSports          Manufacturer = 139
	ManufacturerDecathlon              Manufacturer = 140
	ManufacturerTqSystems              Manufacturer = 141
	ManufacturerTagHeuer               Manufacturer = 142
	ManufacturerKeiserFitness          Manufacturer = 143
	ManufacturerZwiftInc               Manufacturer = 144
	ManufacturerPorscheEp              Manufacturer = 145
	ManufacturerBlackbird              Manufacturer = 146
	ManufacturerMeilan                 Manufacturer = 147
	ManufacturerEzon                   Manufacturer = 148
	ManufacturerLaisi                  Manufacturer = 149
	ManufacturerMyzone                 Manufacturer = 150
	ManufacturerFaveroElectronics      Manufacturer = 263
	ManufacturerDevelopment            Manufacturer = 255
	ManufacturerHealthandlife          Manufacturer = 257
	ManufacturerLezyne                 Manufacturer = 258
	ManufacturerScribeLabs             Manufacturer = 259
	ManufacturerZwift                  Manufacturer = 260
	ManufacturerWatteam                Manufacturer = 261
	ManufacturerRecon                  Manufacturer = 262
	ManufacturerCoros                  Manufacturer = 294
	ManufacturerInvalid                Manufacturer = 0xFFFF
)

// ManufacturerNames maps manufacturer IDs to their names
var ManufacturerNames = map[Manufacturer]string{
	ManufacturerGarmin:            "garmin",
	ManufacturerSuunto:            "suunto",
	ManufacturerWahooFitness:      "wahoo_fitness",
	ManufacturerPolarElectro:      "polar_electro",
	ManufacturerZwift:             "zwift",
	ManufacturerStagesCycling:     "stages_cycling",
	ManufacturerStryd:             "stryd",
	ManufacturerCoros:             "coros",
	ManufacturerTacx:              "tacx",
	ManufacturerFaveroElectronics: "favero_electronics",
	ManufacturerDevelopment:       "development",
}

// Sport type constants
type Sport uint8

const (
	SportGeneric               Sport = 0
	SportRunning               Sport = 1
	SportCycling               Sport = 2
	SportTransition            Sport = 3
	SportFitnessEquipment      Sport = 4
	SportSwimming              Sport = 5
	SportBasketball            Sport = 6
	SportSoccer                Sport = 7
	SportTennis                Sport = 8
	SportAmericanFootball      Sport = 9
	SportTraining              Sport = 10
	SportWalking               Sport = 11
	SportCrossCountrySkiing    Sport = 12
	SportAlpineSkiing          Sport = 13
	SportSnowboarding          Sport = 14
	SportRowing                Sport = 15
	SportMountaineering        Sport = 16
	SportHiking                Sport = 17
	SportMultisport            Sport = 18
	SportPaddling              Sport = 19
	SportFlying                Sport = 20
	SportEBiking               Sport = 21
	SportMotorcycling          Sport = 22
	SportBoating               Sport = 23
	SportDriving               Sport = 24
	SportGolf                  Sport = 25
	SportHangGliding           Sport = 26
	SportHorsebackRiding       Sport = 27
	SportHunting               Sport = 28
	SportFishing               Sport = 29
	SportInlineSkating         Sport = 30
	SportRockClimbing          Sport = 31
	SportSailing               Sport = 32
	SportIceSkating            Sport = 33
	SportSkyDiving             Sport = 34
	SportSnowshoeing           Sport = 35
	SportSnowmobiling          Sport = 36
	SportStandUpPaddleboarding Sport = 37
	SportSurfing               Sport = 38
	SportWakeboarding          Sport = 39
	SportWaterSkiing           Sport = 40
	SportKayaking              Sport = 41
	SportRafting               Sport = 42
	SportWindsurfing           Sport = 43
	SportKitesurfing           Sport = 44
	SportTactical              Sport = 45
	SportJumpmaster            Sport = 46
	SportBoxing                Sport = 47
	SportFloorClimbing         Sport = 48
	SportDiving                Sport = 53
	SportHiit                  Sport = 62
	SportRacket                Sport = 64
	SportWheelchairPushWalk    Sport = 65
	SportWheelchairPushRun     Sport = 66
	SportMeditation            Sport = 67
	SportWaterTubing           Sport = 76
	SportWakesurfing           Sport = 77
	SportAll                   Sport = 254
	SportInvalid               Sport = 255
)

// SportNames maps sport types to their names
var SportNames = map[Sport]string{
	SportGeneric:          "generic",
	SportRunning:          "running",
	SportCycling:          "cycling",
	SportTransition:       "transition",
	SportFitnessEquipment: "fitness_equipment",
	SportSwimming:         "swimming",
	SportBasketball:       "basketball",
	SportSoccer:           "soccer",
	SportTennis:           "tennis",
	SportTraining:         "training",
	SportWalking:          "walking",
	SportRowing:           "rowing",
	SportHiking:           "hiking",
	SportMultisport:       "multisport",
	SportGolf:             "golf",
	SportDiving:           "diving",
	SportHiit:             "hiit",
	SportMeditation:       "meditation",
	SportAll:              "all",
}

// SubSport type constants
type SubSport uint8

const (
	SubSportGeneric              SubSport = 0
	SubSportTreadmill            SubSport = 1
	SubSportStreet               SubSport = 2
	SubSportTrail                SubSport = 3
	SubSportTrack                SubSport = 4
	SubSportSpin                 SubSport = 5
	SubSportIndoorCycling        SubSport = 6
	SubSportRoad                 SubSport = 7
	SubSportMountain             SubSport = 8
	SubSportDownhill             SubSport = 9
	SubSportRecumbent            SubSport = 10
	SubSportCyclocross           SubSport = 11
	SubSportHandCycling          SubSport = 12
	SubSportTrackCycling         SubSport = 13
	SubSportIndoorRowing         SubSport = 14
	SubSportElliptical           SubSport = 15
	SubSportStairClimbing        SubSport = 16
	SubSportLapSwimming          SubSport = 17
	SubSportOpenWater            SubSport = 18
	SubSportFlexibilityTraining  SubSport = 19
	SubSportStrengthTraining     SubSport = 20
	SubSportWarmUp               SubSport = 21
	SubSportMatch                SubSport = 22
	SubSportExercise             SubSport = 23
	SubSportChallenge            SubSport = 24
	SubSportIndoorSkiing         SubSport = 25
	SubSportCardioTraining       SubSport = 26
	SubSportIndoorWalking        SubSport = 27
	SubSportEBikeFitness         SubSport = 28
	SubSportBMX                  SubSport = 29
	SubSportCasualWalking        SubSport = 30
	SubSportSpeedWalking         SubSport = 31
	SubSportBikeToRunTransition  SubSport = 32
	SubSportRunToBikeTransition  SubSport = 33
	SubSportSwimToBikeTransition SubSport = 34
	SubSportATV                  SubSport = 35
	SubSportMotocross            SubSport = 36
	SubSportBackcountry          SubSport = 37
	SubSportResort               SubSport = 38
	SubSportRCDrone              SubSport = 39
	SubSportWingsuit             SubSport = 40
	SubSportWhitewater           SubSport = 41
	SubSportSkateSkiing          SubSport = 42
	SubSportYoga                 SubSport = 43
	SubSportPilates              SubSport = 44
	SubSportIndoorRunning        SubSport = 45
	SubSportGravelCycling        SubSport = 46
	SubSportEBikeMountain        SubSport = 47
	SubSportCommuting            SubSport = 48
	SubSportMixedSurface         SubSport = 49
	SubSportNavigate             SubSport = 50
	SubSportTrackMe              SubSport = 51
	SubSportMap                  SubSport = 52
	SubSportSingleGasDiving      SubSport = 53
	SubSportMultiGasDiving       SubSport = 54
	SubSportGaugeDiving          SubSport = 55
	SubSportApneaDiving          SubSport = 56
	SubSportApneaHunting         SubSport = 57
	SubSportVirtualActivity      SubSport = 58
	SubSportObstacle             SubSport = 59
	SubSportBreathing            SubSport = 62
	SubSportSailRace             SubSport = 65
	SubSportUltra                SubSport = 67
	SubSportIndoorClimbing       SubSport = 68
	SubSportBouldering           SubSport = 69
	SubSportHIIT                 SubSport = 70
	SubSportAMRAP                SubSport = 73
	SubSportEMOM                 SubSport = 74
	SubSportTabata               SubSport = 75
	SubSportPickleball           SubSport = 84
	SubSportPadel                SubSport = 85
	SubSportIndoorWheelchairWalk SubSport = 86
	SubSportIndoorWheelchairRun  SubSport = 87
	SubSportIndoorHandCycling    SubSport = 88
	SubSportSquash               SubSport = 94
	SubSportBadminton            SubSport = 95
	SubSportRacquetball          SubSport = 96
	SubSportTableTennis          SubSport = 97
	SubSportFlyCanopy            SubSport = 110
	SubSportFlyParaglide         SubSport = 111
	SubSportFlyParamotor         SubSport = 112
	SubSportFlyPressurized       SubSport = 113
	SubSportFlyNavigate          SubSport = 114
	SubSportFlyTimer             SubSport = 115
	SubSportFlyAltimeter         SubSport = 116
	SubSportFlyWX                SubSport = 117
	SubSportFlyVFR               SubSport = 118
	SubSportFlyIFR               SubSport = 119
	SubSportAll                  SubSport = 254
	SubSportInvalid              SubSport = 255
)

// SubSportVirtual is an alias for backwards compatibility
const SubSportVirtual = SubSportVirtualActivity

// Event type constants
type Event uint8

const (
	EventTimer                 Event = 0
	EventWorkout               Event = 3
	EventWorkoutStep           Event = 4
	EventPowerDown             Event = 5
	EventPowerUp               Event = 6
	EventOffCourse             Event = 7
	EventSession               Event = 8
	EventLap                   Event = 9
	EventCoursePoint           Event = 10
	EventBattery               Event = 11
	EventVirtualPartnerPace    Event = 12
	EventHrHighAlert           Event = 13
	EventHrLowAlert            Event = 14
	EventSpeedHighAlert        Event = 15
	EventSpeedLowAlert         Event = 16
	EventCadHighAlert          Event = 17
	EventCadLowAlert           Event = 18
	EventPowerHighAlert        Event = 19
	EventPowerLowAlert         Event = 20
	EventRecoveryHr            Event = 21
	EventBatteryLow            Event = 22
	EventTimeDurationAlert     Event = 23
	EventDistanceDurationAlert Event = 24
	EventCalorieDurationAlert  Event = 25
	EventActivity              Event = 26
	EventFitnessEquipment      Event = 27
	EventLength                Event = 28
	EventUserMarker            Event = 32
	EventSportPoint            Event = 33
	EventCalibration           Event = 36
	EventFrontGearChange       Event = 42
	EventRearGearChange        Event = 43
	EventRiderPositionChange   Event = 44
	EventElevHighAlert         Event = 45
	EventElevLowAlert          Event = 46
	EventCommTimeout           Event = 47
	EventRadarThreatAlert      Event = 75
	EventInvalid               Event = 0xFF
)

// EventType constants
type EventType uint8

const (
	EventTypeStart                  EventType = 0
	EventTypeStop                   EventType = 1
	EventTypeConsecutiveDepreciated EventType = 2
	EventTypeMarker                 EventType = 3
	EventTypeStopAll                EventType = 4
	EventTypeBeginDepreciated       EventType = 5
	EventTypeEndDepreciated         EventType = 6
	EventTypeEndAllDepreciated      EventType = 7
	EventTypeStopDisable            EventType = 8
	EventTypeStopDisableAll         EventType = 9
	EventTypeInvalid                EventType = 0xFF
)

// Gender constants
type Gender uint8

const (
	GenderFemale  Gender = 0
	GenderMale    Gender = 1
	GenderInvalid Gender = 0xFF
)

// Language constants
type Language uint8

const (
	LanguageEnglish  Language = 0
	LanguageFrench   Language = 1
	LanguageItalian  Language = 2
	LanguageGerman   Language = 3
	LanguageSpanish  Language = 4
	LanguageRussian  Language = 18
	LanguageJapanese Language = 27
	LanguageKorean   Language = 28
	LanguageChinese  Language = 26
	LanguageCustom   Language = 254
	LanguageInvalid  Language = 0xFF
)

// DisplayMeasure constants
type DisplayMeasure uint8

const (
	DisplayMeasureMetric   DisplayMeasure = 0
	DisplayMeasureStatute  DisplayMeasure = 1
	DisplayMeasureNautical DisplayMeasure = 2
	DisplayMeasureInvalid  DisplayMeasure = 0xFF
)

// ActivityType constants
type ActivityType uint8

const (
	ActivityTypeGeneric          ActivityType = 0
	ActivityTypeRunning          ActivityType = 1
	ActivityTypeCycling          ActivityType = 2
	ActivityTypeTransition       ActivityType = 3
	ActivityTypeFitnessEquipment ActivityType = 4
	ActivityTypeSwimming         ActivityType = 5
	ActivityTypeWalking          ActivityType = 6
	ActivityTypeSedentary        ActivityType = 8
	ActivityTypeAll              ActivityType = 254
	ActivityTypeInvalid          ActivityType = 0xFF
)

// Intensity constants
type Intensity uint8

const (
	IntensityActive   Intensity = 0
	IntensityRest     Intensity = 1
	IntensityWarmup   Intensity = 2
	IntensityCooldown Intensity = 3
	IntensityRecovery Intensity = 4
	IntensityInterval Intensity = 5
	IntensityOther    Intensity = 6
	IntensityInvalid  Intensity = 0xFF
)

// SessionTrigger constants
type SessionTrigger uint8

const (
	SessionTriggerActivityEnd      SessionTrigger = 0
	SessionTriggerManual           SessionTrigger = 1
	SessionTriggerAutoMultiSport   SessionTrigger = 2
	SessionTriggerFitnessEquipment SessionTrigger = 3
	SessionTriggerInvalid          SessionTrigger = 0xFF
)

// LapTrigger constants
type LapTrigger uint8

const (
	LapTriggerManual           LapTrigger = 0
	LapTriggerTime             LapTrigger = 1
	LapTriggerDistance         LapTrigger = 2
	LapTriggerPositionStart    LapTrigger = 3
	LapTriggerPositionLap      LapTrigger = 4
	LapTriggerPositionWaypoint LapTrigger = 5
	LapTriggerPositionMarked   LapTrigger = 6
	LapTriggerSessionEnd       LapTrigger = 7
	LapTriggerFitnessEquipment LapTrigger = 8
	LapTriggerInvalid          LapTrigger = 0xFF
)

// SwimStroke constants
type SwimStroke uint8

const (
	SwimStrokeFreestyle    SwimStroke = 0
	SwimStrokeBackstroke   SwimStroke = 1
	SwimStrokeBreaststroke SwimStroke = 2
	SwimStrokeButterfly    SwimStroke = 3
	SwimStrokeDrill        SwimStroke = 4
	SwimStrokeMixed        SwimStroke = 5
	SwimStrokeIm           SwimStroke = 6
	SwimStrokeInvalid      SwimStroke = 0xFF
)

// LeftRightBalance constants
type LeftRightBalance uint8

const (
	LeftRightBalanceMask  LeftRightBalance = 0x7F
	LeftRightBalanceRight LeftRightBalance = 0x80
)

// DeviceType constants
type DeviceType uint8

const (
	DeviceTypeAntfs                   DeviceType = 1
	DeviceTypeBikePower               DeviceType = 11
	DeviceTypeEnvironmentSensorLegacy DeviceType = 12
	DeviceTypeMultiSportSpeedDistance DeviceType = 15
	DeviceTypeControl                 DeviceType = 16
	DeviceTypeFitnessEquipment        DeviceType = 17
	DeviceTypeBloodPressure           DeviceType = 18
	DeviceTypeGeocacheNode            DeviceType = 19
	DeviceTypeLightElectricVehicle    DeviceType = 20
	DeviceTypeEnvSensor               DeviceType = 25
	DeviceTypeRacquet                 DeviceType = 26
	DeviceTypeControlHub              DeviceType = 27
	DeviceTypeMuscleOxygen            DeviceType = 31
	DeviceTypeShifting                DeviceType = 34
	DeviceTypeBikeLightMain           DeviceType = 35
	DeviceTypeBikeLightShared         DeviceType = 36
	DeviceTypeExd                     DeviceType = 38
	DeviceTypeBikeRadar               DeviceType = 40
	DeviceTypeBikeAero                DeviceType = 46
	DeviceTypeWeightScale             DeviceType = 119
	DeviceTypeHeartRate               DeviceType = 120
	DeviceTypeBikeSpeedCadence        DeviceType = 121
	DeviceTypeBikeCadence             DeviceType = 122
	DeviceTypeBikeSpeed               DeviceType = 123
	DeviceTypeStrideSpeedDistance     DeviceType = 124
	DeviceTypeInvalid                 DeviceType = 0xFF
)

// BatteryStatus constants
type BatteryStatus uint8

const (
	BatteryStatusNew      BatteryStatus = 1
	BatteryStatusGood     BatteryStatus = 2
	BatteryStatusOk       BatteryStatus = 3
	BatteryStatusLow      BatteryStatus = 4
	BatteryStatusCritical BatteryStatus = 5
	BatteryStatusCharging BatteryStatus = 6
	BatteryStatusUnknown  BatteryStatus = 7
	BatteryStatusInvalid  BatteryStatus = 0xFF
)

// WorkoutCapabilities constants
type WorkoutCapabilities uint32

const (
	WorkoutCapabilitiesInterval         WorkoutCapabilities = 0x00000001
	WorkoutCapabilitiesCustom           WorkoutCapabilities = 0x00000002
	WorkoutCapabilitiesFitnessEquipment WorkoutCapabilities = 0x00000004
	WorkoutCapabilitiesFirstbeat        WorkoutCapabilities = 0x00000008
	WorkoutCapabilitiesNewLeaf          WorkoutCapabilities = 0x00000010
	WorkoutCapabilitiesTcx              WorkoutCapabilities = 0x00000020
	WorkoutCapabilitiesSpeed            WorkoutCapabilities = 0x00000080
	WorkoutCapabilitiesHeartRate        WorkoutCapabilities = 0x00000100
	WorkoutCapabilitiesDistance         WorkoutCapabilities = 0x00000200
	WorkoutCapabilitiesCadence          WorkoutCapabilities = 0x00000400
	WorkoutCapabilitiesPower            WorkoutCapabilities = 0x00000800
	WorkoutCapabilitiesGrade            WorkoutCapabilities = 0x00001000
	WorkoutCapabilitiesResistance       WorkoutCapabilities = 0x00002000
	WorkoutCapabilitiesProtected        WorkoutCapabilities = 0x00004000
)

// SourceType constants
type SourceType uint8

const (
	SourceTypeAnt                SourceType = 0
	SourceTypeAntplus            SourceType = 1
	SourceTypeBluetooth          SourceType = 2
	SourceTypeBluetoothLowEnergy SourceType = 3
	SourceTypeWifi               SourceType = 4
	SourceTypeLocal              SourceType = 5
	SourceTypeInvalid            SourceType = 0xFF
)

// FitBaseUnit constants
type FitBaseUnit uint16

const (
	FitBaseUnitOther    FitBaseUnit = 0
	FitBaseUnitKilogram FitBaseUnit = 1
	FitBaseUnitPound    FitBaseUnit = 2
	FitBaseUnitInvalid  FitBaseUnit = 0xFFFF
)

// CoursePoint type constants
type CoursePoint uint8

const (
	CoursePointGeneric        CoursePoint = 0
	CoursePointSummit         CoursePoint = 1
	CoursePointValley         CoursePoint = 2
	CoursePointWater          CoursePoint = 3
	CoursePointFood           CoursePoint = 4
	CoursePointDanger         CoursePoint = 5
	CoursePointLeft           CoursePoint = 6
	CoursePointRight          CoursePoint = 7
	CoursePointStraight       CoursePoint = 8
	CoursePointFirstAid       CoursePoint = 9
	CoursePointFourthCategory CoursePoint = 10
	CoursePointThirdCategory  CoursePoint = 11
	CoursePointSecondCategory CoursePoint = 12
	CoursePointFirstCategory  CoursePoint = 13
	CoursePointHorsCategory   CoursePoint = 14
	CoursePointSprint         CoursePoint = 15
	CoursePointLeftFork       CoursePoint = 16
	CoursePointRightFork      CoursePoint = 17
	CoursePointMiddleFork     CoursePoint = 18
	CoursePointSlightLeft     CoursePoint = 19
	CoursePointSharpLeft      CoursePoint = 20
	CoursePointSlightRight    CoursePoint = 21
	CoursePointSharpRight     CoursePoint = 22
	CoursePointUTurn          CoursePoint = 23
	CoursePointSegmentStart   CoursePoint = 24
	CoursePointSegmentEnd     CoursePoint = 25
	CoursePointInvalid        CoursePoint = 0xFF
)

// SubSportNames maps sub sport IDs to their names
var SubSportNames = map[SubSport]string{
	SubSportGeneric:             "generic",
	SubSportTreadmill:           "treadmill",
	SubSportStreet:              "street",
	SubSportTrail:               "trail",
	SubSportTrack:               "track",
	SubSportSpin:                "spin",
	SubSportIndoorCycling:       "indoor_cycling",
	SubSportRoad:                "road",
	SubSportMountain:            "mountain",
	SubSportDownhill:            "downhill",
	SubSportRecumbent:           "recumbent",
	SubSportCyclocross:          "cyclocross",
	SubSportHandCycling:         "hand_cycling",
	SubSportTrackCycling:        "track_cycling",
	SubSportIndoorRowing:        "indoor_rowing",
	SubSportElliptical:          "elliptical",
	SubSportStairClimbing:       "stair_climbing",
	SubSportLapSwimming:         "lap_swimming",
	SubSportOpenWater:           "open_water",
	SubSportFlexibilityTraining: "flexibility_training",
	SubSportStrengthTraining:    "strength_training",
	SubSportWarmUp:              "warm_up",
	SubSportMatch:               "match",
	SubSportExercise:            "exercise",
	SubSportChallenge:           "challenge",
	SubSportIndoorSkiing:        "indoor_skiing",
	SubSportCardioTraining:      "cardio_training",
	SubSportVirtual:             "virtual",
	SubSportAll:                 "all",
}

// EventNames maps event IDs to their names
var EventNames = map[Event]string{
	EventTimer:                 "timer",
	EventWorkout:               "workout",
	EventWorkoutStep:           "workout_step",
	EventPowerDown:             "power_down",
	EventPowerUp:               "power_up",
	EventOffCourse:             "off_course",
	EventSession:               "session",
	EventLap:                   "lap",
	EventCoursePoint:           "course_point",
	EventBattery:               "battery",
	EventVirtualPartnerPace:    "virtual_partner_pace",
	EventHrHighAlert:           "hr_high_alert",
	EventHrLowAlert:            "hr_low_alert",
	EventSpeedHighAlert:        "speed_high_alert",
	EventSpeedLowAlert:         "speed_low_alert",
	EventCadHighAlert:          "cad_high_alert",
	EventCadLowAlert:           "cad_low_alert",
	EventPowerHighAlert:        "power_high_alert",
	EventPowerLowAlert:         "power_low_alert",
	EventRecoveryHr:            "recovery_hr",
	EventBatteryLow:            "battery_low",
	EventTimeDurationAlert:     "time_duration_alert",
	EventDistanceDurationAlert: "distance_duration_alert",
	EventCalorieDurationAlert:  "calorie_duration_alert",
	EventActivity:              "activity",
	EventFitnessEquipment:      "fitness_equipment",
	EventLength:                "length",
	EventUserMarker:            "user_marker",
	EventSportPoint:            "sport_point",
	EventCalibration:           "calibration",
	EventFrontGearChange:       "front_gear_change",
	EventRearGearChange:        "rear_gear_change",
	EventRiderPositionChange:   "rider_position_change",
	EventElevHighAlert:         "elev_high_alert",
	EventElevLowAlert:          "elev_low_alert",
	EventCommTimeout:           "comm_timeout",
	EventRadarThreatAlert:      "radar_threat_alert",
}

// EventTypeNames maps event type IDs to their names
var EventTypeNames = map[EventType]string{
	EventTypeStart:                  "start",
	EventTypeStop:                   "stop",
	EventTypeConsecutiveDepreciated: "consecutive_depreciated",
	EventTypeMarker:                 "marker",
	EventTypeStopAll:                "stop_all",
	EventTypeBeginDepreciated:       "begin_depreciated",
	EventTypeEndDepreciated:         "end_depreciated",
	EventTypeEndAllDepreciated:      "end_all_depreciated",
	EventTypeStopDisable:            "stop_disable",
	EventTypeStopDisableAll:         "stop_disable_all",
}

// DeviceTypeLocalDevice is used for local device info
const DeviceTypeLocalDevice DeviceType = 0
