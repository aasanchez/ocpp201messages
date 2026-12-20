//go:build !functional && !integration

package clearedcharginglimit_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/clearedcharginglimit"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	request, err := clearedcharginglimit.NewRequest(
		clearedcharginglimit.RequestFields{
			ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
			EvseId:              nil,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
	// Output:
	// chargingLimitSource: EMS
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response := clearedcharginglimit.NewResponse(
		clearedcharginglimit.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
