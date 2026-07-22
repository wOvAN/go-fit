package fit

// MesgNum represents a FIT message number
type MesgNum uint16

// Message number constants
const (
	MesgNumFileId                           MesgNum = 0
	MesgNumCapabilities                     MesgNum = 1
	MesgNumDeviceSettings                   MesgNum = 2
	MesgNumUserProfile                      MesgNum = 3
	MesgNumHrmProfile                       MesgNum = 4
	MesgNumSdmProfile                       MesgNum = 5
	MesgNumBikeProfile                      MesgNum = 6
	MesgNumZonesTarget                      MesgNum = 7
	MesgNumHrZone                           MesgNum = 8
	MesgNumPowerZone                        MesgNum = 9
	MesgNumMetZone                          MesgNum = 10
	MesgNumSport                            MesgNum = 12
	MesgNumTrainingSettings                 MesgNum = 13
	MesgNumGoal                             MesgNum = 15
	MesgNumSession                          MesgNum = 18
	MesgNumLap                              MesgNum = 19
	MesgNumRecord                           MesgNum = 20
	MesgNumEvent                            MesgNum = 21
	MesgNumDeviceInfo                       MesgNum = 23
	MesgNumWorkout                          MesgNum = 26
	MesgNumWorkoutStep                      MesgNum = 27
	MesgNumSchedule                         MesgNum = 28
	MesgNumWeightScale                      MesgNum = 30
	MesgNumCourse                           MesgNum = 31
	MesgNumCoursePoint                      MesgNum = 32
	MesgNumTotals                           MesgNum = 33
	MesgNumActivity                         MesgNum = 34
	MesgNumSoftware                         MesgNum = 35
	MesgNumFileCapabilities                 MesgNum = 37
	MesgNumMesgCapabilities                 MesgNum = 38
	MesgNumFieldCapabilities                MesgNum = 39
	MesgNumFileCreator                      MesgNum = 49
	MesgNumBloodPressure                    MesgNum = 51
	MesgNumSpeedZone                        MesgNum = 53
	MesgNumMonitoring                       MesgNum = 55
	MesgNumTrainingFile                     MesgNum = 72
	MesgNumHrv                              MesgNum = 78
	MesgNumAntRx                            MesgNum = 80
	MesgNumAntTx                            MesgNum = 81
	MesgNumAntChannelId                     MesgNum = 82
	MesgNumLength                           MesgNum = 101
	MesgNumMonitoringInfo                   MesgNum = 103
	MesgNumPad                              MesgNum = 105
	MesgNumSlaveDevice                      MesgNum = 106
	MesgNumConnectivity                     MesgNum = 127
	MesgNumWeatherConditions                MesgNum = 128
	MesgNumWeatherAlert                     MesgNum = 129
	MesgNumCadenceZone                      MesgNum = 131
	MesgNumHr                               MesgNum = 132
	MesgNumSegmentLap                       MesgNum = 142
	MesgNumMemoGlob                         MesgNum = 145
	MesgNumSegmentId                        MesgNum = 148
	MesgNumSegmentLeaderboardEntry          MesgNum = 149
	MesgNumSegmentPoint                     MesgNum = 150
	MesgNumSegmentFile                      MesgNum = 151
	MesgNumWorkoutSession                   MesgNum = 158
	MesgNumWatchfaceSettings                MesgNum = 159
	MesgNumGpsMetadata                      MesgNum = 160
	MesgNumCameraEvent                      MesgNum = 161
	MesgNumTimestampCorrelation             MesgNum = 162
	MesgNumGyroscopeData                    MesgNum = 164
	MesgNumAccelerometerData                MesgNum = 165
	MesgNumThreeDSensorCalibration          MesgNum = 167
	MesgNumVideoFrame                       MesgNum = 169
	MesgNumObdiiData                        MesgNum = 174
	MesgNumNmeaSentence                     MesgNum = 177
	MesgNumAviationAttitude                 MesgNum = 178
	MesgNumVideo                            MesgNum = 184
	MesgNumVideoTitle                       MesgNum = 185
	MesgNumVideoDescription                 MesgNum = 186
	MesgNumVideoClip                        MesgNum = 187
	MesgNumOhrSettings                      MesgNum = 188
	MesgNumExdScreenConfiguration           MesgNum = 200
	MesgNumExdDataFieldConfiguration        MesgNum = 201
	MesgNumExdDataConceptConfiguration      MesgNum = 202
	MesgNumFieldDescription                 MesgNum = 206
	MesgNumDeveloperDataId                  MesgNum = 207
	MesgNumMagnetometerData                 MesgNum = 208
	MesgNumBarometerData                    MesgNum = 209
	MesgNumOneDSensorCalibration            MesgNum = 210
	MesgNumMonitoringHrData                 MesgNum = 211
	MesgNumTimeInZone                       MesgNum = 216
	MesgNumSet                              MesgNum = 225
	MesgNumStressLevel                      MesgNum = 227
	MesgNumMaxMetData                       MesgNum = 229
	MesgNumDiveSettings                     MesgNum = 258
	MesgNumDiveGas                          MesgNum = 259
	MesgNumDiveAlarm                        MesgNum = 262
	MesgNumExerciseTitle                    MesgNum = 264
	MesgNumDiveSummary                      MesgNum = 268
	MesgNumSpo2Data                         MesgNum = 269
	MesgNumSleepLevel                       MesgNum = 275
	MesgNumJump                             MesgNum = 285
	MesgNumAadAccelFeatures                 MesgNum = 289
	MesgNumBeatIntervals                    MesgNum = 290
	MesgNumRespirationRate                  MesgNum = 297
	MesgNumHsaAccelerometerData             MesgNum = 302
	MesgNumHsaStepData                      MesgNum = 304
	MesgNumHsaSpo2Data                      MesgNum = 305
	MesgNumHsaStressData                    MesgNum = 306
	MesgNumHsaRespirationData               MesgNum = 307
	MesgNumHsaHeartRateData                 MesgNum = 308
	MesgNumSplit                            MesgNum = 312
	MesgNumSplitSummary                     MesgNum = 313
	MesgNumHsaBodyBatteryData               MesgNum = 314
	MesgNumHsaEvent                         MesgNum = 315
	MesgNumClimbPro                         MesgNum = 317
	MesgNumTankUpdate                       MesgNum = 319
	MesgNumTankSummary                      MesgNum = 323
	MesgNumSleepAssessment                  MesgNum = 346
	MesgNumHrvStatusSummary                 MesgNum = 370
	MesgNumHrvValue                         MesgNum = 371
	MesgNumRawBbi                           MesgNum = 372
	MesgNumDeviceAuxBatteryInfo             MesgNum = 375
	MesgNumHsaGyroscopeData                 MesgNum = 376
	MesgNumChronoShotSession                MesgNum = 387
	MesgNumChronoShotData                   MesgNum = 388
	MesgNumHsaConfigurationData             MesgNum = 389
	MesgNumDiveApneaAlarm                   MesgNum = 393
	MesgNumSkinTempOvernight                MesgNum = 398
	MesgNumHsaWristTemperatureData          MesgNum = 409
	MesgNumSleepDisruptionSeverityPeriod    MesgNum = 470
	MesgNumSleepDisruptionOvernightSeverity MesgNum = 471
	MesgNumMfgRangeMin                      MesgNum = 0xFF00
	MesgNumMfgRangeMax                      MesgNum = 0xFFFE
	MesgNumInvalid                          MesgNum = 0xFFFF
)

