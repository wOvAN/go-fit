package fit

// Typed message listeners for common FIT message types
// These provide type-safe callbacks for specific message types

// RecordMesgListener is called for each record message
type RecordMesgListener func(mesg *RecordMesg)

// SessionMesgListener is called for each session message
type SessionMesgListener func(mesg *SessionMesg)

// LapMesgListener is called for each lap message
type LapMesgListener func(mesg *LapMesg)

// EventMesgListener is called for each event message
type EventMesgListener func(mesg *EventMesg)

// ActivityMesgListener is called for each activity message
type ActivityMesgListener func(mesg *ActivityMesg)

// DeviceInfoMesgListener is called for each device_info message
type DeviceInfoMesgListener func(mesg *DeviceInfoMesg)

// FileIdMesgListener is called for each file_id message
type FileIdMesgListener func(mesg *FileIdMesg)

// UserProfileMesgListener is called for each user_profile message
type UserProfileMesgListener func(mesg *UserProfileMesg)

// SportMesgListener is called for each sport message
type SportMesgListener func(mesg *SportMesg)

// WorkoutMesgListener is called for each workout message
type WorkoutMesgListener func(mesg *WorkoutMesg)

// WorkoutStepMesgListener is called for each workout_step message
type WorkoutStepMesgListener func(mesg *WorkoutStepMesg)

// CourseMesgListener is called for each course message
type CourseMesgListener func(mesg *CourseMesg)

// CoursePointMesgListener is called for each course_point message
type CoursePointMesgListener func(mesg *CoursePointMesg)

// LengthMesgListener is called for each length message
type LengthMesgListener func(mesg *LengthMesg)

// HrvMesgListener is called for each hrv message
type HrvMesgListener func(mesg *HrvMesg)

// MonitoringMesgListener is called for each monitoring message
type MonitoringMesgListener func(mesg *MonitoringMesg)

// SegmentLapMesgListener is called for each segment_lap message
type SegmentLapMesgListener func(mesg *SegmentLapMesg)

// SplitMesgListener is called for each split message
type SplitMesgListener func(mesg *SplitMesg)

// ClimbProMesgListener is called for each climb_pro message
type ClimbProMesgListener func(mesg *ClimbProMesg)

// MesgBroadcaster dispatches decoded messages to registered typed listeners
type MesgBroadcaster struct {
	recordListeners      []RecordMesgListener
	sessionListeners     []SessionMesgListener
	lapListeners         []LapMesgListener
	eventListeners       []EventMesgListener
	activityListeners    []ActivityMesgListener
	deviceInfoListeners  []DeviceInfoMesgListener
	fileIdListeners      []FileIdMesgListener
	userProfileListeners []UserProfileMesgListener
	sportListeners       []SportMesgListener
	workoutListeners     []WorkoutMesgListener
	workoutStepListeners []WorkoutStepMesgListener
	courseListeners      []CourseMesgListener
	coursePointListeners []CoursePointMesgListener
	lengthListeners      []LengthMesgListener
	hrvListeners         []HrvMesgListener
	monitoringListeners  []MonitoringMesgListener
	segmentLapListeners  []SegmentLapMesgListener
	splitListeners       []SplitMesgListener
	climbProListeners    []ClimbProMesgListener
	genericListeners     []MesgListener
}

// NewMesgBroadcaster creates a new message broadcaster
func NewMesgBroadcaster() *MesgBroadcaster {
	return &MesgBroadcaster{}
}

// AddRecordMesgListener adds a listener for record messages
func (b *MesgBroadcaster) AddRecordMesgListener(listener RecordMesgListener) {
	b.recordListeners = append(b.recordListeners, listener)
}

// AddSessionMesgListener adds a listener for session messages
func (b *MesgBroadcaster) AddSessionMesgListener(listener SessionMesgListener) {
	b.sessionListeners = append(b.sessionListeners, listener)
}

// AddLapMesgListener adds a listener for lap messages
func (b *MesgBroadcaster) AddLapMesgListener(listener LapMesgListener) {
	b.lapListeners = append(b.lapListeners, listener)
}

