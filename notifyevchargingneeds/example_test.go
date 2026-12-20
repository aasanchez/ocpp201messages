//go:build !functional && !integration

package notifyevchargingneeds_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		evseIdNumber = 1
	)

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingNeeds, err := types.NewChargingNeedsType(
		types.ChargingNeedsTypeFields{
			RequestedEnergyTransfer: types.EnergyTransferModeEnumTypeDC,
			DepartureTime:           nil,
			AcChargingParameters:    nil,
			DcChargingParameters:    nil,
			CustomData:              nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyevchargingneeds.NewRequest(
		notifyevchargingneeds.RequestFields{
			MaxScheduleTuples: nil,
			EvseId:            evseId,
			ChargingNeeds:     chargingNeeds,
			CustomData:        nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	fmt.Println("chargingNeeds:", request.ChargingNeeds())
	// Output:
	// evseId: 1
	// chargingNeeds: ChargingNeedsType{requestedEnergyTransfer: DC}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.NotifyEVChargingNeedsStatusEnumTypeAccepted

	response, err := notifyevchargingneeds.NewResponse(
		notifyevchargingneeds.ResponseFields{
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
