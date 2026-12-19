package get15118evcertificate

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// responseSection is the section of Part 2 that defines
	// Get15118EVCertificateResponse.
	responseSection = "Messages 1.16.2"
	// responseStatusRule is the description of status in section 1.16.2.
	responseStatusRule = "Required. Indicates whether the message was " +
		"processed properly."
)

// ResponseFields holds the fields of a Get15118EVCertificateResponse message
// (section 1.16.2). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.Iso15118EVCertificateStatusEnumType], 1..1.
	// Spec: "Required. Indicates whether the message was processed properly."
	Status types.Iso15118EVCertificateStatusEnumType
	// ExiResponse is exiResponse, string[0..5600], 1..1. Spec: "Required. Raw
	// CertificateInstallationRes response for the EV, Base64 encoded. The
	// Charging Station can let the CSMS know it supports a higher field size by
	// reporting this using the device model as
	// OCPPCommCtrlr.FieldLength['Get15118EVCertificateRes ponse.exiResponse'] =
	// <New max length>"
	ExiResponse types.String5600
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Detailed status information."
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.0.1 Get15118EVCertificateResponse message. Spec:
// "Response message from CSMS to Charging Station containing the status and
// optionally new certificate. NOTE: This message is based on
// CertificateInstallationReq Res from ISO 15118-2."
//
// Fields: status ([types.Iso15118EVCertificateStatusEnumType], 1..1),
// exiResponse (string[0..5600], 1..1), statusInfo ([types.StatusInfoType],
// 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.16.2
// Get15118EVCertificateResponse.
type Response struct {
	status      types.Iso15118EVCertificateStatusEnumType
	exiResponse types.String5600
	statusInfo  *types.StatusInfoType
	customData  *types.CustomDataType
}

// NewResponse returns the Get15118EVCertificateResponse message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Response.
// Each Field is the path of the field in the message. The rules:
//   - status: required, and a value of
//     [types.Iso15118EVCertificateStatusEnumType] (section 3.46). The empty
//     string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"Iso15118EVCertificateStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.46",
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:      fields.Status,
		exiResponse: fields.ExiResponse,
		statusInfo:  clone.Pointer(fields.StatusInfo),
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.16.2): "Indicates whether the message was
// processed properly."
func (r Response) Status() types.Iso15118EVCertificateStatusEnumType {
	return r.status
}

// ExiResponse returns exiResponse (section 1.16.2): "Raw
// CertificateInstallationRes response for the EV, Base64 encoded. The Charging
// Station can let the CSMS know it supports a higher field size by reporting
// this using the device model as
// OCPPCommCtrlr.FieldLength['Get15118EVCertificateRes ponse.exiResponse'] =
// <New max length>"
func (r Response) ExiResponse() types.String5600 {
	return r.exiResponse
}

// StatusInfo returns a copy of statusInfo (section 1.16.2), or nil if the field
// is absent: "Detailed status information."
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
