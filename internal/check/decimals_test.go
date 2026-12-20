//go:build !functional && !integration

package check_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/check"
	"github.com/evcorehq/ocpp201messages/internal/testutil"
	types "github.com/evcorehq/ocpp201types"
)

const (
	// sixPlaces is a decimal with six decimal places, the most allowed.
	sixPlaces = "1.123456"
	// sevenPlaces is a decimal with seven decimal places, one too many.
	sevenPlaces = "1.1234567"
	// decimalSection is the section of the rule on decimal places.
	decimalSection = "Generic 2.1.4"
)

// decimalFields is a Fields struct of a message, with each kind of field
// that can hold a decimal.
type decimalFields struct {
	Total        types.Decimal
	OptionalCost *types.Decimal
	SampledValue []types.SampledValueType
	Data         json.RawMessage
	unexported   types.Decimal
}

// decimal returns the Decimal for text.
func decimal(t *testing.T, text string) types.Decimal {
	t.Helper()

	value, err := types.NewDecimal(text)
	testutil.RequireNoError(t, err)

	return value
}

// sampledValue returns a SampledValueType whose value is text.
func sampledValue(t *testing.T, text string) types.SampledValueType {
	t.Helper()

	value, err := types.NewSampledValueType(types.SampledValueTypeFields{
		Value:            decimal(t, text),
		Context:          nil,
		Measurand:        nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	})
	testutil.RequireNoError(t, err)

	return value
}

func TestDecimals_SixPlaces(t *testing.T) {
	t.Parallel()

	fields := decimalFields{
		Total:        decimal(t, sixPlaces),
		OptionalCost: new(decimal(t, sixPlaces)),
		SampledValue: []types.SampledValueType{sampledValue(t, sixPlaces)},
		Data:         json.RawMessage(`{"value":1.1234567}`),
		unexported:   decimal(t, sevenPlaces),
	}

	testutil.RequireNoError(t, check.Decimals(fields))
}

func TestDecimals_Absent(t *testing.T) {
	t.Parallel()

	fields := decimalFields{
		Total:        decimal(t, sixPlaces),
		OptionalCost: nil,
		SampledValue: nil,
		Data:         nil,
		unexported:   decimal(t, sixPlaces),
	}

	testutil.RequireNoError(t, check.Decimals(fields))
}

//nolint:funlen // A table of test cases.
func TestDecimals_SevenPlaces(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields decimalFields
		field  string
	}{
		{
			name: "field",
			fields: decimalFields{
				Total:        decimal(t, sevenPlaces),
				OptionalCost: nil,
				SampledValue: nil,
				Data:         nil,
				unexported:   decimal(t, sixPlaces),
			},
			field: "total",
		},
		{
			name: "optional field",
			fields: decimalFields{
				Total:        decimal(t, sixPlaces),
				OptionalCost: new(decimal(t, sevenPlaces)),
				SampledValue: nil,
				Data:         nil,
				unexported:   decimal(t, sixPlaces),
			},
			field: "optionalCost",
		},
		{
			name: "class in a list",
			fields: decimalFields{
				Total:        decimal(t, sixPlaces),
				OptionalCost: nil,
				SampledValue: []types.SampledValueType{
					sampledValue(t, sixPlaces),
					sampledValue(t, sevenPlaces),
				},
				Data:       nil,
				unexported: decimal(t, sixPlaces),
			},
			field: "sampledValue[1].value",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := check.Decimals(test.fields)
			testutil.RequireFieldError(
				t,
				err,
				test.field,
				types.ErrInvalidValue,
			)

			got := types.ValidationErrors(err)
			testutil.RequireEqual(t, "len(errors)", len(got), one)

			for _, validationErr := range got {
				testutil.RequireEqual(t, "Field", validationErr.Field,
					test.field)
				testutil.RequireEqual(t, "Value", validationErr.Value,
					sevenPlaces)
				testutil.RequireEqual(t, "Section", validationErr.Section,
					decimalSection)
			}
		})
	}
}
