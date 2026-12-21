//go:build !functional && !integration

package notifyevchargingschedule_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/notifyevchargingschedule"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		evseIdNumber      = 1
		idNumber          = 1
		startPeriodNumber = 1
	)

	timeBase, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	startPeriod, err := types.NewInteger(startPeriodNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	limit, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingSchedulePeriod, err := types.NewChargingSchedulePeriodType(
		types.ChargingSchedulePeriodTypeFields{
			StartPeriod:  startPeriod,
			Limit:        limit,
			NumberPhases: nil,
			PhaseToUse:   nil,
			CustomData:   nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingSchedule, err := types.NewChargingScheduleType(
		types.ChargingScheduleTypeFields{
			Id:               idValue,
			StartSchedule:    nil,
			Duration:         nil,
			ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
			MinChargingRate:  nil,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
				chargingSchedulePeriod,
			},
			SalesTariff: nil,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyevchargingschedule.NewRequest(
		notifyevchargingschedule.RequestFields{
			TimeBase:         timeBase,
			EvseId:           evseId,
			ChargingSchedule: chargingSchedule,
			CustomData:       nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("timeBase:", request.TimeBase())
	fmt.Println("evseId:", request.EvseId())
	fmt.Println("chargingSchedule:", request.ChargingSchedule())
	// Output:
	// timeBase: 2026-01-02T03:04:05Z
	// evseId: 1
	// chargingSchedule: ChargingScheduleType{id: 1, chargingRateUnit: W, chargingSchedulePeriod: [1 item]}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response, err := notifyevchargingschedule.NewResponse(
		notifyevchargingschedule.ResponseFields{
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
