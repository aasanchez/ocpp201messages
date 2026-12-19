//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/transactionevent"
	types "github.com/aasanchez/ocpp201types"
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
