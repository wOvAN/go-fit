package fit

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

// Common errors
var (
	ErrEndOfStream      = errors.New("end of stream reached")
	ErrInvalidData      = errors.New("invalid data")
	ErrBufferTooSmall   = errors.New("buffer too small")
	ErrSeekNotSupported = errors.New("seek not supported")
)

// StreamReader provides methods for reading binary data from a stream
type StreamReader struct {
	reader        io.Reader
	seeker        io.Seeker
	position      int64
	length        int64
	crcCalculator *CRCCalculator
	endianness    Endianness
}

// NewStreamReader creates a new stream reader from an io.Reader
func NewStreamReader(r io.Reader) *StreamReader {
	sr := &StreamReader{
		reader:     r,
		endianness: LittleEndian,
		position:   0,
		length:     -1,
	}

	// Check if reader supports seeking
	if seeker, ok := r.(io.Seeker); ok {
		sr.seeker = seeker
		// Get length
		current, _ := seeker.Seek(0, io.SeekCurrent)
		end, err := seeker.Seek(0, io.SeekEnd)
		if err == nil {
			sr.length = end
		}
		_, _ = seeker.Seek(current, io.SeekStart)
	}

	return sr
}

// SetCRCCalculator sets the CRC calculator for tracking CRC during reads
func (sr *StreamReader) SetCRCCalculator(calc *CRCCalculator) {
	sr.crcCalculator = calc
}

// SetEndianness sets the byte order for multi-byte reads
func (sr *StreamReader) SetEndianness(e Endianness) {
	sr.endianness = e
}

// GetEndianness returns the current byte order
func (sr *StreamReader) GetEndianness() Endianness {
	return sr.endianness
}

// Position returns the current position in the stream
func (sr *StreamReader) Position() int64 {
	return sr.position
}

// Length returns the length of the stream, or -1 if unknown
func (sr *StreamReader) Length() int64 {
	return sr.length
}

// Remaining returns the number of bytes remaining, or -1 if unknown
func (sr *StreamReader) Remaining() int64 {
	if sr.length < 0 {
		return -1
	}
	return sr.length - sr.position
}

// Seek moves to a position in the stream
func (sr *StreamReader) Seek(offset int64, whence int) (int64, error) {
	if sr.seeker == nil {
		return sr.position, ErrSeekNotSupported
	}
	pos, err := sr.seeker.Seek(offset, whence)
	if err == nil {
		sr.position = pos
	}
	return pos, err
}

// ReadByte reads a single byte from the stream
func (sr *StreamReader) ReadByte() (byte, error) {
	var buf [1]byte
	n, err := sr.reader.Read(buf[:])
	if err != nil {
		return 0, err
	}
	if n != 1 {
		return 0, ErrEndOfStream
	}
	sr.position++
	if sr.crcCalculator != nil {
		sr.crcCalculator.AddByte(buf[0])
	}
	return buf[0], nil
}

// PeekByte reads a byte without advancing the position (requires seeking)
func (sr *StreamReader) PeekByte() (byte, error) {
	if sr.seeker == nil {
		return 0, ErrSeekNotSupported
	}
	b, err := sr.ReadByte()
	if err != nil {
		return 0, err
	}
	sr.position--
	_, _ = sr.seeker.Seek(sr.position, io.SeekStart)
	return b, nil
}

// ReadBytes reads n bytes from the stream
func (sr *StreamReader) ReadBytes(n int) ([]byte, error) {
	buf := make([]byte, n)
	read, err := io.ReadFull(sr.reader, buf)
	if err != nil {
		return nil, err
	}
	sr.position += int64(read)
	if sr.crcCalculator != nil {
		sr.crcCalculator.AddBytes(buf)
	}
	return buf, nil
}

// ReadUint8 reads an unsigned 8-bit integer
func (sr *StreamReader) ReadUint8() (uint8, error) {
	b, err := sr.ReadByte()
	return uint8(b), err
}

// ReadInt8 reads a signed 8-bit integer
func (sr *StreamReader) ReadInt8() (int8, error) {
	b, err := sr.ReadByte()
	return int8(b), err
}

// ReadUint16 reads an unsigned 16-bit integer
func (sr *StreamReader) ReadUint16() (uint16, error) {
	buf, err := sr.ReadBytes(2)
	if err != nil {
		return 0, err
	}
	if sr.endianness == BigEndian {
		return binary.BigEndian.Uint16(buf), nil
	}
	return binary.LittleEndian.Uint16(buf), nil
}

