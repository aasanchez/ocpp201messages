package getcompositeschedule

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a GetCompositeScheduleRequest message
// (section 1.20.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Duration is duration, integer, 1..1. Spec: "Required. Length of the
	// requested schedule in seconds."
	Duration types.Integer
	// ChargingRateUnit is chargingRateUnit, [types.ChargingRateUnitEnumType],
	// 0..1. Spec: "Optional. Can be used to force a power or current profile."
	ChargingRateUnit *types.ChargingRateUnitEnumType
	// EvseId is evseId, integer, 1..1. Spec: "Required. The ID of the EVSE for
	// which the schedule is requested. When evseid=0, the Charging Station will
	// calculate the expected consumption for the grid connection."
	EvseId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 GetCompositeScheduleRequest message. Spec: "This
// contains the field definition of the GetCompositeScheduleRequest PDU sent by
// the CSMS to the Charging Station."
//
// Fields: duration (integer, 1..1), chargingRateUnit
// ([types.ChargingRateUnitEnumType], 0..1), evseId (integer, 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.20.1
// GetCompositeScheduleRequest.
type Request struct {
	duration         types.Integer
	chargingRateUnit *types.ChargingRateUnitEnumType
	evseId           types.Integer
	customData       *types.CustomDataType
}

// NewRequest returns the GetCompositeScheduleRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - chargingRateUnit: a value of [types.ChargingRateUnitEnumType] (section
//     3.15).
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalEnum(
			"chargingRateUnit",
			"ChargingRateUnitEnumType",
			fields.ChargingRateUnit,
			"Enumerations 3.15",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		duration:         fields.Duration,
		chargingRateUnit: clone.Pointer(fields.ChargingRateUnit),
		evseId:           fields.EvseId,
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// Duration returns duration (section 1.20.1): "Length of the requested schedule
// in seconds."
func (r Request) Duration() types.Integer {
	return r.duration
}

// ChargingRateUnit returns a copy of chargingRateUnit (section 1.20.1), or nil
// if the field is absent: "Can be used to force a power or current profile."
func (r Request) ChargingRateUnit() *types.ChargingRateUnitEnumType {
	return clone.Pointer(r.chargingRateUnit)
}

// EvseId returns evseId (section 1.20.1): "The ID of the EVSE for which the
// schedule is requested. When evseid=0, the Charging Station will calculate the
// expected consumption for the grid connection."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
