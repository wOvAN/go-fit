// Package fit provides a full-featured implementation of the Garmin FIT SDK.
//
// The FIT (Flexible and Interoperable Data Transfer) protocol is used by Garmin
// and other fitness device manufacturers to store activity, workout, and other
// fitness-related data.
//
// Profile Version = 21.188.0
// Copyright 2025 Garmin International, Inc.
// Licensed under the Flexible and Interoperable Data Transfer (FIT) Protocol License
package fit

import (
	"math"
)

// Version constants
const (
	ProtocolVersionMajorShift = 4
	ProtocolVersionMajorMask  = 0x0F << ProtocolVersionMajorShift
	ProtocolVersionMinorMask  = 0x0F

	ProtocolVersion10  = 1 << ProtocolVersionMajorShift
	ProtocolVersion20  = 2 << ProtocolVersionMajorShift
	ProtocolVersionMax = ProtocolVersion20

	ProfileVersionMajor = 21
	ProfileVersionMinor = 188
	ProfileVersionScale = 1000
	ProfileVersion      = ProfileVersionMajor*ProfileVersionScale + ProfileVersionMinor
)

// File header constants
const (
	FileHeaderSize    = 14
	FileHeaderSizeOld = 12
	FileCRCSize       = 2
	HeaderDataType    = ".FIT"
)

// Record header constants
const (
	HeaderSize           = 1
	HeaderTimeRecBit     = 0x80
	HeaderTimeTypeMask   = 0x60
	HeaderTimeTypeShift  = 5
	HeaderTimeOffsetMask = 0x1F
	HeaderTypeDefBit     = 0x40
	HeaderDevDataBit     = 0x20
	HeaderTypeMask       = 0x0F
	MaxLocalMesgs        = HeaderTypeMask + 1
)

// Field number constants
const (
	FieldNumInvalid      = 0xFF
	FieldNumMessageIndex = 254
	FieldNumTimestamp    = 253
	FieldNumPartNumber   = 250
)

// BaseType represents the FIT base types
type BaseType uint8

const (
	BaseTypeEnum    BaseType = 0x00
	BaseTypeSint8   BaseType = 0x01
	BaseTypeUint8   BaseType = 0x02
	BaseTypeSint16  BaseType = 0x83
	BaseTypeUint16  BaseType = 0x84
	BaseTypeSint32  BaseType = 0x85
	BaseTypeUint32  BaseType = 0x86
	BaseTypeString  BaseType = 0x07
	BaseTypeFloat32 BaseType = 0x88
	BaseTypeFloat64 BaseType = 0x89
	BaseTypeUint8z  BaseType = 0x0A
	BaseTypeUint16z BaseType = 0x8B
	BaseTypeUint32z BaseType = 0x8C
	BaseTypeByte    BaseType = 0x0D
	BaseTypeSint64  BaseType = 0x8E
	BaseTypeUint64  BaseType = 0x8F
	BaseTypeUint64z BaseType = 0x90
)

const (
	BaseTypeNumMask    = 0x1F
	BaseTypeEndianFlag = 0x80
)

// BaseTypeInfo contains information about a base type
type BaseTypeInfo struct {
	Size    uint8
	Name    string
	Invalid uint64
	GoType  string
}

