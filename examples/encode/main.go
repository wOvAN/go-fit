// Encode Example - Demonstrates how to create a FIT file
package main

import (
	"fmt"
	"os"
	"time"

	go_fit "github.com/wOvAN/go-fit"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: encode <output.fit>")
		os.Exit(1)
	}

	outputPath := os.Args[1]

	// Create the output file
	file, err := os.Create(outputPath)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = file.Close() }()

	// Create encoder
	encoder := go_fit.NewEncoder(file)

	// Open the file (writes header)
	if err := encoder.Open(); err != nil {
		fmt.Printf("Error opening encoder: %v\n", err)
		os.Exit(1)
	}

	// Get current time as FIT timestamp
	now := time.Now()
	timestamp := go_fit.NewDateTime(now)

	// Write File ID message (required as first message)
	fileId := &go_fit.FileIdMesg{
		Type:         go_fit.FileActivity,
		Manufacturer: go_fit.ManufacturerGarmin,
		Product:      0x0001,
		SerialNumber: 12345678,
		TimeCreated:  timestamp,
	}
	if err := encoder.Write(fileId); err != nil {
		fmt.Printf("Error writing file ID: %v\n", err)
		os.Exit(1)
	}

	// Write File Creator message
	fileCreator := &go_fit.FileCreatorMesg{
		SoftwareVersion: 100,
		HardwareVersion: 1,
	}
	if err := encoder.Write(fileCreator); err != nil {
		fmt.Printf("Error writing file creator: %v\n", err)
		os.Exit(1)
	}

	// Write Device Info message
	deviceInfo := &go_fit.DeviceInfoMesg{
		Timestamp:       timestamp,
		DeviceIndex:     0,
		DeviceType:      0, // local device
		Manufacturer:    go_fit.ManufacturerGarmin,
		SerialNumber:    12345678,
		Product:         0x0001,
		SoftwareVersion: 100,
	}
	if err := encoder.Write(deviceInfo); err != nil {
		fmt.Printf("Error writing device info: %v\n", err)
		os.Exit(1)
	}

	// Write start event
	startEvent := &go_fit.EventMesg{
		Timestamp:  timestamp,
		Event:      go_fit.EventTimer,
		EventType:  go_fit.EventTypeStart,
		EventGroup: 0,
	}
	if err := encoder.Write(startEvent); err != nil {
		fmt.Printf("Error writing start event: %v\n", err)
		os.Exit(1)
	}

	// Simulate a workout with record messages
	startLat := go_fit.DegreesToSemicircles(37.7749) // San Francisco
	startLon := go_fit.DegreesToSemicircles(-122.4194)

	var records []*go_fit.RecordMesg
	var totalDistance uint32 = 0
	var totalElapsed uint32 = 0

	// Create 60 record messages (1 minute of data at 1 second intervals)
	for i := range 60 {
		recTimestamp := timestamp + go_fit.DateTime(i)

		// Simulate movement (slight position change)
		latOffset := go_fit.DegreesToSemicircles(float64(i) * 0.00001)
		lonOffset := go_fit.DegreesToSemicircles(float64(i) * 0.00002)

		// Speed in mm/s (about 30 km/h = 8.33 m/s = 8333 mm/s)
		speed := uint16(8333)

		// Distance in cm (accumulating)
		totalDistance += 833 // ~8.33m per second
		totalElapsed += 1000 // 1000ms per record

		// Heart rate simulation (140-160 bpm)
		heartRate := uint8(140 + (i % 20))

		// Cadence simulation (80-100 rpm)
		cadence := uint8(80 + (i % 20))

		// Power simulation (200-250 watts)
		power := uint16(200 + (i % 50))

		// Altitude in scaled format: (altitude + 500) * 5
		// 100m = (100 + 500) * 5 = 3000
		altitude := uint16((100 + 500) * 5)

		record := &go_fit.RecordMesg{
			Timestamp:    recTimestamp,
			PositionLat:  startLat + latOffset,
			PositionLong: startLon + lonOffset,
			Altitude:     altitude,
			HeartRate:    heartRate,
			Cadence:      cadence,
			Distance:     totalDistance,
			Speed:        speed,
			Power:        power,
			Temperature:  20,
		}

		records = append(records, record)

		if err := encoder.Write(record); err != nil {
			fmt.Printf("Error writing record: %v\n", err)
			os.Exit(1)
		}
	}

	// Write stop event
	endTimestamp := timestamp + 60
	stopEvent := &go_fit.EventMesg{
		Timestamp:  endTimestamp,
		Event:      go_fit.EventTimer,
		EventType:  go_fit.EventTypeStop,
		EventGroup: 0,
	}
	if err := encoder.Write(stopEvent); err != nil {
		fmt.Printf("Error writing stop event: %v\n", err)
		os.Exit(1)
	}

	// Calculate averages for the lap/session
	var avgHeartRate, avgCadence uint8
	var avgPower, avgSpeed uint16
	var maxHeartRate, maxCadence uint8
	var maxPower, maxSpeed uint16

	for _, rec := range records {
		avgHeartRate += rec.HeartRate / uint8(len(records))
		avgCadence += rec.Cadence / uint8(len(records))
		avgPower += rec.Power / uint16(len(records))
		avgSpeed += rec.Speed / uint16(len(records))

		if rec.HeartRate > maxHeartRate {
			maxHeartRate = rec.HeartRate
		}
		if rec.Cadence > maxCadence {
			maxCadence = rec.Cadence
		}
		if rec.Power > maxPower {
			maxPower = rec.Power
		}
		if rec.Speed > maxSpeed {
			maxSpeed = rec.Speed
		}
	}

	// Write Lap message
	lap := &go_fit.LapMesg{
		MessageIndex:      0,
		Timestamp:         endTimestamp,
		Event:             go_fit.EventLap,
		EventType:         go_fit.EventTypeStop,
		StartTime:         timestamp,
		StartPositionLat:  startLat,
		StartPositionLong: startLon,
		EndPositionLat:    records[len(records)-1].PositionLat,
		EndPositionLong:   records[len(records)-1].PositionLong,
		TotalElapsedTime:  totalElapsed,
		TotalTimerTime:    totalElapsed,
		TotalDistance:     totalDistance,
		TotalCalories:     50,
		AvgSpeed:          avgSpeed,
		MaxSpeed:          maxSpeed,
		AvgHeartRate:      avgHeartRate,
		MaxHeartRate:      maxHeartRate,
		AvgCadence:        avgCadence,
		MaxCadence:        maxCadence,
		AvgPower:          avgPower,
		MaxPower:          maxPower,
		TotalAscent:       10,
		TotalDescent:      5,
		Intensity:         go_fit.IntensityActive,
		LapTrigger:        go_fit.LapTriggerSessionEnd,
		Sport:             go_fit.SportCycling,
	}
	if err := encoder.Write(lap); err != nil {
		fmt.Printf("Error writing lap: %v\n", err)
		os.Exit(1)
	}

	// Write Session message
	session := &go_fit.SessionMesg{
		MessageIndex:      0,
		Timestamp:         endTimestamp,
		Event:             go_fit.EventSession,
		EventType:         go_fit.EventTypeStop,
		StartTime:         timestamp,
		StartPositionLat:  startLat,
		StartPositionLong: startLon,
		Sport:             go_fit.SportCycling,
		SubSport:          go_fit.SubSportGeneric,
		TotalElapsedTime:  totalElapsed,
		TotalTimerTime:    totalElapsed,
		TotalDistance:     totalDistance,
		TotalCalories:     50,
		AvgSpeed:          avgSpeed,
		MaxSpeed:          maxSpeed,
		AvgHeartRate:      avgHeartRate,
		MaxHeartRate:      maxHeartRate,
		AvgCadence:        avgCadence,
		MaxCadence:        maxCadence,
		AvgPower:          avgPower,
		MaxPower:          maxPower,
		TotalAscent:       10,
		TotalDescent:      5,
		NumLaps:           1,
	}
	if err := encoder.Write(session); err != nil {
		fmt.Printf("Error writing session: %v\n", err)
		os.Exit(1)
	}

	// Write Activity message
	activity := &go_fit.ActivityMesg{
		Timestamp:      endTimestamp,
		TotalTimerTime: totalElapsed,
		NumSessions:    1,
		Type:           0, // manual
		Event:          go_fit.EventActivity,
		EventType:      go_fit.EventTypeStop,
		LocalTimestamp: go_fit.LocalDateTime(timestamp),
	}
	if err := encoder.Write(activity); err != nil {
		fmt.Printf("Error writing activity: %v\n", err)
		os.Exit(1)
	}

	// Close the file (updates header with data size and writes CRC)
	if err := encoder.Close(); err != nil {
		fmt.Printf("Error closing encoder: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully created FIT file: %s\n", outputPath)
	fmt.Printf("  Duration: 60 seconds\n")
	fmt.Printf("  Distance: %.2f km\n", float64(totalDistance)/100000.0)
	fmt.Printf("  Records: %d\n", len(records))
	fmt.Printf("  Sport: Cycling\n")
}
