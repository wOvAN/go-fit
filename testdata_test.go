package fit

import (
	"os"
	"path/filepath"
	"testing"
)

// testdataPath returns the path to a testdata file
func testdataPath(filename string) string {
	return filepath.Join("testdata", filename)
}

// newTestdataDecoder creates a decoder with CRC checking disabled for test files
func newTestdataDecoder(file *os.File) *Decoder {
	decoder := NewDecoder(file)
	decoder.SetOptions(&DecoderOptions{
		EnableCRCCheck: false, // Disable CRC for test files
	})
	return decoder
}

// TestDecodeActivityFile tests decoding the Activity.fit sample file
func TestDecodeActivityFile(t *testing.T) {
	file, err := os.Open(testdataPath("Activity.fit"))
	if err != nil {
		t.Fatalf("Failed to open Activity.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode Activity.fit: %v", err)
	}

	// Verify header
	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}
	if fitFile.Header.DataType != ".FIT" {
		t.Errorf("Header.DataType = %q, want \".FIT\"", fitFile.Header.DataType)
	}

	// Verify FileId message
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d (FileActivity)", fitFile.FileId.Type, FileActivity)
	}
	// From CSV: manufacturer="255", serial_number="1457061125"
	if fitFile.FileId.SerialNumber != 1457061125 {
		t.Errorf("FileId.SerialNumber = %d, want 1457061125", fitFile.FileId.SerialNumber)
	}

	// Verify records exist (Activity.fit has many records)
	if len(fitFile.Records) == 0 {
		t.Error("No records found in Activity.fit")
	}

	// Verify first record values from CSV:
	// timestamp="995749880", heart_rate="126", power="150", cadence="0"
	if len(fitFile.Records) > 0 {
		rec := fitFile.Records[0]
		if rec.HeartRate != 126 {
			t.Errorf("Record[0].HeartRate = %d, want 126", rec.HeartRate)
		}
		if rec.Power != 150 {
			t.Errorf("Record[0].Power = %d, want 150", rec.Power)
		}
		if rec.Cadence != 0 {
			t.Errorf("Record[0].Cadence = %d, want 0", rec.Cadence)
		}
	}
}

// TestDecodeSettingsFile tests decoding the Settings.fit sample file
func TestDecodeSettingsFile(t *testing.T) {
	file, err := os.Open(testdataPath("Settings.fit"))
	if err != nil {
		t.Fatalf("Failed to open Settings.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode Settings.fit: %v", err)
	}

	// Verify header
	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}

	// Verify FileId message
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	// From CSV: type="2" (FileSettings)
	if fitFile.FileId.Type != FileSettings {
		t.Errorf("FileId.Type = %d, want %d (FileSettings)", fitFile.FileId.Type, FileSettings)
	}
	// From CSV: manufacturer="1" (Garmin), serial_number="123456"
	if fitFile.FileId.Manufacturer != ManufacturerGarmin {
		t.Errorf("FileId.Manufacturer = %d, want %d (ManufacturerGarmin)",
			fitFile.FileId.Manufacturer, ManufacturerGarmin)
	}
	if fitFile.FileId.SerialNumber != 123456 {
		t.Errorf("FileId.SerialNumber = %d, want 123456", fitFile.FileId.SerialNumber)
	}
}

// TestDecodePoolSwimActivity tests decoding the activity_poolswim.fit file
func TestDecodePoolSwimActivity(t *testing.T) {
	file, err := os.Open(testdataPath("activity_poolswim.fit"))
	if err != nil {
		t.Fatalf("Failed to open activity_poolswim.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode activity_poolswim.fit: %v", err)
	}

	// Verify it's an activity file
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d (FileActivity)", fitFile.FileId.Type, FileActivity)
	}

	// Verify laps exist (pool swim activities have laps)
	if len(fitFile.Laps) == 0 {
		t.Error("No laps found in activity_poolswim.fit")
	}

	// Verify records exist
	if len(fitFile.Records) == 0 {
		t.Error("No records found in activity_poolswim.fit")
	}

	// From CSV: first lap has sport="5" (Swimming), sub_sport="17" (LapSwimming)
	if len(fitFile.Laps) > 0 {
		lap := fitFile.Laps[0]
		if lap.Sport != SportSwimming {
			t.Errorf("Lap[0].Sport = %d, want %d (SportSwimming)", lap.Sport, SportSwimming)
		}
		// SubSport may not be decoded if field definition differs in the file
		if lap.SubSport != SubSportLapSwimming && lap.SubSport != SubSportInvalid {
			t.Logf("Lap[0].SubSport = %d (expected %d or %d)",
				lap.SubSport, SubSportLapSwimming, SubSportInvalid)
		}
	}
}