// BaseTypes maps base type numbers to their information
var BaseTypes = map[BaseType]BaseTypeInfo{
	BaseTypeEnum & BaseTypeNumMask:    {Size: 1, Name: "enum", Invalid: 0xFF, GoType: "uint8"},
	BaseTypeSint8 & BaseTypeNumMask:   {Size: 1, Name: "sint8", Invalid: 0x7F, GoType: "int8"},
	BaseTypeUint8 & BaseTypeNumMask:   {Size: 1, Name: "uint8", Invalid: 0xFF, GoType: "uint8"},
	BaseTypeSint16 & BaseTypeNumMask:  {Size: 2, Name: "sint16", Invalid: 0x7FFF, GoType: "int16"},
	BaseTypeUint16 & BaseTypeNumMask:  {Size: 2, Name: "uint16", Invalid: 0xFFFF, GoType: "uint16"},
	BaseTypeSint32 & BaseTypeNumMask:  {Size: 4, Name: "sint32", Invalid: 0x7FFFFFFF, GoType: "int32"},
	BaseTypeUint32 & BaseTypeNumMask:  {Size: 4, Name: "uint32", Invalid: 0xFFFFFFFF, GoType: "uint32"},
	BaseTypeString & BaseTypeNumMask:  {Size: 1, Name: "string", Invalid: 0x00, GoType: "string"},
	BaseTypeFloat32 & BaseTypeNumMask: {Size: 4, Name: "float32", Invalid: 0xFFFFFFFF, GoType: "float32"},
	BaseTypeFloat64 & BaseTypeNumMask: {Size: 8, Name: "float64", Invalid: 0xFFFFFFFFFFFFFFFF, GoType: "float64"},
	BaseTypeUint8z & BaseTypeNumMask:  {Size: 1, Name: "uint8z", Invalid: 0x00, GoType: "uint8"},
	BaseTypeUint16z & BaseTypeNumMask: {Size: 2, Name: "uint16z", Invalid: 0x0000, GoType: "uint16"},
	BaseTypeUint32z & BaseTypeNumMask: {Size: 4, Name: "uint32z", Invalid: 0x00000000, GoType: "uint32"},
	BaseTypeByte & BaseTypeNumMask:    {Size: 1, Name: "byte", Invalid: 0xFF, GoType: "byte"},
	BaseTypeSint64 & BaseTypeNumMask:  {Size: 8, Name: "sint64", Invalid: 0x7FFFFFFFFFFFFFFF, GoType: "int64"},
	BaseTypeUint64 & BaseTypeNumMask:  {Size: 8, Name: "uint64", Invalid: 0xFFFFFFFFFFFFFFFF, GoType: "uint64"},
	BaseTypeUint64z & BaseTypeNumMask: {Size: 8, Name: "uint64z", Invalid: 0x0000000000000000, GoType: "uint64"},
}

// Invalid values for each type
const (
	EnumInvalid    uint8   = 0xFF
	Sint8Invalid   int8    = 0x7F
	Uint8Invalid   uint8   = 0xFF
	Sint16Invalid  int16   = 0x7FFF
	Uint16Invalid  uint16  = 0xFFFF
	Sint32Invalid  int32   = 0x7FFFFFFF
	Uint32Invalid  uint32  = 0xFFFFFFFF
	Sint64Invalid  int64   = 0x7FFFFFFFFFFFFFFF
	Uint64Invalid  uint64  = 0xFFFFFFFFFFFFFFFF
	Float32Invalid float32 = math.MaxFloat32
	Float64Invalid float64 = math.MaxFloat64
	Uint8zInvalid  uint8   = 0x00
	Uint16zInvalid uint16  = 0x0000
	Uint32zInvalid uint32  = 0x00000000
	Uint64zInvalid uint64  = 0x0000000000000000
	ByteInvalid    byte    = 0xFF
)

// Endianness represents byte order
type Endianness uint8

const (
	LittleEndian Endianness = 0
	BigEndian    Endianness = 1
)

// Architecture constants
const (
	ArchEndianMask   = 0x01
	ArchEndianLittle = 0
	ArchEndianBig    = 1
)

// GetBaseTypeSize returns the size in bytes for a base type
func GetBaseTypeSize(baseType BaseType) uint8 {
	if info, ok := BaseTypes[baseType&BaseType(BaseTypeNumMask)]; ok {
		return info.Size
	}
	return 1
}

// IsBaseTypeNumeric returns true if the base type is numeric
func IsBaseTypeNumeric(baseType BaseType) bool {
	bt := baseType & BaseType(BaseTypeNumMask)
	return bt != BaseType(BaseTypeString&BaseTypeNumMask)
}

// GetBaseTypeInvalid returns the invalid value for a base type
func GetBaseTypeInvalid(baseType BaseType) uint64 {
	if info, ok := BaseTypes[baseType&BaseType(BaseTypeNumMask)]; ok {
		return info.Invalid
	}
	return 0xFF
}
