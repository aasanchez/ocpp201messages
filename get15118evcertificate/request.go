package get15118evcertificate

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// requestSection is the section of Part 2 that defines
	// Get15118EVCertificateRequest.
	requestSection = "Messages 1.16.1"
	// requestActionRule is the description of action in section 1.16.1.
	requestActionRule = "Required. Defines whether certificate needs to be " +
		"installed or updated."
)

// RequestFields holds the fields of a Get15118EVCertificateRequest message
// (section 1.16.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Iso15118SchemaVersion is iso15118SchemaVersion, string[0..50], 1..1.
	// Spec: "Required. Schema version currently used for the 15118 session
	// between EV and Charging Station. Needed for parsing of the EXI stream by
	// the CSMS."
	Iso15118SchemaVersion types.String50
	// Action is action, [types.CertificateActionEnumType], 1..1. Spec:
	// "Required. Defines whether certificate needs to be installed or updated."
	Action types.CertificateActionEnumType
	// ExiRequest is exiRequest, string[0..5600], 1..1. Spec: "Required. Raw
	// CertificateInstallationReq request from EV, Base64 encoded."
	ExiRequest types.String5600
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 Get15118EVCertificateRequest message. Spec: "This
// message is sent by the Charging Station to the CSMS if an ISO 15118 vehicle
// selects the service Certificate installation. NOTE: This message is based on
// CertificateInstallationReq Res from ISO 15118 2."
//
// Fields: iso15118SchemaVersion (string[0..50], 1..1), action
// ([types.CertificateActionEnumType], 1..1), exiRequest (string[0..5600],
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.16.1
// Get15118EVCertificateRequest.
type Request struct {
	iso15118SchemaVersion types.String50
	action                types.CertificateActionEnumType
	exiRequest            types.String5600
	customData            *types.CustomDataType
}

// NewRequest returns the Get15118EVCertificateRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - action: required, and a value of [types.CertificateActionEnumType]
//     (section 3.7). The empty string wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"action",
			"CertificateActionEnumType",
			fields.Action,
			requestActionRule,
			requestSection,
			"Enumerations 3.7",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		iso15118SchemaVersion: fields.Iso15118SchemaVersion,
		action:                fields.Action,
		exiRequest:            fields.ExiRequest,
		customData:            clone.Pointer(fields.CustomData),
	}, nil
}

// Iso15118SchemaVersion returns iso15118SchemaVersion (section 1.16.1): "Schema
// version currently used for the 15118 session between EV and Charging Station.
// Needed for parsing of the EXI stream by the CSMS."
func (r Request) Iso15118SchemaVersion() types.String50 {
	return r.iso15118SchemaVersion
}

// Action returns action (section 1.16.1): "Defines whether certificate needs to
// be installed or updated."
func (r Request) Action() types.CertificateActionEnumType {
	return r.action
}

// ExiRequest returns exiRequest (section 1.16.1): "Raw
// CertificateInstallationReq request from EV, Base64 encoded."
func (r Request) ExiRequest() types.String5600 {
	return r.exiRequest
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