// MesgNumNames maps message numbers to their names
var MesgNumNames = map[MesgNum]string{
	MesgNumFileId:                      "file_id",
	MesgNumCapabilities:                "capabilities",
	MesgNumDeviceSettings:              "device_settings",
	MesgNumUserProfile:                 "user_profile",
	MesgNumHrmProfile:                  "hrm_profile",
	MesgNumSdmProfile:                  "sdm_profile",
	MesgNumBikeProfile:                 "bike_profile",
	MesgNumZonesTarget:                 "zones_target",
	MesgNumHrZone:                      "hr_zone",
	MesgNumPowerZone:                   "power_zone",
	MesgNumMetZone:                     "met_zone",
	MesgNumSport:                       "sport",
	MesgNumTrainingSettings:            "training_settings",
	MesgNumGoal:                        "goal",
	MesgNumSession:                     "session",
	MesgNumLap:                         "lap",
	MesgNumRecord:                      "record",
	MesgNumEvent:                       "event",
	MesgNumDeviceInfo:                  "device_info",
	MesgNumWorkout:                     "workout",
	MesgNumWorkoutStep:                 "workout_step",
	MesgNumSchedule:                    "schedule",
	MesgNumWeightScale:                 "weight_scale",
	MesgNumCourse:                      "course",
	MesgNumCoursePoint:                 "course_point",
	MesgNumTotals:                      "totals",
	MesgNumActivity:                    "activity",
	MesgNumSoftware:                    "software",
	MesgNumFileCapabilities:            "file_capabilities",
	MesgNumMesgCapabilities:            "mesg_capabilities",
	MesgNumFieldCapabilities:           "field_capabilities",
	MesgNumFileCreator:                 "file_creator",
	MesgNumBloodPressure:               "blood_pressure",
	MesgNumSpeedZone:                   "speed_zone",
	MesgNumMonitoring:                  "monitoring",
	MesgNumTrainingFile:                "training_file",
	MesgNumHrv:                         "hrv",
	MesgNumAntRx:                       "ant_rx",
	MesgNumAntTx:                       "ant_tx",
	MesgNumAntChannelId:                "ant_channel_id",
	MesgNumLength:                      "length",
	MesgNumMonitoringInfo:              "monitoring_info",
	MesgNumPad:                         "pad",
	MesgNumSlaveDevice:                 "slave_device",
	MesgNumConnectivity:                "connectivity",
	MesgNumWeatherConditions:           "weather_conditions",
	MesgNumWeatherAlert:                "weather_alert",
	MesgNumCadenceZone:                 "cadence_zone",
	MesgNumHr:                          "hr",
	MesgNumSegmentLap:                  "segment_lap",
	MesgNumMemoGlob:                    "memo_glob",
	MesgNumSegmentId:                   "segment_id",
	MesgNumSegmentLeaderboardEntry:     "segment_leaderboard_entry",
	MesgNumSegmentPoint:                "segment_point",
	MesgNumSegmentFile:                 "segment_file",
	MesgNumWorkoutSession:              "workout_session",
	MesgNumWatchfaceSettings:           "watchface_settings",
	MesgNumGpsMetadata:                 "gps_metadata",
	MesgNumCameraEvent:                 "camera_event",
	MesgNumTimestampCorrelation:        "timestamp_correlation",
	MesgNumGyroscopeData:               "gyroscope_data",
	MesgNumAccelerometerData:           "accelerometer_data",
	MesgNumThreeDSensorCalibration:     "three_d_sensor_calibration",
	MesgNumVideoFrame:                  "video_frame",
	MesgNumObdiiData:                   "obdii_data",
	MesgNumNmeaSentence:                "nmea_sentence",
	MesgNumAviationAttitude:            "aviation_attitude",
	MesgNumVideo:                       "video",
	MesgNumVideoTitle:                  "video_title",
	MesgNumVideoDescription:            "video_description",
	MesgNumVideoClip:                   "video_clip",
	MesgNumOhrSettings:                 "ohr_settings",
	MesgNumExdScreenConfiguration:      "exd_screen_configuration",
	MesgNumExdDataFieldConfiguration:   "exd_data_field_configuration",
	MesgNumExdDataConceptConfiguration: "exd_data_concept_configuration",
	MesgNumFieldDescription:            "field_description",
	MesgNumDeveloperDataId:             "developer_data_id",
	MesgNumMagnetometerData:            "magnetometer_data",
	MesgNumBarometerData:               "barometer_data",
	MesgNumOneDSensorCalibration:       "one_d_sensor_calibration",
	MesgNumMonitoringHrData:            "monitoring_hr_data",
	MesgNumTimeInZone:                  "time_in_zone",
	MesgNumSet:                         "set",
	MesgNumStressLevel:                 "stress_level",
	MesgNumMaxMetData:                  "max_met_data",
	MesgNumDiveSettings:                "dive_settings",
	MesgNumDiveGas:                     "dive_gas",
	MesgNumDiveAlarm:                   "dive_alarm",
	MesgNumExerciseTitle:               "exercise_title",
	MesgNumDiveSummary:                 "dive_summary",
	MesgNumSpo2Data:                    "spo2_data",
	MesgNumSleepLevel:                  "sleep_level",
	MesgNumJump:                        "jump",
	MesgNumAadAccelFeatures:            "aad_accel_features",
	MesgNumBeatIntervals:               "beat_intervals",
	MesgNumRespirationRate:             "respiration_rate",
	MesgNumSplit:                       "split",
	MesgNumSplitSummary:                "split_summary",
	MesgNumClimbPro:                    "climb_pro",
	MesgNumTankUpdate:                  "tank_update",
	MesgNumTankSummary:                 "tank_summary",
	MesgNumSleepAssessment:             "sleep_assessment",
	MesgNumHrvStatusSummary:            "hrv_status_summary",
	MesgNumHrvValue:                    "hrv_value",
	MesgNumRawBbi:                      "raw_bbi",
	MesgNumDeviceAuxBatteryInfo:        "device_aux_battery_info",
	MesgNumChronoShotSession:           "chrono_shot_session",
	MesgNumChronoShotData:              "chrono_shot_data",
	MesgNumDiveApneaAlarm:              "dive_apnea_alarm",
}

// GetMesgNumName returns the name for a message number
func GetMesgNumName(num MesgNum) string {
	if name, ok := MesgNumNames[num]; ok {
		return name
	}
	return "unknown"
}
