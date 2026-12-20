//go:build !functional && !integration

package publishfirmwarestatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/publishfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	request, err := publishfirmwarestatusnotification.NewRequest(
		publishfirmwarestatusnotification.RequestFields{
			Status:     types.PublishFirmwareStatusEnumTypeIdle,
			Location:   nil,
			RequestId:  nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", request.Status())
	// Output:
	// status: Idle
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response := publishfirmwarestatusnotification.NewResponse(
		publishfirmwarestatusnotification.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
