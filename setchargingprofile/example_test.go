//go:build !functional && !integration

package setchargingprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/setchargingprofile"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		evseIdNumber      = 1
		idNumber          = 1
		stackLevelNumber  = 1
		idNumber2         = 1
		startPeriodNumber = 1
	)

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

	stackLevel, err := types.NewInteger(stackLevelNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	profilePurpose := types.ChargingProfilePurposeEnumTypeTxDefaultProfile

	chargingProfileKind := types.ChargingProfileKindEnumTypeAbsolute

	idValue2, err := types.NewInteger(idNumber2)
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
			Id:               idValue2,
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

	chargingProfile, err := types.NewChargingProfileType(
		types.ChargingProfileTypeFields{
			Id:                     idValue,
			StackLevel:             stackLevel,
			ChargingProfilePurpose: profilePurpose,
			ChargingProfileKind:    chargingProfileKind,
			RecurrencyKind:         nil,
			ValidFrom:              nil,
			ValidTo:                nil,
			TransactionId:          nil,
			ChargingSchedule: []types.ChargingScheduleType{
				chargingSchedule,
			},
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setchargingprofile.NewRequest(
		setchargingprofile.RequestFields{
			EvseId:          evseId,
			ChargingProfile: chargingProfile,
			CustomData:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	fmt.Println("chargingProfile:", request.ChargingProfile())
	// Output:
	// evseId: 1
	// chargingProfile: ChargingProfileType{id: 1, stackLevel: 1, chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Absolute, chargingSchedule: [1 item]}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.ChargingProfileStatusEnumTypeAccepted

	response, err := setchargingprofile.NewResponse(
		setchargingprofile.ResponseFields{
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