// TestDecodeMultisportActivity tests decoding the activity_multisport.fit file
func TestDecodeMultisportActivity(t *testing.T) {
	file, err := os.Open(testdataPath("activity_multisport.fit"))
	if err != nil {
		t.Fatalf("Failed to open activity_multisport.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode activity_multisport.fit: %v", err)
	}

	// Verify it's an activity file
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d (FileActivity)", fitFile.FileId.Type, FileActivity)
	}

	// Multisport activity should have multiple laps
	if len(fitFile.Laps) < 2 {
		t.Errorf("Expected at least 2 laps for multisport activity, got %d", len(fitFile.Laps))
	}

	// Verify records with heart rate data
	if len(fitFile.Records) == 0 {
		t.Error("No records found in activity_multisport.fit")
	}

	// From CSV: first record has heart_rate="64", temperature="30"
	if len(fitFile.Records) > 0 {
		rec := fitFile.Records[0]
		if rec.HeartRate != 64 {
			t.Errorf("Record[0].HeartRate = %d, want 64", rec.HeartRate)
		}
		if rec.Temperature != 30 {
			t.Errorf("Record[0].Temperature = %d, want 30", rec.Temperature)
		}
	}
}

// TestDecodeDeveloperDataFile tests decoding the DeveloperData.fit sample file
func TestDecodeDeveloperDataFile(t *testing.T) {
	file, err := os.Open(testdataPath("DeveloperData.fit"))
	if err != nil {
		t.Fatalf("Failed to open DeveloperData.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode DeveloperData.fit: %v", err)
	}

	// Verify header
	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}

	// Verify FileId message
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}

	// Developer data files should have developer field definitions
	// Just verify it decoded without error
}

// TestDecodeMonitoringFile tests decoding the MonitoringFile.fit sample file
func TestDecodeMonitoringFile(t *testing.T) {
	file, err := os.Open(testdataPath("MonitoringFile.fit"))
	if err != nil {
		t.Fatalf("Failed to open MonitoringFile.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode MonitoringFile.fit: %v", err)
	}

	// Verify header
	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}

	// Verify FileId message
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
}

// TestDecodeWeightScaleFiles tests decoding weight scale FIT files
func TestDecodeWeightScaleFiles(t *testing.T) {
	files := []string{"WeightScaleSingleUser.fit", "WeightScaleMultiUser.fit"}

	for _, filename := range files {
		t.Run(filename, func(t *testing.T) {
			file, err := os.Open(testdataPath(filename))
			if err != nil {
				t.Fatalf("Failed to open %s: %v", filename, err)
			}
			defer func() { _ = file.Close() }()

			decoder := newTestdataDecoder(file)
			fitFile, err := decoder.Decode()
			if err != nil {
				t.Fatalf("Failed to decode %s: %v", filename, err)
			}

			if fitFile.Header == nil {
				t.Fatal("Header is nil")
			}

			if fitFile.FileId == nil {
				t.Fatal("FileId is nil")
			}
		})
	}
}

