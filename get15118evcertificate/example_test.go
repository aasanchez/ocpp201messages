//go:build !functional && !integration

package get15118evcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	iso15118SchemaVersion, err := types.NewString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	exiRequest, err := types.NewString5600("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := get15118evcertificate.NewRequest(
		get15118evcertificate.RequestFields{
			Iso15118SchemaVersion: iso15118SchemaVersion,
			Action:                types.CertificateActionEnumTypeInstall,
			ExiRequest:            exiRequest,
			CustomData:            nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("iso15118SchemaVersion:", request.Iso15118SchemaVersion())
	fmt.Println("action:", request.Action())
	fmt.Println("exiRequest:", request.ExiRequest())
	// Output:
	// iso15118SchemaVersion: example
	// action: Install
	// exiRequest: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.Iso15118EVCertificateStatusEnumTypeAccepted

	exiResponse, err := types.NewString5600("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := get15118evcertificate.NewResponse(
		get15118evcertificate.ResponseFields{
			Status:      status,
			ExiResponse: exiResponse,
			StatusInfo:  nil,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	fmt.Println("exiResponse:", response.ExiResponse())
	// Output:
	// status: Accepted
	// exiResponse: example
}
