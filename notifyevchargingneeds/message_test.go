//go:build !functional && !integration

package notifyevchargingneeds_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	types "github.com/evcorehq/ocpp201types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// mainPowerMeter is the evseId that the spec does not allow: "EvseId
	// may not be 0."
	mainPowerMeter = 0
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifyevchargingneeds.RequestFields {
	return notifyevchargingneeds.RequestFields{
		MaxScheduleTuples: new(testutil.Integer(validInteger)),
		EvseId:            testutil.Integer(validInteger),
		ChargingNeeds:     testutil.ChargingNeedsType(),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyevchargingneeds.RequestFields {
	return notifyevchargingneeds.RequestFields{
		MaxScheduleTuples: nil,
		EvseId:            testutil.Integer(validInteger),
		ChargingNeeds:     testutil.ChargingNeedsType(),
		CustomData:        nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyevchargingneeds.Request,
	want notifyevchargingneeds.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"MaxScheduleTuples",
		message.MaxScheduleTuples(),
		want.MaxScheduleTuples,
	)
	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(
		t,
		"ChargingNeeds",
		message.ChargingNeeds(),
		want.ChargingNeeds,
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
	message, err := notifyevchargingneeds.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyevchargingneeds.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyevchargingneeds.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.MaxScheduleTuples = types.Integer{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.MaxScheduleTuples() = types.Integer{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyevchargingneeds.RequestFields)
		field string
		want  error
	}{
		{
			name: "chargingNeeds zero value",
			edit: func(fields *notifyevchargingneeds.RequestFields) {
				fields.ChargingNeeds = types.ChargingNeedsType{}
			},
			field: "chargingNeeds",
			want:  nil,
		},
		{
			name: "evseId 0",
			edit: func(fields *notifyevchargingneeds.RequestFields) {
				fields.EvseId = testutil.Integer(mainPowerMeter)
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyevchargingneeds.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyevchargingneeds.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifyevchargingneeds.ResponseFields {
	return notifyevchargingneeds.ResponseFields{
		Status:     types.NotifyEVChargingNeedsStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifyevchargingneeds.ResponseFields {
	return notifyevchargingneeds.ResponseFields{
		Status:     types.NotifyEVChargingNeedsStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifyevchargingneeds.Response,
	want notifyevchargingneeds.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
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
	message, err := notifyevchargingneeds.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := notifyevchargingneeds.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := notifyevchargingneeds.NewResponse(fields)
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
		edit  func(*notifyevchargingneeds.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *notifyevchargingneeds.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *notifyevchargingneeds.ResponseFields) {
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

			message, err := notifyevchargingneeds.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				notifyevchargingneeds.Response{},
			)
		})
	}
}
