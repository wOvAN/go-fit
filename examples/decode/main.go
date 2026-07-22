// Decode Example - Demonstrates how to decode a FIT file
package main

import (
	"fmt"
	"os"

	go_fit "github.com/wOvAN/go-fit"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: decode <file.fit>")
		os.Exit(1)
	}

	filePath := os.Args[1]

	// Open the FIT file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = file.Close() }()

	// Create decoder with options
	decoder := go_fit.NewDecoder(file)

	// Decode the entire file
	fitFile, err := decoder.Decode()
	if err != nil {
		fmt.Printf("Error decoding file: %v\n", err)
		os.Exit(1)
	}

	// Print file header information
	fmt.Printf("FIT File: %s\n", filePath)
	fmt.Printf("Protocol Version: %d.%d\n",
		fitFile.Header.ProtocolVersion>>4,
		fitFile.Header.ProtocolVersion&0x0F)
	fmt.Printf("Profile Version: %d.%d\n",
		fitFile.Header.ProfileVersion/100,
		fitFile.Header.ProfileVersion%100)
	fmt.Printf("Data Size: %d bytes\n", fitFile.Header.DataSize)
	fmt.Println()

	// Print file ID information
	if fitFile.FileId != nil {
		fileId := fitFile.FileId
		fmt.Println("=== File ID ===")
		fmt.Printf("  Type: %s\n", go_fit.FileNames[fileId.Type])
		if fileId.Manufacturer != 0xFFFF {
			name, ok := go_fit.ManufacturerNames[fileId.Manufacturer]
			if ok {
				fmt.Printf("  Manufacturer: %s\n", name)
			} else {
				fmt.Printf("  Manufacturer: %d\n", fileId.Manufacturer)
			}
		}
		if fileId.Product != 0xFFFF {
			fmt.Printf("  Product: %d\n", fileId.Product)
		}
		if fileId.SerialNumber != 0 {
			fmt.Printf("  Serial Number: %d\n", fileId.SerialNumber)
		}
		if fileId.TimeCreated != 0 {
			fmt.Printf("  Time Created: %s\n", fileId.TimeCreated.Time())
		}
		fmt.Println()
	}

	// Print activity information
	for _, activity := range fitFile.Activities {
		fmt.Println("=== Activity ===")
		if activity.Timestamp != 0 {
			fmt.Printf("  Timestamp: %s\n", activity.Timestamp.Time())
		}
		if activity.TotalTimerTime != 0xFFFFFFFF {
			fmt.Printf("  Total Timer Time: %s\n",
				go_fit.FormatDuration(float64(activity.TotalTimerTime)/1000.0))
		}
		if activity.NumSessions != 0xFFFF {
			fmt.Printf("  Num Sessions: %d\n", activity.NumSessions)
		}
		fmt.Println()
	}

	// Print session summaries
	for i, session := range fitFile.Sessions {
		fmt.Printf("=== Session %d ===\n", i+1)

		// Sport
		if session.Sport != 0xFF {
			sportName, ok := go_fit.SportNames[session.Sport]
			if ok {
				fmt.Printf("  Sport: %s\n", sportName)
			} else {
				fmt.Printf("  Sport: %d\n", session.Sport)
			}
		}

		// Sub sport
		if session.SubSport != 0xFF {
			subSportName, ok := go_fit.SubSportNames[session.SubSport]
			if ok {
				fmt.Printf("  Sub Sport: %s\n", subSportName)
			}
		}

		// Time
		if session.StartTime != 0 {
			fmt.Printf("  Start Time: %s\n", session.StartTime.Time())
		}
		if session.TotalElapsedTime != 0xFFFFFFFF {
			fmt.Printf("  Elapsed Time: %s\n",
				go_fit.FormatDuration(float64(session.TotalElapsedTime)/1000.0))
		}
		if session.TotalTimerTime != 0xFFFFFFFF {
			fmt.Printf("  Moving Time: %s\n",
				go_fit.FormatDuration(float64(session.TotalTimerTime)/1000.0))
		}

		// Distance
		if session.TotalDistance != 0xFFFFFFFF {
			distanceKm := float64(session.TotalDistance) / 100000.0
			fmt.Printf("  Distance: %.2f km (%.2f mi)\n",
				distanceKm, distanceKm*0.621371)
		}

		// Speed
		if session.AvgSpeed != 0xFFFF {
			avgSpeedMps := float64(session.AvgSpeed) / 1000.0
			avgSpeedKph := avgSpeedMps * 3.6
			fmt.Printf("  Avg Speed: %.2f km/h (%.2f mph)\n",
				avgSpeedKph, avgSpeedKph*0.621371)
		}
		if session.MaxSpeed != 0xFFFF {
			maxSpeedMps := float64(session.MaxSpeed) / 1000.0
			maxSpeedKph := maxSpeedMps * 3.6
			fmt.Printf("  Max Speed: %.2f km/h (%.2f mph)\n",
				maxSpeedKph, maxSpeedKph*0.621371)
		}

		// Heart Rate
		if session.AvgHeartRate != 0xFF {
			fmt.Printf("  Avg Heart Rate: %d bpm\n", session.AvgHeartRate)
		}
		if session.MaxHeartRate != 0xFF {
			fmt.Printf("  Max Heart Rate: %d bpm\n", session.MaxHeartRate)
		}

		// Cadence
		if session.AvgCadence != 0xFF {
			fmt.Printf("  Avg Cadence: %d rpm\n", session.AvgCadence)
		}
		if session.MaxCadence != 0xFF {
			fmt.Printf("  Max Cadence: %d rpm\n", session.MaxCadence)
		}

		// Power
		if session.AvgPower != 0xFFFF {
			fmt.Printf("  Avg Power: %d W\n", session.AvgPower)
		}
		if session.MaxPower != 0xFFFF {
			fmt.Printf("  Max Power: %d W\n", session.MaxPower)
		}

		// Calories
		if session.TotalCalories != 0xFFFF {
			fmt.Printf("  Calories: %d kcal\n", session.TotalCalories)
		}

		// Elevation
		if session.TotalAscent != 0xFFFF {
			fmt.Printf("  Total Ascent: %d m (%d ft)\n",
				session.TotalAscent, int(float64(session.TotalAscent)*3.28084))
		}
		if session.TotalDescent != 0xFFFF {
			fmt.Printf("  Total Descent: %d m (%d ft)\n",
				session.TotalDescent, int(float64(session.TotalDescent)*3.28084))
		}

		// Laps
		if session.NumLaps != 0xFFFF {
			fmt.Printf("  Num Laps: %d\n", session.NumLaps)
		}

		// Start position
		if session.StartPositionLat != 0x7FFFFFFF && session.StartPositionLong != 0x7FFFFFFF {
			lat := go_fit.SemicirclesToDegrees(session.StartPositionLat)
			lon := go_fit.SemicirclesToDegrees(session.StartPositionLong)
			fmt.Printf("  Start Position: %.6f, %.6f\n", lat, lon)
		}

		fmt.Println()
	}

	// Print lap summaries
	fmt.Printf("=== Laps (%d total) ===\n", len(fitFile.Laps))
	for i, lap := range fitFile.Laps {
		fmt.Printf("  Lap %d:", i+1)

		if lap.TotalTimerTime != 0xFFFFFFFF {
			fmt.Printf(" Time: %s",
				go_fit.FormatDuration(float64(lap.TotalTimerTime)/1000.0))
		}
		if lap.TotalDistance != 0xFFFFFFFF {
			distanceKm := float64(lap.TotalDistance) / 100000.0
			fmt.Printf(" | Distance: %.2f km", distanceKm)
		}
		if lap.AvgHeartRate != 0xFF {
			fmt.Printf(" | Avg HR: %d", lap.AvgHeartRate)
		}
		if lap.AvgPower != 0xFFFF {
			fmt.Printf(" | Avg Power: %d W", lap.AvgPower)
		}
		fmt.Println()
	}
	fmt.Println()

	// Print record count and sample data
	fmt.Printf("=== Records (%d total) ===\n", len(fitFile.Records))
	if len(fitFile.Records) > 0 {
		// Show first and last records
		printRecord("First", fitFile.Records[0])
		if len(fitFile.Records) > 1 {
			printRecord("Last", fitFile.Records[len(fitFile.Records)-1])
		}
	}
	fmt.Println()

	// Print events
	if len(fitFile.Events) > 0 {
		fmt.Printf("=== Events (%d total) ===\n", len(fitFile.Events))
		for _, event := range fitFile.Events {
			eventName, ok := go_fit.EventNames[event.Event]
			if !ok {
				eventName = fmt.Sprintf("Event %d", event.Event)
			}
			eventTypeName, ok := go_fit.EventTypeNames[event.EventType]
			if !ok {
				eventTypeName = fmt.Sprintf("Type %d", event.EventType)
			}
			fmt.Printf("  %s: %s (%s)\n",
				event.Timestamp.Time().Format("15:04:05"),
				eventName, eventTypeName)
		}
		fmt.Println()
	}

	// Print HRV data if present
	if len(fitFile.Hrvs) > 0 {
		fmt.Printf("=== HRV Data (%d messages) ===\n", len(fitFile.Hrvs))
		totalIntervals := 0
		for _, hrv := range fitFile.Hrvs {
			totalIntervals += len(hrv.Time)
		}
		fmt.Printf("  Total RR intervals: %d\n", totalIntervals)
		fmt.Println()
	}

	// Print device info
	if len(fitFile.DeviceInfos) > 0 {
		fmt.Printf("=== Device Info (%d devices) ===\n", len(fitFile.DeviceInfos))
		for _, device := range fitFile.DeviceInfos {
			fmt.Printf("  Device Index %d:", device.DeviceIndex)
			if device.Manufacturer != 0xFFFF {
				name, ok := go_fit.ManufacturerNames[device.Manufacturer]
				if ok {
					fmt.Printf(" %s", name)
				} else {
					fmt.Printf(" Manufacturer %d", device.Manufacturer)
				}
			}
			if device.Product != 0xFFFF {
				fmt.Printf(" (Product %d)", device.Product)
			}
			if device.SerialNumber != 0 {
				fmt.Printf(" SN: %d", device.SerialNumber)
			}
			fmt.Println()
		}
		fmt.Println()
	}

	// Print generic messages for unsupported types
	if len(fitFile.UnknownMessages) > 0 {
		mesgCounts := make(map[go_fit.MesgNum]int)
		for _, mesg := range fitFile.UnknownMessages {
			mesgCounts[mesg.MesgNum]++
		}

		fmt.Printf("=== Other Messages ===\n")
		for mesgNum, count := range mesgCounts {
			name, ok := go_fit.MesgNumNames[mesgNum]
			if !ok {
				name = fmt.Sprintf("Message %d", mesgNum)
			}
			fmt.Printf("  %s: %d\n", name, count)
		}
		fmt.Println()
	}
}