// AddEventMesgListener adds a listener for event messages
func (b *MesgBroadcaster) AddEventMesgListener(listener EventMesgListener) {
	b.eventListeners = append(b.eventListeners, listener)
}

// AddActivityMesgListener adds a listener for activity messages
func (b *MesgBroadcaster) AddActivityMesgListener(listener ActivityMesgListener) {
	b.activityListeners = append(b.activityListeners, listener)
}

// AddDeviceInfoMesgListener adds a listener for device_info messages
func (b *MesgBroadcaster) AddDeviceInfoMesgListener(listener DeviceInfoMesgListener) {
	b.deviceInfoListeners = append(b.deviceInfoListeners, listener)
}

// AddFileIdMesgListener adds a listener for file_id messages
func (b *MesgBroadcaster) AddFileIdMesgListener(listener FileIdMesgListener) {
	b.fileIdListeners = append(b.fileIdListeners, listener)
}

// AddUserProfileMesgListener adds a listener for user_profile messages
func (b *MesgBroadcaster) AddUserProfileMesgListener(listener UserProfileMesgListener) {
	b.userProfileListeners = append(b.userProfileListeners, listener)
}

// AddSportMesgListener adds a listener for sport messages
func (b *MesgBroadcaster) AddSportMesgListener(listener SportMesgListener) {
	b.sportListeners = append(b.sportListeners, listener)
}

// AddWorkoutMesgListener adds a listener for workout messages
func (b *MesgBroadcaster) AddWorkoutMesgListener(listener WorkoutMesgListener) {
	b.workoutListeners = append(b.workoutListeners, listener)
}

// AddWorkoutStepMesgListener adds a listener for workout_step messages
func (b *MesgBroadcaster) AddWorkoutStepMesgListener(listener WorkoutStepMesgListener) {
	b.workoutStepListeners = append(b.workoutStepListeners, listener)
}

// AddCourseMesgListener adds a listener for course messages
func (b *MesgBroadcaster) AddCourseMesgListener(listener CourseMesgListener) {
	b.courseListeners = append(b.courseListeners, listener)
}

// AddCoursePointMesgListener adds a listener for course_point messages
func (b *MesgBroadcaster) AddCoursePointMesgListener(listener CoursePointMesgListener) {
	b.coursePointListeners = append(b.coursePointListeners, listener)
}

// AddLengthMesgListener adds a listener for length messages
func (b *MesgBroadcaster) AddLengthMesgListener(listener LengthMesgListener) {
	b.lengthListeners = append(b.lengthListeners, listener)
}

// AddHrvMesgListener adds a listener for hrv messages
func (b *MesgBroadcaster) AddHrvMesgListener(listener HrvMesgListener) {
	b.hrvListeners = append(b.hrvListeners, listener)
}

// AddMonitoringMesgListener adds a listener for monitoring messages
func (b *MesgBroadcaster) AddMonitoringMesgListener(listener MonitoringMesgListener) {
	b.monitoringListeners = append(b.monitoringListeners, listener)
}

// AddSegmentLapMesgListener adds a listener for segment_lap messages
func (b *MesgBroadcaster) AddSegmentLapMesgListener(listener SegmentLapMesgListener) {
	b.segmentLapListeners = append(b.segmentLapListeners, listener)
}

// AddSplitMesgListener adds a listener for split messages
func (b *MesgBroadcaster) AddSplitMesgListener(listener SplitMesgListener) {
	b.splitListeners = append(b.splitListeners, listener)
}

// AddClimbProMesgListener adds a listener for climb_pro messages
func (b *MesgBroadcaster) AddClimbProMesgListener(listener ClimbProMesgListener) {
	b.climbProListeners = append(b.climbProListeners, listener)
}

// AddMesgListener adds a generic listener for all messages
func (b *MesgBroadcaster) AddMesgListener(listener MesgListener) {
	b.genericListeners = append(b.genericListeners, listener)
}

