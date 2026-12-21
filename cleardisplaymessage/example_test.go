//go:build !functional && !integration

package cleardisplaymessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/cleardisplaymessage"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		idNumber = 1
	)

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := cleardisplaymessage.NewRequest(cleardisplaymessage.RequestFields{
		Id:         idValue,
		CustomData: nil,
	})

	fmt.Println("id:", request.Id())
	// Output:
	// id: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response, err := cleardisplaymessage.NewResponse(
		cleardisplaymessage.ResponseFields{
			Status:     types.ClearMessageStatusEnumTypeAccepted,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