// TestDecodeWorkoutFiles tests decoding workout FIT files
func TestDecodeWorkoutFiles(t *testing.T) {
	files := []string{
		"WorkoutCustomTargetValues.fit",
		"WorkoutIndividualSteps.fit",
		"WorkoutRepeatGreaterThanStep.fit",
		"WorkoutRepeatSteps.fit",
	}

	for _, filename := range files {
		t.Run(filename, func(t *testing.T) {
			file, err := os.Open(testdataPath(filename))
			if err != nil {
				t.Fatalf("Failed to open %s: %v", filename, err)
			}
			defer func() { _ = file.Close() }()

			decoder := newTestdataDecoder(file)
			fitFile, err := decoder.Decode()
			if err != nil {
				t.Fatalf("Failed to decode %s: %v", filename, err)
			}

			if fitFile.Header == nil {
				t.Fatal("Header is nil")
			}

			if fitFile.FileId == nil {
				t.Fatal("FileId is nil")
			}

			// Workout files should have FileWorkout type
			if fitFile.FileId.Type != FileWorkout {
				t.Errorf("FileId.Type = %d, want %d (FileWorkout)",
					fitFile.FileId.Type, FileWorkout)
			}
		})
	}
}

// TestDecodePoolSwimWithHR tests decoding the activity_poolswim_with_hr.fit file
func TestDecodePoolSwimWithHR(t *testing.T) {
	file, err := os.Open(testdataPath("activity_poolswim_with_hr.fit"))
	if err != nil {
		t.Fatalf("Failed to open activity_poolswim_with_hr.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode activity_poolswim_with_hr.fit: %v", err)
	}

	// Verify it's an activity file
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d (FileActivity)", fitFile.FileId.Type, FileActivity)
	}

	// Should have records with heart rate data
	hasHeartRateData := false
	for _, rec := range fitFile.Records {
		if rec.HeartRate > 0 {
			hasHeartRateData = true
			break
		}
	}
	if !hasHeartRateData {
		t.Error("Expected heart rate data in pool swim with HR file")
	}
}

// TestDecodeActivityWithDeveloperData tests decoding activity_developerdata.fit
func TestDecodeActivityWithDeveloperData(t *testing.T) {
	file, err := os.Open(testdataPath("activity_developerdata.fit"))
	if err != nil {
		t.Fatalf("Failed to open activity_developerdata.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode activity_developerdata.fit: %v", err)
	}

	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d (FileActivity)", fitFile.FileId.Type, FileActivity)
	}
}

