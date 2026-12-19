// Package setchargingprofile implements the OCPP 2.0.1 SetChargingProfile
// message (Part 2, Messages, section 1.51): SetChargingProfileRequest and
// SetChargingProfileResponse.
//
// SetChargingProfileRequest (section 1.51.1): "This contains the field
// definition of the SetChargingProfileRequest PDU sent by the CSMS to the
// Charging Station. The CSMS uses this message to send charging profiles to a
// Charging Station."
//
// SetChargingProfileResponse (section 1.51.2): "This contains the field
// definition of the SetChargingProfileResponse PDU sent by the Charging Station
// to the CSMS in response to SetChargingProfileRequest PDU."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package setchargingprofile
