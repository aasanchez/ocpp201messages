package getchargingprofiles

import (
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a GetChargingProfilesRequest message
// (section 1.19.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. Reference
	// identification that is to be used by the Charging Station in the
	// ReportChargingProfilesRequest when provided."
	RequestId types.Integer
	// EvseId is evseId, integer, 0..1. Spec: "Optional. For which EVSE
	// installed charging profiles SHALL be reported. If 0, only charging
	// profiles installed on the Charging Station itself (the grid connection)
	// SHALL be reported. If omitted, all installed charging profiles SHALL be
	// reported. Reported charging profiles SHALL match the criteria in field
	// chargingProfile."
	EvseId *types.Integer
	// ChargingProfile is chargingProfile, [types.ChargingProfileCriterionType],
	// 1..1. Spec: "Required. Specifies the charging profile."
	ChargingProfile types.ChargingProfileCriterionType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 GetChargingProfilesRequest message. Spec: "The
// message GetChargingProfilesRequest can be used by the CSMS to request
// installed charging profiles from the Charging Station. The charging profiles
// will then be reported by the Charging Station via
// ReportChargingProfilesRequest messages."
//
// Fields: requestId (integer, 1..1), evseId (integer, 0..1), chargingProfile
// ([types.ChargingProfileCriterionType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.19.1
// GetChargingProfilesRequest.
type Request struct {
	requestId       types.Integer
	evseId          *types.Integer
	chargingProfile types.ChargingProfileCriterionType
	customData      *types.CustomDataType
}

// NewRequest returns the GetChargingProfilesRequest message with the given
// fields. Section 1.19.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp201types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		requestId:       fields.RequestId,
		evseId:          clone.Pointer(fields.EvseId),
		chargingProfile: fields.ChargingProfile,
		customData:      clone.Pointer(fields.CustomData),
	}
}

// RequestId returns requestId (section 1.19.1): "Reference identification that
// is to be used by the Charging Station in the ReportChargingProfilesRequest
// when provided."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// EvseId returns a copy of evseId (section 1.19.1), or nil if the field is
// absent: "For which EVSE installed charging profiles SHALL be reported. If 0,
// only charging profiles installed on the Charging Station itself (the grid
// connection) SHALL be reported. If omitted, all installed charging profiles
// SHALL be reported. Reported charging profiles SHALL match the criteria in
// field chargingProfile."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// ChargingProfile returns chargingProfile (section 1.19.1): "Specifies the
// charging profile."
func (r Request) ChargingProfile() types.ChargingProfileCriterionType {
	return r.chargingProfile
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