// ReadInt16 reads a signed 16-bit integer
func (sr *StreamReader) ReadInt16() (int16, error) {
	v, err := sr.ReadUint16()
	return int16(v), err
}

// ReadUint32 reads an unsigned 32-bit integer
func (sr *StreamReader) ReadUint32() (uint32, error) {
	buf, err := sr.ReadBytes(4)
	if err != nil {
		return 0, err
	}
	if sr.endianness == BigEndian {
		return binary.BigEndian.Uint32(buf), nil
	}
	return binary.LittleEndian.Uint32(buf), nil
}

// ReadInt32 reads a signed 32-bit integer
func (sr *StreamReader) ReadInt32() (int32, error) {
	v, err := sr.ReadUint32()
	return int32(v), err
}

// ReadUint64 reads an unsigned 64-bit integer
func (sr *StreamReader) ReadUint64() (uint64, error) {
	buf, err := sr.ReadBytes(8)
	if err != nil {
		return 0, err
	}
	if sr.endianness == BigEndian {
		return binary.BigEndian.Uint64(buf), nil
	}
	return binary.LittleEndian.Uint64(buf), nil
}

// ReadInt64 reads a signed 64-bit integer
func (sr *StreamReader) ReadInt64() (int64, error) {
	v, err := sr.ReadUint64()
	return int64(v), err
}

// ReadFloat32 reads a 32-bit floating point number
func (sr *StreamReader) ReadFloat32() (float32, error) {
	v, err := sr.ReadUint32()
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(v), nil
}

// ReadFloat64 reads a 64-bit floating point number
func (sr *StreamReader) ReadFloat64() (float64, error) {
	v, err := sr.ReadUint64()
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(v), nil
}

// ReadString reads a null-terminated string of the given length
func (sr *StreamReader) ReadString(length int) (string, error) {
	buf, err := sr.ReadBytes(length)
	if err != nil {
		return "", err
	}
	// Find null terminator
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i]), nil
		}
	}
	return string(buf), nil
}

// ReadValue reads a value based on the base type
func (sr *StreamReader) ReadValue(baseType BaseType, size uint8) (any, error) {
	bt := baseType & BaseType(BaseTypeNumMask)
	typeInfo := BaseTypes[bt]

	// Handle case where type is not found in map (size would be 0)
	if typeInfo.Size == 0 {
		return sr.ReadBytes(int(size))
	}

	numElements := int(size) / int(typeInfo.Size)

	switch bt {
	case BaseTypeEnum & BaseTypeNumMask, BaseTypeUint8 & BaseTypeNumMask, BaseTypeUint8z & BaseTypeNumMask, BaseTypeByte & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadUint8()
		}
		return sr.ReadBytes(int(size))

	case BaseTypeSint8 & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadInt8()
		}
		buf, err := sr.ReadBytes(int(size))
		if err != nil {
			return nil, err
		}
		result := make([]int8, numElements)
		for i := range numElements {
			result[i] = int8(buf[i])
		}
		return result, nil

	case BaseTypeUint16 & BaseTypeNumMask, BaseTypeUint16z & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadUint16()
		}
		result := make([]uint16, numElements)
		for i := range numElements {
			v, err := sr.ReadUint16()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeSint16 & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadInt16()
		}
		result := make([]int16, numElements)
		for i := range numElements {
			v, err := sr.ReadInt16()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeUint32 & BaseTypeNumMask, BaseTypeUint32z & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadUint32()
		}
		result := make([]uint32, numElements)
		for i := range numElements {
			v, err := sr.ReadUint32()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeSint32 & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadInt32()
		}
		result := make([]int32, numElements)
		for i := range numElements {
			v, err := sr.ReadInt32()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeUint64 & BaseTypeNumMask, BaseTypeUint64z & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadUint64()
		}
		result := make([]uint64, numElements)
		for i := range numElements {
			v, err := sr.ReadUint64()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeSint64 & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadInt64()
		}
		result := make([]int64, numElements)
		for i := range numElements {
			v, err := sr.ReadInt64()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeFloat32 & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadFloat32()
		}
		result := make([]float32, numElements)
		for i := range numElements {
			v, err := sr.ReadFloat32()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeFloat64 & BaseTypeNumMask:
		if numElements == 1 {
			return sr.ReadFloat64()
		}
		result := make([]float64, numElements)
		for i := range numElements {
			v, err := sr.ReadFloat64()
			if err != nil {
				return nil, err
			}
			result[i] = v
		}
		return result, nil

	case BaseTypeString & BaseTypeNumMask:
		return sr.ReadString(int(size))

	default:
		return sr.ReadBytes(int(size))
	}
}
