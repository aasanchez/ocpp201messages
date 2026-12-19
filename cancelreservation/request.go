package cancelreservation

import (
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a CancelReservationRequest message (section
// 1.3.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// ReservationId is reservationId, integer, 1..1. Spec: "Required. Id of the
	// reservation to cancel."
	ReservationId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 CancelReservationRequest message. Spec: "This
// contains the field definition of the CancelReservationRequest PDU sent by the
// CSMS to the Charging Station."
//
// Fields: reservationId (integer, 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.3.1
// CancelReservationRequest.
type Request struct {
	reservationId types.Integer
	customData    *types.CustomDataType
}

// NewRequest returns the CancelReservationRequest message with the given
// fields. Section 1.3.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp201types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		reservationId: fields.ReservationId,
		customData:    clone.Pointer(fields.CustomData),
	}
}

// ReservationId returns reservationId (section 1.3.1): "Id of the reservation
// to cancel."
func (r Request) ReservationId() types.Integer {
	return r.reservationId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
