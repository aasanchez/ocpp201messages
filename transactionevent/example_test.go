//go:build !functional && !integration

package transactionevent_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/transactionevent"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		seqNoNumber = 1
	)

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	seqNo, err := types.NewInteger(seqNoNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	transactionId, err := types.NewIdentifierString36("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	transaction, err := types.NewTransactionType(types.TransactionTypeFields{
		TransactionId:     transactionId,
		ChargingState:     nil,
		TimeSpentCharging: nil,
		StoppedReason:     nil,
		RemoteStartId:     nil,
		CustomData:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := transactionevent.NewRequest(transactionevent.RequestFields{
		EventType:          types.TransactionEventEnumTypeEnded,
		Timestamp:          timestamp,
		TriggerReason:      types.TriggerReasonEnumTypeAuthorized,
		SeqNo:              seqNo,
		Offline:            nil,
		NumberOfPhasesUsed: nil,
		CableMaxCurrent:    nil,
		ReservationId:      nil,
		TransactionInfo:    transaction,
		IdToken:            nil,
		Evse:               nil,
		MeterValue:         nil,
		CustomData:         nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("eventType:", request.EventType())
	fmt.Println("timestamp:", request.Timestamp())
	fmt.Println("triggerReason:", request.TriggerReason())
	fmt.Println("seqNo:", request.SeqNo())
	// Output:
	// eventType: Ended
	// timestamp: 2026-01-02T03:04:05Z
	// triggerReason: Authorized
	// seqNo: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response, err := transactionevent.NewResponse(
		transactionevent.ResponseFields{
			TotalCost:              nil,
			ChargingPriority:       nil,
			IdTokenInfo:            nil,
			UpdatedPersonalMessage: nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
