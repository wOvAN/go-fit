package fit

import (
	"os"
	"testing"
)

func TestMesgBroadcaster(t *testing.T) {
	f, err := os.Open("testdata/Activity.fit")
	if err != nil {
		t.Skipf("Skipping test, testdata not available: %v", err)
	}
	defer func() { _ = f.Close() }()

	broadcaster := NewMesgBroadcaster()

	recordCount := 0
	sessionCount := 0
	lapCount := 0

	broadcaster.AddRecordMesgListener(func(mesg *RecordMesg) {
		recordCount++
	})

	broadcaster.AddSessionMesgListener(func(mesg *SessionMesg) {
		sessionCount++
	})

	broadcaster.AddLapMesgListener(func(mesg *LapMesg) {
		lapCount++
	})

	decoder := NewDecoder(f).SetOptions(&DecoderOptions{EnableCRCCheck: false})
	broadcaster.ConnectToDecoder(decoder)

	_, err = decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	if recordCount == 0 {
		t.Error("Expected record messages, got 0")
	}
	if sessionCount == 0 {
		t.Error("Expected session messages, got 0")
	}
	if lapCount == 0 {
		t.Error("Expected lap messages, got 0")
	}

	t.Logf("Received %d records, %d sessions, %d laps via broadcaster", recordCount, sessionCount, lapCount)
}

func TestBufferedMesgBroadcaster(t *testing.T) {
	f, err := os.Open("testdata/Activity.fit")
	if err != nil {
		t.Skipf("Skipping test, testdata not available: %v", err)
	}
	defer func() { _ = f.Close() }()

	buffered := NewBufferedMesgBroadcaster()

	decoder := NewDecoder(f).SetOptions(&DecoderOptions{EnableCRCCheck: false})
	buffered.ConnectToDecoder(decoder)

	_, err = decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	// Verify buffered messages
	if buffered.FileId == nil {
		t.Error("Expected FileId message")
	}

	if buffered.Activity == nil {
		t.Error("Expected Activity message")
	}

	if len(buffered.Sessions) == 0 {
		t.Error("Expected Session messages")
	}

	if len(buffered.Laps) == 0 {
		t.Error("Expected Lap messages")
	}

	if len(buffered.Records) == 0 {
		t.Error("Expected Record messages")
	}

	if len(buffered.AllMessages) == 0 {
		t.Error("Expected AllMessages to be populated")
	}

	// Test helper methods
	if buffered.GetRecordCount() != len(buffered.Records) {
		t.Error("GetRecordCount mismatch")
	}

	if buffered.GetLapCount() != len(buffered.Laps) {
		t.Error("GetLapCount mismatch")
	}

	t.Logf("Buffered: %d records, %d sessions, %d laps, %d total messages",
		len(buffered.Records), len(buffered.Sessions), len(buffered.Laps), len(buffered.AllMessages))
	t.Logf("Sport: %v, SubSport: %v", buffered.GetSport(), buffered.GetSubSport())
	t.Logf("Distance: %.2f m, Time: %.2f s", buffered.GetTotalDistance(), buffered.GetTotalTimerTime())
}

func TestMesgBroadcasterGenericListener(t *testing.T) {
	f, err := os.Open("testdata/Activity.fit")
	if err != nil {
		t.Skipf("Skipping test, testdata not available: %v", err)
	}
	defer func() { _ = f.Close() }()

	broadcaster := NewMesgBroadcaster()

	mesgCount := 0
	mesgTypes := make(map[MesgNum]int)

	broadcaster.AddMesgListener(func(mesgNum MesgNum, mesg Message) {
		mesgCount++
		mesgTypes[mesgNum]++
	})

	decoder := NewDecoder(f).SetOptions(&DecoderOptions{EnableCRCCheck: false})
	broadcaster.ConnectToDecoder(decoder)

	_, err = decoder.Decode()
	if err != nil {
		t.Fatalf("Failed to decode: %v", err)
	}

	if mesgCount == 0 {
		t.Error("Expected messages via generic listener, got 0")
	}

	t.Logf("Received %d total messages, %d message types", mesgCount, len(mesgTypes))
	for mesgNum, count := range mesgTypes {
		t.Logf("  %s: %d", GetMesgNumName(mesgNum), count)
	}
}