func printRecord(label string, rec *go_fit.RecordMesg) {
	fmt.Printf("  %s Record:", label)

	if rec.Timestamp != 0 {
		fmt.Printf(" Time: %s", rec.Timestamp.Time().Format("15:04:05"))
	}

	if rec.PositionLat != 0x7FFFFFFF && rec.PositionLong != 0x7FFFFFFF {
		lat := go_fit.SemicirclesToDegrees(rec.PositionLat)
		lon := go_fit.SemicirclesToDegrees(rec.PositionLong)
		fmt.Printf(" | Pos: %.5f, %.5f", lat, lon)
	}

	if rec.Altitude != 0xFFFF {
		// Altitude is scaled: actual = (raw / 5) - 500
		altitudeM := (float64(rec.Altitude) / 5.0) - 500.0
		fmt.Printf(" | Alt: %.0f m", altitudeM)
	}

	if rec.HeartRate != 0xFF {
		fmt.Printf(" | HR: %d", rec.HeartRate)
	}

	if rec.Cadence != 0xFF {
		fmt.Printf(" | Cad: %d", rec.Cadence)
	}

	if rec.Power != 0xFFFF {
		fmt.Printf(" | Power: %d W", rec.Power)
	}

	if rec.Speed != 0xFFFF {
		speedMps := float64(rec.Speed) / 1000.0
		speedKph := speedMps * 3.6
		fmt.Printf(" | Speed: %.1f km/h", speedKph)
	}

	if rec.Distance != 0xFFFFFFFF {
		distanceKm := float64(rec.Distance) / 100000.0
		fmt.Printf(" | Dist: %.2f km", distanceKm)
	}

	fmt.Println()
}
