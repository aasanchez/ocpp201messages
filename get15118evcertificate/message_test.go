//go:build !functional && !integration

package get15118evcertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/internal/testutil"
	types "github.com/evcorehq/ocpp201types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion: testutil.String50(),
		Action:                types.CertificateActionEnumTypeInstall,
		ExiRequest:            testutil.String5600(),
		CustomData:            new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion: testutil.String50(),
		Action:                types.CertificateActionEnumTypeInstall,
		ExiRequest:            testutil.String5600(),
		CustomData:            nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message get15118evcertificate.Request,
	want get15118evcertificate.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"Iso15118SchemaVersion",
		message.Iso15118SchemaVersion(),
		want.Iso15118SchemaVersion,
	)
	testutil.RequireEqual(t, "Action", message.Action(), want.Action)
	testutil.RequireEqual(
		t,
		"ExiRequest",
		message.ExiRequest(),
		want.ExiRequest,
	)
	testutil.RequireEqual(
		t,
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewRequest_AllFields(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := get15118evcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := get15118evcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := get15118evcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*get15118evcertificate.RequestFields)
		field string
		want  error
	}{
		{
			name: "action empty",
			edit: func(fields *get15118evcertificate.RequestFields) {
				fields.Action = ""
			},
			field: "action",
			want:  types.ErrEmptyValue,
		},
		{
			name: "action not a value",
			edit: func(fields *get15118evcertificate.RequestFields) {
				fields.Action = bogus
			},
			field: "action",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := get15118evcertificate.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				get15118evcertificate.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:      types.Iso15118EVCertificateStatusEnumTypeAccepted,
		ExiResponse: testutil.String5600(),
		StatusInfo:  new(testutil.StatusInfoType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:      types.Iso15118EVCertificateStatusEnumTypeAccepted,
		ExiResponse: testutil.String5600(),
		StatusInfo:  nil,
		CustomData:  nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message get15118evcertificate.Response,
	want get15118evcertificate.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"ExiResponse",
		message.ExiResponse(),
		want.ExiResponse,
	)
	testutil.RequireEqual(
		t,
		"StatusInfo",
		message.StatusInfo(),
		want.StatusInfo,
	)
	testutil.RequireEqual(
		t,
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewResponse_AllFields(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := get15118evcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := get15118evcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := get15118evcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*get15118evcertificate.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *get15118evcertificate.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *get15118evcertificate.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := get15118evcertificate.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				get15118evcertificate.Response{},
			)
		})
	}
}
