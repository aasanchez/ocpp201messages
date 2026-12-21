//go:build !functional && !integration

package notifycharginglimit_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/notifycharginglimit"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	chargingLimit, err := types.NewChargingLimitType(
		types.ChargingLimitTypeFields{
			ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
			IsGridCritical:      nil,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifycharginglimit.NewRequest(
		notifycharginglimit.RequestFields{
			EvseId:           nil,
			ChargingLimit:    chargingLimit,
			ChargingSchedule: nil,
			CustomData:       nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("chargingLimit:", request.ChargingLimit())
	// Output:
	// chargingLimit: ChargingLimitType{chargingLimitSource: EMS}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response := notifycharginglimit.NewResponse(
		notifycharginglimit.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
