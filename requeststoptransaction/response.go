package requeststoptransaction

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// responseSection is the section of Part 2 that defines
	// RequestStopTransactionResponse.
	responseSection = "Messages 1.45.2"
	// responseStatusRule is the description of status in section 1.45.2.
	responseStatusRule = "Required. Status indicating whether Charging " +
		"Station accepts the request to stop a transaction."
)

// ResponseFields holds the fields of a RequestStopTransactionResponse message
// (section 1.45.2). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.RequestStartStopStatusEnumType], 1..1. Spec:
	// "Required. Status indicating whether Charging Station accepts the request
	// to stop a transaction."
	Status types.RequestStartStopStatusEnumType
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.0.1 RequestStopTransactionResponse message. Spec:
// "This contains the field definitions of the RequestStopTransactionResponse
// PDU sent from Charging Station to CSMS."
//
// Fields: status ([types.RequestStartStopStatusEnumType], 1..1), statusInfo
// ([types.StatusInfoType], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.45.2
// RequestStopTransactionResponse.
type Response struct {
	status     types.RequestStartStopStatusEnumType
	statusInfo *types.StatusInfoType
	customData *types.CustomDataType
}

// NewResponse returns the RequestStopTransactionResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.RequestStartStopStatusEnumType]
//     (section 3.71). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"RequestStartStopStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.71",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:     fields.Status,
		statusInfo: clone.Pointer(fields.StatusInfo),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.45.2): "Status indicating whether Charging
// Station accepts the request to stop a transaction."
func (r Response) Status() types.RequestStartStopStatusEnumType {
	return r.status
}

// StatusInfo returns a copy of statusInfo (section 1.45.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
