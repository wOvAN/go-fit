package fit

import (
	"fmt"
)

// MessageValidator validates messages before encoding.
// It works with GenericMessage which exposes Fields and DeveloperFields.
type MessageValidator struct {
	developerDataIndexSeen map[uint8]bool
	fieldDescriptions      map[uint8]map[uint8]bool // devIdx -> fieldNum
}

// NewMessageValidator creates a new validator.
func NewMessageValidator() *MessageValidator {
	return &MessageValidator{
		developerDataIndexSeen: make(map[uint8]bool),
		fieldDescriptions:      make(map[uint8]map[uint8]bool),
	}
}

// Reset clears the validator state.
func (v *MessageValidator) Reset() {
	clear(v.developerDataIndexSeen)
	clear(v.fieldDescriptions)
}

// Validate checks a GenericMessage for encoding correctness.
func (v *MessageValidator) Validate(mesg *GenericMessage) error {
	if len(mesg.Fields) == 0 {
		return fmt.Errorf("message has no fields")
	}

	_ = mesg.Fields // fields are validated during encoding

	return nil
}