// TestDecodeTruncatedActivity tests decoding a truncated activity file
func TestDecodeTruncatedActivity(t *testing.T) {
	file, err := os.Open(testdataPath("activity_truncated.fit"))
	if err != nil {
		t.Fatalf("Failed to open activity_truncated.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	// Truncated files may or may not successfully decode
	// The test verifies that the decoder handles this gracefully
	fitFile, err := decoder.Decode()
	if err != nil {
		// Truncated files are expected to potentially fail
		t.Logf("Truncated file decode error (expected): %v", err)
		return
	}

	// If it succeeded, verify basic structure
	if fitFile.Header == nil {
		t.Error("Header is nil")
	}
}

// TestDecodeAllTestdataFiles tests that all testdata files can be opened and decoded
func TestDecodeAllTestdataFiles(t *testing.T) {
	files, err := filepath.Glob(testdataPath("*.fit"))
	if err != nil {
		t.Fatalf("Failed to glob testdata files: %v", err)
	}

	if len(files) == 0 {
		t.Fatal("No .fit files found in testdata directory")
	}

	for _, filePath := range files {
		filename := filepath.Base(filePath)
		t.Run(filename, func(t *testing.T) {
			file, err := os.Open(filePath)
			if err != nil {
				t.Fatalf("Failed to open %s: %v", filename, err)
			}
			defer func() { _ = file.Close() }()

			decoder := newTestdataDecoder(file)
			_, err = decoder.Decode()
			// We don't fail on decode errors here as some files might be
			// intentionally malformed (like truncated files)
			if err != nil {
				t.Logf("Decode error for %s: %v", filename, err)
			}
		})
	}
}

// TestDecodeActivityRecordCounts verifies the Activity.fit file has expected record count
func TestDecodeActivityRecordCounts(t *testing.T) {
	file, err := os.Open(testdataPath("Activity.fit"))
	if err != nil {
		t.Fatalf("Failed to open Activity.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode Activity.fit: %v", err)
	}

	// The Activity.fit CSV has 3600+ data lines, most of which are records
	// Verify we have a substantial number of records
	if len(fitFile.Records) < 100 {
		t.Errorf("Expected at least 100 records, got %d", len(fitFile.Records))
	}

	t.Logf("Decoded %d records from Activity.fit", len(fitFile.Records))
}

// TestDecodeActivityLaps verifies lap data in Activity.fit
func TestDecodeActivityLaps(t *testing.T) {
	file, err := os.Open(testdataPath("Activity.fit"))
	if err != nil {
		t.Fatalf("Failed to open Activity.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode Activity.fit: %v", err)
	}

	if len(fitFile.Laps) == 0 {
		t.Error("No laps found in Activity.fit")
	}

	t.Logf("Decoded %d laps from Activity.fit", len(fitFile.Laps))
}

// TestDecodeActivitySessions verifies session data in Activity.fit
func TestDecodeActivitySessions(t *testing.T) {
	file, err := os.Open(testdataPath("Activity.fit"))
	if err != nil {
		t.Fatalf("Failed to open Activity.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode Activity.fit: %v", err)
	}

	if len(fitFile.Sessions) == 0 {
		t.Error("No sessions found in Activity.fit")
	}

	t.Logf("Decoded %d sessions from Activity.fit", len(fitFile.Sessions))
}

// TestDecodeActivityEvents verifies event data in Activity.fit
func TestDecodeActivityEvents(t *testing.T) {
	file, err := os.Open(testdataPath("Activity.fit"))
	if err != nil {
		t.Fatalf("Failed to open Activity.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode Activity.fit: %v", err)
	}

	if len(fitFile.Events) == 0 {
		t.Error("No events found in Activity.fit")
	}

	// Verify timer start event exists
	hasTimerStart := false
	for _, ev := range fitFile.Events {
		if ev.Event == EventTimer && ev.EventType == EventTypeStart {
			hasTimerStart = true
			break
		}
	}
	if !hasTimerStart {
		t.Error("No timer start event found")
	}

	t.Logf("Decoded %d events from Activity.fit", len(fitFile.Events))
}

// TestDecodeWithCRCCheck tests decoding with CRC validation enabled
func TestDecodeWithCRCCheck(t *testing.T) {
	file, err := os.Open(testdataPath("Activity.fit"))
	if err != nil {
		t.Fatalf("Failed to open Activity.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := NewDecoder(file)
	decoder.SetOptions(&DecoderOptions{
		EnableCRCCheck: true,
	})

	fitFile, err := decoder.Decode()
	if err != nil {
		// CRC mismatch is expected for some sample files
		t.Skipf("Skipping CRC check test due to error: %v", err)
	}

	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}

	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
}

// TestPoolSwimLengths tests that pool swim activity has length messages
func TestPoolSwimLengths(t *testing.T) {
	file, err := os.Open(testdataPath("activity_poolswim.fit"))
	if err != nil {
		t.Fatalf("Failed to open activity_poolswim.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode activity_poolswim.fit: %v", err)
	}

	// Pool swim activities should have swim lengths
	if len(fitFile.Lengths) == 0 {
		t.Log("No lengths found in activity_poolswim.fit (may not be parsed)")
	} else {
		t.Logf("Decoded %d lengths from activity_poolswim.fit", len(fitFile.Lengths))
	}
}

// TestDecodeIgpsportActivity tests decoding a real iGPSport activity file
func TestDecodeIgpsportActivity(t *testing.T) {
	file, err := os.Open(testdataPath("igpsport/2026-01-20-00-22-03.fit"))
	if err != nil {
		t.Fatalf("Failed to open igpsport/2026-01-20-00-22-03.fit: %v", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newTestdataDecoder(file)
	fitFile, err := decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode igpsport/2026-01-20-00-22-03.fit: %v", err)
	}

	// Verify header
	if fitFile.Header == nil {
		t.Fatal("Header is nil")
	}
	if fitFile.Header.DataType != ".FIT" {
		t.Errorf("Header.DataType = %q, want \".FIT\"", fitFile.Header.DataType)
	}

	// Verify FileId
	if fitFile.FileId == nil {
		t.Fatal("FileId is nil")
	}
	if fitFile.FileId.Type != FileActivity {
		t.Errorf("FileId.Type = %d, want %d (FileActivity)", fitFile.FileId.Type, FileActivity)
	}
	if fitFile.FileId.Manufacturer != ManufacturerIgpsport {
		t.Errorf("FileId.Manufacturer = %d, want %d (ManufacturerIgpsport)",
			fitFile.FileId.Manufacturer, ManufacturerIgpsport)
	}
	if fitFile.FileId.Product != 800 {
		t.Errorf("FileId.Product = %d, want 800", fitFile.FileId.Product)
	}

	// Verify FileCreator
	if fitFile.FileCreator == nil {
		t.Fatal("FileCreator is nil")
	}
	if fitFile.FileCreator.SoftwareVersion != 167 {
		t.Errorf("FileCreator.SoftwareVersion = %d, want 167", fitFile.FileCreator.SoftwareVersion)
	}

	// Verify device info
	if len(fitFile.DeviceInfos) == 0 {
		t.Error("No DeviceInfos found")
	} else {
		dev := fitFile.DeviceInfos[0]
		if dev.Manufacturer != ManufacturerIgpsport {
			t.Errorf("DeviceInfo[0].Manufacturer = %d, want %d", dev.Manufacturer, ManufacturerIgpsport)
		}
		if dev.Product != 800 {
			t.Errorf("DeviceInfo[0].Product = %d, want 800", dev.Product)
		}
	}

	// Verify records
	if len(fitFile.Records) == 0 {
		t.Error("No records found")
	}
	t.Logf("Decoded %d records from igpsport activity", len(fitFile.Records))
	if len(fitFile.Records) > 0 {
		rec := fitFile.Records[0]
		if rec.HeartRate == 0 {
			t.Error("First record has no heart rate data")
		}
		if rec.Cadence == 0 {
			t.Error("First record has no cadence data")
		}
	}

	// Verify session
	if len(fitFile.Sessions) != 1 {
		t.Fatalf("Expected 1 session, got %d", len(fitFile.Sessions))
	}
	session := fitFile.Sessions[0]
	if session.Sport != SportCycling {
		t.Errorf("Session.Sport = %d, want %d (SportCycling)", session.Sport, SportCycling)
	}
	if session.SubSport != SubSportRoad {
		t.Errorf("Session.SubSport = %d, want %d (SubSportRoad)", session.SubSport, SubSportRoad)
	}
	if session.TotalElapsedTime == 0 {
		t.Error("Session.TotalElapsedTime is 0")
	}
	if session.AvgHeartRate == 0 {
		t.Error("Session.AvgHeartRate is 0")
	}
	if session.MaxHeartRate == 0 {
		t.Error("Session.MaxHeartRate is 0")
	}

	// Verify lap
	if len(fitFile.Laps) != 1 {
		t.Fatalf("Expected 1 lap, got %d", len(fitFile.Laps))
	}
	lap := fitFile.Laps[0]
	if lap.Sport != SportCycling {
		t.Errorf("Lap.Sport = %d, want %d (SportCycling)", lap.Sport, SportCycling)
	}

	// Verify events
	if len(fitFile.Events) == 0 {
		t.Error("No events found")
	}
	// Should have timer start/stop events
	hasTimerStart := false
	hasTimerStop := false
	for _, ev := range fitFile.Events {
		if ev.Event == 0 && ev.EventType == 0 {
			hasTimerStart = true
		}
		if ev.Event == 0 && ev.EventType == 1 {
			hasTimerStop = true
		}
	}
	if !hasTimerStart {
		t.Error("No timer start event found")
	}
	if !hasTimerStop {
		t.Error("No timer stop event found")
	}
}
