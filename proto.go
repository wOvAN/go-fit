package fit

// LocalMesgNum extracts the local message number from a message header byte.
// For compressed timestamp headers, the local message number is in bits 5-6.
// For normal headers, it's in bits 0-3.
func LocalMesgNum(header byte) byte {
	if (header & HeaderTimeRecBit) != 0 {
		// Compressed timestamp header (bit 7 set): local mesg num in bits 5-6
		return (header & 0x60) >> HeaderTimeTypeShift
	}
	// Normal header: local mesg num in bits 0-3
	return header & 0x0F
}