// OnMesg handles a decoded message and dispatches to registered listeners
// This implements the MesgListener interface for use with Decoder
func (b *MesgBroadcaster) OnMesg(mesgNum MesgNum, mesg Message) {
	// Dispatch to generic listeners first
	for _, listener := range b.genericListeners {
		listener(mesgNum, mesg)
	}

	// Dispatch to typed listeners
	switch mesgNum {
	case MesgNumRecord:
		if m, ok := mesg.(*RecordMesg); ok {
			for _, listener := range b.recordListeners {
				listener(m)
			}
		}
	case MesgNumSession:
		if m, ok := mesg.(*SessionMesg); ok {
			for _, listener := range b.sessionListeners {
				listener(m)
			}
		}
	case MesgNumLap:
		if m, ok := mesg.(*LapMesg); ok {
			for _, listener := range b.lapListeners {
				listener(m)
			}
		}
	case MesgNumEvent:
		if m, ok := mesg.(*EventMesg); ok {
			for _, listener := range b.eventListeners {
				listener(m)
			}
		}
	case MesgNumActivity:
		if m, ok := mesg.(*ActivityMesg); ok {
			for _, listener := range b.activityListeners {
				listener(m)
			}
		}
	case MesgNumDeviceInfo:
		if m, ok := mesg.(*DeviceInfoMesg); ok {
			for _, listener := range b.deviceInfoListeners {
				listener(m)
			}
		}
	case MesgNumFileId:
		if m, ok := mesg.(*FileIdMesg); ok {
			for _, listener := range b.fileIdListeners {
				listener(m)
			}
		}
	case MesgNumUserProfile:
		if m, ok := mesg.(*UserProfileMesg); ok {
			for _, listener := range b.userProfileListeners {
				listener(m)
			}
		}
	case MesgNumSport:
		if m, ok := mesg.(*SportMesg); ok {
			for _, listener := range b.sportListeners {
				listener(m)
			}
		}
	case MesgNumWorkout:
		if m, ok := mesg.(*WorkoutMesg); ok {
			for _, listener := range b.workoutListeners {
				listener(m)
			}
		}
	case MesgNumWorkoutStep:
		if m, ok := mesg.(*WorkoutStepMesg); ok {
			for _, listener := range b.workoutStepListeners {
				listener(m)
			}
		}
	case MesgNumCourse:
		if m, ok := mesg.(*CourseMesg); ok {
			for _, listener := range b.courseListeners {
				listener(m)
			}
		}
	case MesgNumCoursePoint:
		if m, ok := mesg.(*CoursePointMesg); ok {
			for _, listener := range b.coursePointListeners {
				listener(m)
			}
		}
	case MesgNumLength:
		if m, ok := mesg.(*LengthMesg); ok {
			for _, listener := range b.lengthListeners {
				listener(m)
			}
		}
	case MesgNumHrv:
		if m, ok := mesg.(*HrvMesg); ok {
			for _, listener := range b.hrvListeners {
				listener(m)
			}
		}
	case MesgNumMonitoring:
		if m, ok := mesg.(*MonitoringMesg); ok {
			for _, listener := range b.monitoringListeners {
				listener(m)
			}
		}
	case MesgNumSegmentLap:
		if m, ok := mesg.(*SegmentLapMesg); ok {
			for _, listener := range b.segmentLapListeners {
				listener(m)
			}
		}
	case MesgNumSplit:
		if m, ok := mesg.(*SplitMesg); ok {
			for _, listener := range b.splitListeners {
				listener(m)
			}
		}
	case MesgNumClimbPro:
		if m, ok := mesg.(*ClimbProMesg); ok {
			for _, listener := range b.climbProListeners {
				listener(m)
			}
		}
	}
}

// ConnectToDecoder registers the broadcaster as a listener on the decoder
func (b *MesgBroadcaster) ConnectToDecoder(decoder *Decoder) {
	decoder.SetMesgListener(b.OnMesg)
}

// BufferedMesgBroadcaster collects messages during decoding for later processing
type BufferedMesgBroadcaster struct {
	FileId      *FileIdMesg
	Activity    *ActivityMesg
	Sessions    []*SessionMesg
	Laps        []*LapMesg
	Records     []*RecordMesg
	Events      []*EventMesg
	DeviceInfos []*DeviceInfoMesg
	UserProfile *UserProfileMesg
	Sports      []*SportMesg
	Lengths     []*LengthMesg
	Hrvs        []*HrvMesg
	AllMessages []Message
}

