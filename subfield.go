package fit

// Subfield represents a conditional interpretation of a field based on another field's value
type Subfield struct {
	Name       string
	Type       BaseType
	Scale      float64
	Offset     float64
	Units      string
	RefMaps    []SubfieldMap    // Reference field mappings (OR logic between maps)
	Components []FieldComponent // Components to expand from this subfield
}

// SubfieldMap maps a reference field value to activate a subfield
type SubfieldMap struct {
	RefFieldNum   uint8 // Field number to check
	RefFieldValue int64 // Value that activates this subfield
}

// FieldComponent represents a component that can be extracted from a field
type FieldComponent struct {
	FieldNum       uint8   // Target field number for the component
	Bits           uint8   // Number of bits for this component
	Scale          float64 // Scale factor
	Offset         float64 // Offset value
	Accumulate     bool    // Whether to accumulate values
	AccumulateBits uint8   // Bits for accumulation
}

// Constants for subfield handling
const (
	SubfieldIndexActiveSubfield = 65534 // Determine active subfield dynamically
	SubfieldIndexMainField      = 65535 // Use the main field (no subfield)
)

// FieldProfile contains profile information for a field
type FieldProfile struct {
	Num        uint8
	Name       string
	Type       BaseType
	Scale      float64
	Offset     float64
	Units      string
	Subfields  []Subfield
	Components []FieldComponent
}

// MesgProfile contains profile information for a message type
type MesgProfile struct {
	Num    MesgNum
	Name   string
	Fields map[uint8]FieldProfile
}

// Profile contains the complete FIT profile definition
type Profile struct {
	Messages map[MesgNum]MesgProfile
}

// CanMesgSupport checks if this subfield is active for the given message
func (s *Subfield) CanMesgSupport(getFieldValue func(fieldNum uint8) (int64, bool)) bool {
	for _, refMap := range s.RefMaps {
		if value, ok := getFieldValue(refMap.RefFieldNum); ok {
			if value == refMap.RefFieldValue {
				return true
			}
		}
	}
	return false
}

// GetActiveSubfieldIndex returns the index of the active subfield for a field
// Returns SubfieldIndexMainField if no subfield is active
func GetActiveSubfieldIndex(fieldProfile *FieldProfile, getFieldValue func(fieldNum uint8) (int64, bool)) int {
	if fieldProfile == nil || len(fieldProfile.Subfields) == 0 {
		return SubfieldIndexMainField
	}

	for i, subfield := range fieldProfile.Subfields {
		if subfield.CanMesgSupport(getFieldValue) {
			return i
		}
	}

	return SubfieldIndexMainField
}

// GetActiveSubfield returns the active subfield for a field, or nil if none
func GetActiveSubfield(fieldProfile *FieldProfile, getFieldValue func(fieldNum uint8) (int64, bool)) *Subfield {
	idx := GetActiveSubfieldIndex(fieldProfile, getFieldValue)
	if idx == SubfieldIndexMainField || idx >= len(fieldProfile.Subfields) {
		return nil
	}
	return &fieldProfile.Subfields[idx]
}

// GetScaleOffset returns the appropriate scale and offset for a field
// considering any active subfield
func GetScaleOffset(fieldProfile *FieldProfile, getFieldValue func(fieldNum uint8) (int64, bool)) (scale, offset float64) {
	subfield := GetActiveSubfield(fieldProfile, getFieldValue)
	if subfield != nil && subfield.Scale != 0 {
		return subfield.Scale, subfield.Offset
	}
	if fieldProfile.Scale != 0 {
		return fieldProfile.Scale, fieldProfile.Offset
	}
	return 1.0, 0.0
}

// GetComponents returns the components to expand for a field
// considering any active subfield
func GetComponents(fieldProfile *FieldProfile, getFieldValue func(fieldNum uint8) (int64, bool)) []FieldComponent {
	subfield := GetActiveSubfield(fieldProfile, getFieldValue)
	if subfield != nil && len(subfield.Components) > 0 {
		return subfield.Components
	}
	return fieldProfile.Components
}

// ExpandComponents expands a field value into component fields
// Returns a map of field number to expanded value
func ExpandComponents(value uint64, components []FieldComponent) map[uint8]float64 {
	result := make(map[uint8]float64)

	bitOffset := uint8(0)
	for _, comp := range components {
		// Extract bits for this component
		mask := uint64((1 << comp.Bits) - 1)
		compValue := (value >> bitOffset) & mask

		// Apply scale and offset
		scaledValue := float64(compValue)
		if comp.Scale != 0 {
			scaledValue = scaledValue / comp.Scale
		}
		scaledValue -= comp.Offset

		result[comp.FieldNum] = scaledValue
		bitOffset += comp.Bits
	}

	return result
}
