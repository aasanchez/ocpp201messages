//go:build !functional && !integration

package sendlocallist_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/sendlocallist"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		versionNumberNumber = 1
	)

	versionNumber, err := types.NewInteger(versionNumberNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := sendlocallist.NewRequest(sendlocallist.RequestFields{
		VersionNumber:          versionNumber,
		UpdateType:             types.UpdateEnumTypeDifferential,
		LocalAuthorizationList: nil,
		CustomData:             nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("versionNumber:", request.VersionNumber())
	fmt.Println("updateType:", request.UpdateType())
	// Output:
	// versionNumber: 1
	// updateType: Differential
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.SendLocalListStatusEnumTypeAccepted

	response, err := sendlocallist.NewResponse(sendlocallist.ResponseFields{
		Status:     status,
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
