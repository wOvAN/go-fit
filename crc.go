package fit

// CRC table for FIT protocol CRC-16 calculation
var crcTable = [16]uint16{
	0x0000, 0xCC01, 0xD801, 0x1400, 0xF001, 0x3C00, 0x2800, 0xE401,
	0xA001, 0x6C00, 0x7800, 0xB401, 0x5000, 0x9C01, 0x8801, 0x4400,
}

// CRCCalculator computes CRC-16 checksums for FIT data
type CRCCalculator struct {
	crc uint16
}

// NewCRCCalculator creates a new CRC calculator initialized to 0
func NewCRCCalculator() *CRCCalculator {
	return &CRCCalculator{crc: 0}
}

// Reset resets the CRC to 0
func (c *CRCCalculator) Reset() {
	c.crc = 0
}

// Get returns the current CRC value
func (c *CRCCalculator) Get() uint16 {
	return c.crc
}

// AddByte adds a single byte to the CRC calculation
func (c *CRCCalculator) AddByte(b byte) uint16 {
	// Compute checksum of lower four bits of byte
	temp := crcTable[c.crc&0xF]
	c.crc = (c.crc >> 4) & 0x0FFF
	c.crc = c.crc ^ temp ^ crcTable[b&0xF]

	// Compute checksum of upper four bits of byte
	temp = crcTable[c.crc&0xF]
	c.crc = (c.crc >> 4) & 0x0FFF
	c.crc = c.crc ^ temp ^ crcTable[(b>>4)&0xF]

	return c.crc
}

// AddBytes adds multiple bytes to the CRC calculation
func (c *CRCCalculator) AddBytes(data []byte) uint16 {
	for _, b := range data {
		c.AddByte(b)
	}
	return c.crc
}

// CalculateCRC computes the CRC-16 of the given data
func CalculateCRC(data []byte) uint16 {
	calc := NewCRCCalculator()
	return calc.AddBytes(data)
}

// CalculateCRCRange computes the CRC-16 of a range within the data
func CalculateCRCRange(data []byte, start, end int) uint16 {
	if start < 0 || end > len(data) || start >= end {
		return 0
	}
	return CalculateCRC(data[start:end])
}
