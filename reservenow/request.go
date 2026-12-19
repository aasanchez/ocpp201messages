package reservenow

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a ReserveNowRequest message (section
// 1.47.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Id of reservation."
	Id types.Integer
	// ExpiryDateTime is expiryDateTime, dateTime, 1..1. Spec: "Required. Date
	// and time at which the reservation expires."
	ExpiryDateTime types.DateTime
	// ConnectorType is connectorType, [types.ConnectorEnumType], 0..1. Spec:
	// "Optional. This field specifies the connector type."
	ConnectorType *types.ConnectorEnumType
	// EvseId is evseId, integer, 0..1. Spec: "Optional. This contains ID of the
	// evse to be reserved."
	EvseId *types.Integer
	// IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. The
	// identifier for which the reservation is made."
	IdToken types.IdTokenType
	// GroupIdToken is groupIdToken, [types.IdTokenType], 0..1. Spec: "Optional.
	// The group identifier for which the reservation is made."
	GroupIdToken *types.IdTokenType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 ReserveNowRequest message. Spec: "This contains the
// field definition of the ReserveNowRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: id (integer, 1..1), expiryDateTime (dateTime, 1..1), connectorType
// ([types.ConnectorEnumType], 0..1), evseId (integer, 0..1), idToken
// ([types.IdTokenType], 1..1), groupIdToken ([types.IdTokenType], 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.47.1
// ReserveNowRequest.
type Request struct {
	id             types.Integer
	expiryDateTime types.DateTime
	connectorType  *types.ConnectorEnumType
	evseId         *types.Integer
	idToken        types.IdTokenType
	groupIdToken   *types.IdTokenType
	customData     *types.CustomDataType
}

// NewRequest returns the ReserveNowRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - connectorType: a value of [types.ConnectorEnumType] (section 3.22).
//   - idToken: a value built by [types.NewIdTokenType], not the zero value
//     IdTokenType{}, which breaks the rules of its type.
//   - groupIdToken: a value built by [types.NewIdTokenType], not the zero
//     value IdTokenType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalEnum(
			"connectorType",
			"ConnectorEnumType",
			fields.ConnectorType,
			"Enumerations 3.22",
		),
		check.Class(
			"idToken",
			fields.IdToken,
			types.NewIdTokenType,
		),
		check.OptionalClass(
			"groupIdToken",
			fields.GroupIdToken,
			types.NewIdTokenType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		id:             fields.Id,
		expiryDateTime: fields.ExpiryDateTime,
		connectorType:  clone.Pointer(fields.ConnectorType),
		evseId:         clone.Pointer(fields.EvseId),
		idToken:        fields.IdToken,
		groupIdToken:   clone.Pointer(fields.GroupIdToken),
		customData:     clone.Pointer(fields.CustomData),
	}, nil
}

// Id returns id (section 1.47.1): "Id of reservation."
func (r Request) Id() types.Integer {
	return r.id
}

// ExpiryDateTime returns expiryDateTime (section 1.47.1): "Date and time at
// which the reservation expires."
func (r Request) ExpiryDateTime() types.DateTime {
	return r.expiryDateTime
}

// ConnectorType returns a copy of connectorType (section 1.47.1), or nil if the
// field is absent: "This field specifies the connector type."
func (r Request) ConnectorType() *types.ConnectorEnumType {
	return clone.Pointer(r.connectorType)
}

// EvseId returns a copy of evseId (section 1.47.1), or nil if the field is
// absent: "This contains ID of the evse to be reserved."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// IdToken returns idToken (section 1.47.1): "The identifier for which the
// reservation is made."
func (r Request) IdToken() types.IdTokenType {
	return r.idToken
}

// GroupIdToken returns a copy of groupIdToken (section 1.47.1), or nil if the
// field is absent: "The group identifier for which the reservation is made."
func (r Request) GroupIdToken() *types.IdTokenType {
	return clone.Pointer(r.groupIdToken)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
