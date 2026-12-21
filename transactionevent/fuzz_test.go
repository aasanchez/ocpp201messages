//go:build !functional && !integration

package transactionevent_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	types "github.com/evcorehq/ocpp201types"
)

// FuzzTransactionEventRequest fuzzes the rules of eventType and triggerReason
// in transactionevent.NewRequest.
func FuzzTransactionEventRequest(f *testing.F) {
	f.Add(
		string(types.TransactionEventEnumTypeEnded),
		string(types.TriggerReasonEnumTypeAuthorized),
	)
	f.Add(seedBogus, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			eventType string,
			triggerReason string,
		) {
			fields := sample.TransactionEventRequest()

			var failing []string

			eventTypeItem := types.TransactionEventEnumType(eventType)
			eventTypeBad := !eventTypeItem.IsValid()
			fields.EventType = eventTypeItem
			failing = failIf(failing, "eventType", eventTypeBad)
			triggerReasonItem := types.TriggerReasonEnumType(triggerReason)
			triggerReasonBad := !triggerReasonItem.IsValid()
			fields.TriggerReason = triggerReasonItem
			failing = failIf(failing, "triggerReason", triggerReasonBad)

			_, err := transactionevent.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzTransactionEventResponse fuzzes the rules of chargingPriority in
// transactionevent.NewResponse.
func FuzzTransactionEventResponse(f *testing.F) {
	const (
		chargingPriorityMin      = -9
		chargingPriorityBelowMin = -10
		chargingPriorityMax      = 9
	)

	f.Add(chargingPriorityMin)
	f.Add(chargingPriorityBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			chargingPriority int,
		) {
			fields := sample.TransactionEventResponse()

			var failing []string

			chargingPriorityItem := integerOrSkip(t, chargingPriority)
			chargingPriorityBad := chargingPriority < chargingPriorityMin ||
				chargingPriority > chargingPriorityMax
			fields.ChargingPriority = &chargingPriorityItem
			failing = failIf(failing, "chargingPriority", chargingPriorityBad)

			_, err := transactionevent.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
)

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

// failIf returns failing with field added when broken is true.
//
//nolint:revive // broken is the result of a rule, not a mode.
func failIf(failing []string, field string, broken bool) []string {
	if broken && !slices.Contains(failing, field) {
		return append(failing, field)
	}

	return failing
}

// requireFailing fails the test unless err is nil when failing is nil,
// and otherwise holds a [*types.ValidationError] for each field of failing
// and none for another field.
func requireFailing(t *testing.T, err error, failing []string) {
	t.Helper()

	if failing == nil {
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}

		return
	}

	seen := failingSeen(t, err, failing)

	for _, field := range failing {
		if !seen[field] {
			t.Fatalf("error = %v, want an error for %q", err, field)
		}
	}
}

// failingSeen returns the fields of failing that err has an error for,
// and fails the test for an error of another field.
func failingSeen(t *testing.T, err error, failing []string) map[string]bool {
	t.Helper()

	seen := map[string]bool{}

	for _, validationErr := range types.ValidationErrors(err) {
		field := owner(validationErr.Field, failing)
		if field == "" {
			t.Fatalf("Field = %q, want one of %q", validationErr.Field, failing)
		}

		seen[field] = true
	}

	return seen
}

// owner returns the field of failing that path is, or is inside, and ""
// when there is none.
func owner(path string, failing []string) string {
	for _, field := range failing {
		if path == field ||
			strings.HasPrefix(path, field+".") ||
			strings.HasPrefix(path, field+"[") {
			return field
		}
	}

	return ""
}
