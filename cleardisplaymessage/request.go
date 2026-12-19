package cleardisplaymessage

import (
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a ClearDisplayMessageRequest message
// (section 1.8.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Id of the message that SHALL be
	// removed from the Charging Station."
	Id types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 ClearDisplayMessageRequest message. Spec: "This
// contains the field definition of the ClearDisplayMessageRequest PDU sent by
// the CSMS to the Charging Station. The CSMS asks the Charging Station to clear
// a display message that has been configured in the Charging Station to be
// cleared/removed. See also O05 - Clear a Display Message."
//
// Fields: id (integer, 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.8.1
// ClearDisplayMessageRequest.
type Request struct {
	id         types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the ClearDisplayMessageRequest message with the given
// fields. Section 1.8.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp201types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		id:         fields.Id,
		customData: clone.Pointer(fields.CustomData),
	}
}

// Id returns id (section 1.8.1): "Id of the message that SHALL be removed from
// the Charging Station."
func (r Request) Id() types.Integer {
	return r.id
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
