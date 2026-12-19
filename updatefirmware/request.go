package updatefirmware

import (
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of an UpdateFirmwareRequest message (section
// 1.64.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Retries is retries, integer, 0..1. Spec: "Optional. This specifies how
	// many times the Charging Station must retry to download the firmware
	// before giving up. If this field is not present, it is left to Charging
	// Station to decide how many times it wants to retry. If the value is 0, it
	// means: no retries."
	Retries *types.Integer
	// RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The
	// interval in seconds after which a retry may be attempted. If this field
	// is not present, it is left to Charging Station to decide how long to wait
	// between attempts."
	RetryInterval *types.Integer
	// RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this
	// request"
	RequestId types.Integer
	// Firmware is firmware, [types.FirmwareType], 1..1. Spec: "Required.
	// Specifies the firmware to be updated on the Charging Station."
	Firmware types.FirmwareType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 UpdateFirmwareRequest message. Spec: "This contains
// the field definition of the UpdateFirmwareRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: retries (integer, 0..1), retryInterval (integer, 0..1), requestId
// (integer, 1..1), firmware ([types.FirmwareType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.64.1
// UpdateFirmwareRequest.
type Request struct {
	retries       *types.Integer
	retryInterval *types.Integer
	requestId     types.Integer
	firmware      types.FirmwareType
	customData    *types.CustomDataType
}

// NewRequest returns the UpdateFirmwareRequest message with the given fields.
// Section 1.64.1 states no rule beyond the rules of the field types, which
// their constructors in ocpp201types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		retries:       clone.Pointer(fields.Retries),
		retryInterval: clone.Pointer(fields.RetryInterval),
		requestId:     fields.RequestId,
		firmware:      fields.Firmware,
		customData:    clone.Pointer(fields.CustomData),
	}
}

// Retries returns a copy of retries (section 1.64.1), or nil if the field is
// absent: "This specifies how many times the Charging Station must retry to
// download the firmware before giving up. If this field is not present, it is
// left to Charging Station to decide how many times it wants to retry. If the
// value is 0, it means: no retries."
func (r Request) Retries() *types.Integer {
	return clone.Pointer(r.retries)
}

// RetryInterval returns a copy of retryInterval (section 1.64.1), or nil if the
// field is absent: "The interval in seconds after which a retry may be
// attempted. If this field is not present, it is left to Charging Station to
// decide how long to wait between attempts."
func (r Request) RetryInterval() *types.Integer {
	return clone.Pointer(r.retryInterval)
}

// RequestId returns requestId (section 1.64.1): "The Id of this request"
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Firmware returns firmware (section 1.64.1): "Specifies the firmware to be
// updated on the Charging Station."
func (r Request) Firmware() types.FirmwareType {
	return r.firmware
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
