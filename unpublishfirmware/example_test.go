//go:build !functional && !integration

package unpublishfirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/unpublishfirmware"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	checksum, err := types.NewIdentifierString32("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := unpublishfirmware.NewRequest(unpublishfirmware.RequestFields{
		Checksum:   checksum,
		CustomData: nil,
	})

	fmt.Println("checksum:", request.Checksum())
	// Output:
	// checksum: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.UnpublishFirmwareStatusEnumTypeDownloadOngoing

	response, err := unpublishfirmware.NewResponse(
		unpublishfirmware.ResponseFields{
			Status:     status,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: DownloadOngoing
}
