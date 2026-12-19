package unlockconnector

import (
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of an UnlockConnectorRequest message (section
// 1.62.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 1..1. Spec: "Required. This contains the
	// identifier of the EVSE for which a connector needs to be unlocked."
	EvseId types.Integer
	// ConnectorId is connectorId, integer, 1..1. Spec: "Required. This contains
	// the identifier of the connector that needs to be unlocked."
	ConnectorId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 UnlockConnectorRequest message. Spec: "This
// contains the field definition of the UnlockConnectorRequest PDU sent by the
// CSMS to the Charging Station."
//
// Fields: evseId (integer, 1..1), connectorId (integer, 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.62.1
// UnlockConnectorRequest.
type Request struct {
	evseId      types.Integer
	connectorId types.Integer
	customData  *types.CustomDataType
}

// NewRequest returns the UnlockConnectorRequest message with the given fields.
// Section 1.62.1 states no rule beyond the rules of the field types, which
// their constructors in ocpp201types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		evseId:      fields.EvseId,
		connectorId: fields.ConnectorId,
		customData:  clone.Pointer(fields.CustomData),
	}
}

// EvseId returns evseId (section 1.62.1): "This contains the identifier of the
// EVSE for which a connector needs to be unlocked."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ConnectorId returns connectorId (section 1.62.1): "This contains the
// identifier of the connector that needs to be unlocked."
func (r Request) ConnectorId() types.Integer {
	return r.connectorId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