// NewBufferedMesgBroadcaster creates a new buffered message broadcaster
func NewBufferedMesgBroadcaster() *BufferedMesgBroadcaster {
	return &BufferedMesgBroadcaster{}
}

// OnMesg handles a decoded message and stores it
func (b *BufferedMesgBroadcaster) OnMesg(mesgNum MesgNum, mesg Message) {
	b.AllMessages = append(b.AllMessages, mesg)

	switch mesgNum {
	case MesgNumFileId:
		if m, ok := mesg.(*FileIdMesg); ok {
			b.FileId = m
		}
	case MesgNumActivity:
		if m, ok := mesg.(*ActivityMesg); ok {
			b.Activity = m
		}
	case MesgNumSession:
		if m, ok := mesg.(*SessionMesg); ok {
			b.Sessions = append(b.Sessions, m)
		}
	case MesgNumLap:
		if m, ok := mesg.(*LapMesg); ok {
			b.Laps = append(b.Laps, m)
		}
	case MesgNumRecord:
		if m, ok := mesg.(*RecordMesg); ok {
			b.Records = append(b.Records, m)
		}
	case MesgNumEvent:
		if m, ok := mesg.(*EventMesg); ok {
			b.Events = append(b.Events, m)
		}
	case MesgNumDeviceInfo:
		if m, ok := mesg.(*DeviceInfoMesg); ok {
			b.DeviceInfos = append(b.DeviceInfos, m)
		}
	case MesgNumUserProfile:
		if m, ok := mesg.(*UserProfileMesg); ok {
			b.UserProfile = m
		}
	case MesgNumSport:
		if m, ok := mesg.(*SportMesg); ok {
			b.Sports = append(b.Sports, m)
		}
	case MesgNumLength:
		if m, ok := mesg.(*LengthMesg); ok {
			b.Lengths = append(b.Lengths, m)
		}
	case MesgNumHrv:
		if m, ok := mesg.(*HrvMesg); ok {
			b.Hrvs = append(b.Hrvs, m)
		}
	}
}

// ConnectToDecoder registers the buffered broadcaster as a listener on the decoder
func (b *BufferedMesgBroadcaster) ConnectToDecoder(decoder *Decoder) {
	decoder.SetMesgListener(b.OnMesg)
}

// GetTotalDistance returns the total distance from the activity in meters
func (b *BufferedMesgBroadcaster) GetTotalDistance() float64 {
	if len(b.Sessions) > 0 {
		return b.Sessions[0].GetTotalDistanceScaled()
	}
	return 0
}

// GetTotalElapsedTime returns the total elapsed time from the activity in seconds
func (b *BufferedMesgBroadcaster) GetTotalElapsedTime() float64 {
	if len(b.Sessions) > 0 {
		return b.Sessions[0].GetTotalElapsedTimeScaled()
	}
	return 0
}

// GetTotalTimerTime returns the total timer time from the activity in seconds
func (b *BufferedMesgBroadcaster) GetTotalTimerTime() float64 {
	if len(b.Sessions) > 0 {
		return b.Sessions[0].GetTotalTimerTimeScaled()
	}
	return 0
}

// GetSport returns the primary sport of the activity
func (b *BufferedMesgBroadcaster) GetSport() Sport {
	if len(b.Sessions) > 0 {
		return b.Sessions[0].Sport
	}
	return SportGeneric
}

// GetSubSport returns the primary sub-sport of the activity
func (b *BufferedMesgBroadcaster) GetSubSport() SubSport {
	if len(b.Sessions) > 0 {
		return b.Sessions[0].SubSport
	}
	return SubSportGeneric
}

// GetStartTime returns the activity start timestamp
func (b *BufferedMesgBroadcaster) GetStartTime() DateTime {
	if len(b.Sessions) > 0 {
		return b.Sessions[0].StartTime
	}
	return 0
}

// GetRecordCount returns the number of record messages
func (b *BufferedMesgBroadcaster) GetRecordCount() int {
	return len(b.Records)
}

// GetLapCount returns the number of lap messages
func (b *BufferedMesgBroadcaster) GetLapCount() int {
	return len(b.Laps)
}
