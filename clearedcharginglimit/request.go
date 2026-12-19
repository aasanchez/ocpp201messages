package clearedcharginglimit

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// requestSection is the section of Part 2 that defines
	// ClearedChargingLimitRequest.
	requestSection = "Messages 1.9.1"
	// requestChargingLimitSourceRule is the description of chargingLimitSource
	// in section 1.9.1.
	requestChargingLimitSourceRule = "Required. Source of the charging limit."
)

// RequestFields holds the fields of a ClearedChargingLimitRequest message
// (section 1.9.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// ChargingLimitSource is chargingLimitSource,
	// [types.ChargingLimitSourceEnumType], 1..1. Spec: "Required. Source of the
	// charging limit."
	ChargingLimitSource types.ChargingLimitSourceEnumType
	// EvseId is evseId, integer, 0..1. Spec: "Optional. EVSE Identifier."
	EvseId *types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 ClearedChargingLimitRequest message. Spec: "This
// contains the field definition of the ClearedChargingLimitRequest PDU sent by
// the Charging Station to the CSMS."
//
// Fields: chargingLimitSource ([types.ChargingLimitSourceEnumType], 1..1),
// evseId (integer, 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.9.1
// ClearedChargingLimitRequest.
type Request struct {
	chargingLimitSource types.ChargingLimitSourceEnumType
	evseId              *types.Integer
	customData          *types.CustomDataType
}

// NewRequest returns the ClearedChargingLimitRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - chargingLimitSource: required, and a value of
//     [types.ChargingLimitSourceEnumType] (section 3.11). The empty string
//     wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"chargingLimitSource",
			"ChargingLimitSourceEnumType",
			fields.ChargingLimitSource,
			requestChargingLimitSourceRule,
			requestSection,
			"Enumerations 3.11",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		chargingLimitSource: fields.ChargingLimitSource,
		evseId:              clone.Pointer(fields.EvseId),
		customData:          clone.Pointer(fields.CustomData),
	}, nil
}

// ChargingLimitSource returns chargingLimitSource (section 1.9.1): "Source of
// the charging limit."
func (r Request) ChargingLimitSource() types.ChargingLimitSourceEnumType {
	return r.chargingLimitSource
}

// EvseId returns a copy of evseId (section 1.9.1), or nil if the field is
// absent: "EVSE Identifier."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
