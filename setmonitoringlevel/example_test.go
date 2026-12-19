package setmonitoringlevel_test

import (
	"fmt"

	"github.com/aasanchez/ocpp201messages/setmonitoringlevel"
	types "github.com/aasanchez/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		severityNumber = 1
	)

	severity, err := types.NewInteger(severityNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setmonitoringlevel.NewRequest(
		setmonitoringlevel.RequestFields{
			Severity:   severity,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("severity:", request.Severity())
	// Output:
	// severity: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response, err := setmonitoringlevel.NewResponse(
		setmonitoringlevel.ResponseFields{
			Status:     types.GenericStatusEnumTypeAccepted,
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
