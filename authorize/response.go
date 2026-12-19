package authorize

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// ResponseFields holds the fields of an AuthorizeResponse message (section
// 1.1.2). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// CertificateStatus is certificateStatus,
	// [types.AuthorizeCertificateStatusEnumType], 0..1. Spec: "Optional.
	// Certificate status information. - if all certificates are valid: return
	// 'Accepted'. - if one of the certificates was revoked, return
	// 'CertificateRevoked'."
	CertificateStatus *types.AuthorizeCertificateStatusEnumType
	// IdTokenInfo is idTokenInfo, [types.IdTokenInfoType], 1..1. Spec:
	// "Required. This contains information about authorization status, expiry
	// and group id."
	IdTokenInfo types.IdTokenInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.0.1 AuthorizeResponse message. Spec: "This contains
// the field definition of the AuthorizeResponse PDU sent by the CSMS to the
// Charging Station in response to an AuthorizeRequest."
//
// Fields: certificateStatus ([types.AuthorizeCertificateStatusEnumType], 0..1),
// idTokenInfo ([types.IdTokenInfoType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.1.2
// AuthorizeResponse.
type Response struct {
	certificateStatus *types.AuthorizeCertificateStatusEnumType
	idTokenInfo       types.IdTokenInfoType
	customData        *types.CustomDataType
}

// NewResponse returns the AuthorizeResponse message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Response. Each Field
// is the path of the field in the message. The rules:
//   - certificateStatus: a value of [types.AuthorizeCertificateStatusEnumType]
//     (section 3.4).
//   - idTokenInfo: a value built by [types.NewIdTokenInfoType], not the zero
//     value IdTokenInfoType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.OptionalEnum(
			"certificateStatus",
			"AuthorizeCertificateStatusEnumType",
			fields.CertificateStatus,
			"Enumerations 3.4",
		),
		check.Class(
			"idTokenInfo",
			fields.IdTokenInfo,
			types.NewIdTokenInfoType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		certificateStatus: clone.Pointer(fields.CertificateStatus),
		idTokenInfo:       fields.IdTokenInfo,
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateStatus returns a copy of certificateStatus (section 1.1.2), or nil
// if the field is absent: "Certificate status information. - if all
// certificates are valid: return 'Accepted'. - if one of the certificates was
// revoked, return 'CertificateRevoked'."
func (r Response) CertificateStatus() *types.AuthorizeCertificateStatusEnumType {
	return clone.Pointer(r.certificateStatus)
}

// IdTokenInfo returns idTokenInfo (section 1.1.2): "This contains information
// about authorization status, expiry and group id."
func (r Response) IdTokenInfo() types.IdTokenInfoType {
	return r.idTokenInfo
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
