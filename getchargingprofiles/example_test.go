//go:build !functional && !integration

package getchargingprofiles_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/getchargingprofiles"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingProfileCriterion, err := types.NewChargingProfileCriterionType(
		types.ChargingProfileCriterionTypeFields{
			ChargingProfilePurpose: nil,
			StackLevel:             nil,
			ChargingProfileId:      nil,
			ChargingLimitSource:    nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := getchargingprofiles.NewRequest(getchargingprofiles.RequestFields{
		RequestId:       requestId,
		EvseId:          nil,
		ChargingProfile: chargingProfileCriterion,
		CustomData:      nil,
	})

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("chargingProfile:", request.ChargingProfile())
	// Output:
	// requestId: 1
	// chargingProfile: ChargingProfileCriterionType{}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.GetChargingProfileStatusEnumTypeAccepted

	response, err := getchargingprofiles.NewResponse(
		getchargingprofiles.ResponseFields{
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
