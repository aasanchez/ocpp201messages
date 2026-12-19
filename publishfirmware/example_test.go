package publishfirmware_test

import (
	"fmt"

	"github.com/aasanchez/ocpp201messages/publishfirmware"
	types "github.com/aasanchez/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	location, err := types.NewString512("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	checksum, err := types.NewIdentifierString32("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := publishfirmware.NewRequest(publishfirmware.RequestFields{
		Location:      location,
		Retries:       nil,
		Checksum:      checksum,
		RequestId:     requestId,
		RetryInterval: nil,
		CustomData:    nil,
	})

	fmt.Println("location:", request.Location())
	fmt.Println("checksum:", request.Checksum())
	fmt.Println("requestId:", request.RequestId())
	// Output:
	// location: example
	// checksum: example
	// requestId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response, err := publishfirmware.NewResponse(publishfirmware.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
