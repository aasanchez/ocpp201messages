package setchargingprofile

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a SetChargingProfileRequest message
// (section 1.51.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 1..1. Spec: "Required. For TxDefaultProfile an
	// evseId=0 applies the profile to each individual evse. For
	// ChargingStationMaxProfile and ChargingStationExternalConstraints an
	// evseId=0 contains an overal limit for the whole Charging Station."
	EvseId types.Integer
	// ChargingProfile is chargingProfile, [types.ChargingProfileType], 1..1.
	// Spec: "Required. The charging profile to be set at the Charging Station."
	ChargingProfile types.ChargingProfileType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 SetChargingProfileRequest message. Spec: "This
// contains the field definition of the SetChargingProfileRequest PDU sent by
// the CSMS to the Charging Station. The CSMS uses this message to send charging
// profiles to a Charging Station."
//
// Fields: evseId (integer, 1..1), chargingProfile ([types.ChargingProfileType],
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.51.1
// SetChargingProfileRequest.
type Request struct {
	evseId          types.Integer
	chargingProfile types.ChargingProfileType
	customData      *types.CustomDataType
}

// NewRequest returns the SetChargingProfileRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - chargingProfile: a value built by [types.NewChargingProfileType], not
//     the zero value ChargingProfileType{}, which breaks the rules of its
//     type.
//   - Every decimal of the message, also inside a class: at most six decimal
//     places. The message goes towards the Charging Station, and Part 2,
//     Generic, section 2.1.4 says: "The decimal sent towards the Charging
//     Station SHALL NOT have more than six decimal places." The Field is the
//     path of the decimal.
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Class(
			"chargingProfile",
			fields.ChargingProfile,
			types.NewChargingProfileType,
		),
		check.Decimals(fields),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:          fields.EvseId,
		chargingProfile: fields.ChargingProfile,
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns evseId (section 1.51.1): "For TxDefaultProfile an evseId=0
// applies the profile to each individual evse. For ChargingStationMaxProfile
// and ChargingStationExternalConstraints an evseId=0 contains an overal limit
// for the whole Charging Station."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ChargingProfile returns chargingProfile (section 1.51.1): "The charging
// profile to be set at the Charging Station."
func (r Request) ChargingProfile() types.ChargingProfileType {
	return r.chargingProfile
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
