//go:build !functional && !integration

package transactionevent_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	types "github.com/evcorehq/ocpp201types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// chargingPriorityBelowRange is a value of chargingPriority below range
	// (integer).
	chargingPriorityBelowRange = -10
	// chargingPriorityAboveRange is a value of chargingPriority above range
	// (integer).
	chargingPriorityAboveRange = 10
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:          types.TransactionEventEnumTypeEnded,
		Timestamp:          testutil.DateTime(),
		TriggerReason:      types.TriggerReasonEnumTypeAuthorized,
		SeqNo:              testutil.Integer(validInteger),
		Offline:            new(true),
		NumberOfPhasesUsed: new(testutil.Integer(validInteger)),
		CableMaxCurrent:    new(testutil.Integer(validInteger)),
		ReservationId:      new(testutil.Integer(validInteger)),
		TransactionInfo:    testutil.TransactionType(),
		IdToken:            new(testutil.IdTokenType()),
		Evse:               new(testutil.EVSEType()),
		MeterValue:         []types.MeterValueType{testutil.MeterValueType()},
		CustomData:         new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:          types.TransactionEventEnumTypeEnded,
		Timestamp:          testutil.DateTime(),
		TriggerReason:      types.TriggerReasonEnumTypeAuthorized,
		SeqNo:              testutil.Integer(validInteger),
		Offline:            nil,
		NumberOfPhasesUsed: nil,
		CableMaxCurrent:    nil,
		ReservationId:      nil,
		TransactionInfo:    testutil.TransactionType(),
		IdToken:            nil,
		Evse:               nil,
		MeterValue:         nil,
		CustomData:         nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message transactionevent.Request,
	want transactionevent.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "EventType", message.EventType(), want.EventType)
	testutil.RequireEqual(t, "Timestamp", message.Timestamp(), want.Timestamp)
	testutil.RequireEqual(
		t,
		"TriggerReason",
		message.TriggerReason(),
		want.TriggerReason,
	)
	testutil.RequireEqual(t, "SeqNo", message.SeqNo(), want.SeqNo)
	testutil.RequireEqual(t, "Offline", message.Offline(), want.Offline)
	testutil.RequireEqual(
		t,
		"NumberOfPhasesUsed",
		message.NumberOfPhasesUsed(),
		want.NumberOfPhasesUsed,
	)
	testutil.RequireEqual(
		t,
		"CableMaxCurrent",
		message.CableMaxCurrent(),
		want.CableMaxCurrent,
	)
	testutil.RequireEqual(
		t,
		"ReservationId",
		message.ReservationId(),
		want.ReservationId,
	)
	testutil.RequireEqual(
		t,
		"TransactionInfo",
		message.TransactionInfo(),
		want.TransactionInfo,
	)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
	testutil.RequireEqual(t, "Evse", message.Evse(), want.Evse)
	testutil.RequireEqual(
		t,
		"MeterValue",
		message.MeterValue(),
		want.MeterValue,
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
	message, err := transactionevent.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := transactionevent.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := transactionevent.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Offline = false
	*fields.NumberOfPhasesUsed = types.Integer{}
	*fields.CableMaxCurrent = types.Integer{}
	*fields.ReservationId = types.Integer{}
	*fields.IdToken = types.IdTokenType{}
	*fields.Evse = types.EVSEType{}
	clear(fields.MeterValue)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Offline() = false
	*message.NumberOfPhasesUsed() = types.Integer{}
	*message.CableMaxCurrent() = types.Integer{}
	*message.ReservationId() = types.Integer{}
	*message.IdToken() = types.IdTokenType{}
	*message.Evse() = types.EVSEType{}
	clear(message.MeterValue())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

//nolint:funlen,revive // A table of test cases.
func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*transactionevent.RequestFields)
		field string
		want  error
	}{
		{
			name: "eventType empty",
			edit: func(fields *transactionevent.RequestFields) {
				fields.EventType = ""
			},
			field: "eventType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "eventType not a value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.EventType = bogus
			},
			field: "eventType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "triggerReason empty",
			edit: func(fields *transactionevent.RequestFields) {
				fields.TriggerReason = ""
			},
			field: "triggerReason",
			want:  types.ErrEmptyValue,
		},
		{
			name: "triggerReason not a value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.TriggerReason = bogus
			},
			field: "triggerReason",
			want:  types.ErrInvalidValue,
		},
		{
			name: "idToken zero value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.IdToken = new(types.IdTokenType{})
			},
			field: "idToken",
			want:  nil,
		},
		{
			name: "evse zero value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.Evse = new(types.EVSEType{})
			},
			field: "evse",
			want:  nil,
		},
		{
			name: "meterValue zero value",
			edit: func(fields *transactionevent.RequestFields) {
				clear(fields.MeterValue)
			},
			field: "meterValue[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := transactionevent.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				transactionevent.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:              new(testutil.Decimal()),
		ChargingPriority:       new(testutil.Integer(validInteger)),
		IdTokenInfo:            new(testutil.IdTokenInfoType()),
		UpdatedPersonalMessage: new(testutil.MessageContentType()),
		CustomData:             new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:              nil,
		ChargingPriority:       nil,
		IdTokenInfo:            nil,
		UpdatedPersonalMessage: nil,
		CustomData:             nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message transactionevent.Response,
	want transactionevent.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "TotalCost", message.TotalCost(), want.TotalCost)
	testutil.RequireEqual(
		t,
		"ChargingPriority",
		message.ChargingPriority(),
		want.ChargingPriority,
	)
	testutil.RequireEqual(
		t,
		"IdTokenInfo",
		message.IdTokenInfo(),
		want.IdTokenInfo,
	)
	testutil.RequireEqual(
		t,
		"UpdatedPersonalMessage",
		message.UpdatedPersonalMessage(),
		want.UpdatedPersonalMessage,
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
	message, err := transactionevent.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := transactionevent.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := transactionevent.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.TotalCost = types.Decimal{}
	*fields.ChargingPriority = types.Integer{}
	*fields.IdTokenInfo = types.IdTokenInfoType{}
	*fields.UpdatedPersonalMessage = types.MessageContentType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.TotalCost() = types.Decimal{}
	*message.ChargingPriority() = types.Integer{}
	*message.IdTokenInfo() = types.IdTokenInfoType{}
	*message.UpdatedPersonalMessage() = types.MessageContentType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

//nolint:funlen // A table of test cases.
func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*transactionevent.ResponseFields)
		field string
		want  error
	}{
		{
			name: "totalCost seven decimal places",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.TotalCost = new(testutil.LongDecimal())
			},
			field: "totalCost",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingPriority below range",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.ChargingPriority = new(
					testutil.Integer(chargingPriorityBelowRange),
				)
			},
			field: "chargingPriority",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingPriority above range",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.ChargingPriority = new(
					testutil.Integer(chargingPriorityAboveRange),
				)
			},
			field: "chargingPriority",
			want:  types.ErrInvalidValue,
		},
		{
			name: "idTokenInfo zero value",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.IdTokenInfo = new(types.IdTokenInfoType{})
			},
			field: "idTokenInfo",
			want:  nil,
		},
		{
			name: "updatedPersonalMessage zero value",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.UpdatedPersonalMessage = new(types.MessageContentType{})
			},
			field: "updatedPersonalMessage",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := transactionevent.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				transactionevent.Response{},
			)
		})
	}
}
