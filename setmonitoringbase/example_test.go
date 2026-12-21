//go:build !functional && !integration

package setmonitoringbase_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/setmonitoringbase"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	request, err := setmonitoringbase.NewRequest(
		setmonitoringbase.RequestFields{
			MonitoringBase: types.MonitoringBaseEnumTypeAll,
			CustomData:     nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("monitoringBase:", request.MonitoringBase())
	// Output:
	// monitoringBase: All
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.GenericDeviceModelStatusEnumTypeAccepted

	response, err := setmonitoringbase.NewResponse(
		setmonitoringbase.ResponseFields{
			Status:     status,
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
