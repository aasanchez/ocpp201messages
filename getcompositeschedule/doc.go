// Package getcompositeschedule implements the OCPP 2.0.1 GetCompositeSchedule
// message (Part 2, Messages, section 1.20): GetCompositeScheduleRequest and
// GetCompositeScheduleResponse.
//
// GetCompositeScheduleRequest (section 1.20.1): "This contains the field
// definition of the GetCompositeScheduleRequest PDU sent by the CSMS to the
// Charging Station."
//
// GetCompositeScheduleResponse (section 1.20.2): "This contains the field
// definition of the GetCompositeScheduleResponse PDU sent by the Charging
// Station to the CSMS in response to a GetCompositeScheduleRequest ."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getcompositeschedule
