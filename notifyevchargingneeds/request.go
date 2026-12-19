package notifyevchargingneeds

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyEVChargingNeedsRequest.
	requestSection = "Messages 1.36.1"
	// requestEvseIdRule is the rule of evseId in section 1.36.1.
	requestEvseIdRule = "EvseId may not be 0."
	// requestEvseIdType is the type of evseId as the spec writes it.
	requestEvseIdType = "integer"
	// mainPowerMeter is the evseId that requestEvseIdRule does not allow.
	mainPowerMeter = 0
)

// RequestFields holds the fields of a NotifyEVChargingNeedsRequest message
// (section 1.36.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// MaxScheduleTuples is maxScheduleTuples, integer, 0..1. Spec: "Optional.
	// Contains the maximum schedule tuples the car supports per schedule."
	MaxScheduleTuples *types.Integer
	// EvseId is evseId, integer, 1..1. Spec: "Required. Defines the EVSE and
	// connector to which the EV is connected. EvseId may not be 0."
	EvseId types.Integer
	// ChargingNeeds is chargingNeeds, [types.ChargingNeedsType], 1..1. Spec:
	// "Required. The characteristics of the energy delivery required."
	ChargingNeeds types.ChargingNeedsType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 NotifyEVChargingNeedsRequest message. Spec: "The
// Charging Station uses this message to communicate the charging needs as
// calculated by the EV to the CSMS."
//
// Fields: maxScheduleTuples (integer, 0..1), evseId (integer, 1..1),
// chargingNeeds ([types.ChargingNeedsType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.36.1
// NotifyEVChargingNeedsRequest.
type Request struct {
	maxScheduleTuples *types.Integer
	evseId            types.Integer
	chargingNeeds     types.ChargingNeedsType
	customData        *types.CustomDataType
}

// NewRequest returns the NotifyEVChargingNeedsRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - chargingNeeds: a value built by [types.NewChargingNeedsType], not the
//     zero value ChargingNeedsType{}, which breaks the rules of its type.
//   - evseId: not 0: "EvseId may not be 0." The error wraps
//     [types.ErrInvalidValue].
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Class(
			"chargingNeeds",
			fields.ChargingNeeds,
			types.NewChargingNeedsType,
		),
		checkEvseId(fields.EvseId),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		maxScheduleTuples: clone.Pointer(fields.MaxScheduleTuples),
		evseId:            fields.EvseId,
		chargingNeeds:     fields.ChargingNeeds,
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// MaxScheduleTuples returns a copy of maxScheduleTuples (section 1.36.1), or
// nil if the field is absent: "Contains the maximum schedule tuples the car
// supports per schedule."
func (r Request) MaxScheduleTuples() *types.Integer {
	return clone.Pointer(r.maxScheduleTuples)
}

// EvseId returns evseId (section 1.36.1): "Defines the EVSE and connector to
// which the EV is connected. EvseId may not be 0."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ChargingNeeds returns chargingNeeds (section 1.36.1): "The characteristics of
// the energy delivery required."
func (r Request) ChargingNeeds() types.ChargingNeedsType {
	return r.chargingNeeds
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}

// checkEvseId returns a [*types.ValidationError] when evseId is 0 (section
// 1.36.1).
func checkEvseId(evseId types.Integer) error {
	if evseId.Value() != mainPowerMeter {
		return nil
	}

	return check.Invalid(
		"evseId",
		requestEvseIdType,
		evseId.String(),
		requestEvseIdRule,
		requestSection,
	)
}
