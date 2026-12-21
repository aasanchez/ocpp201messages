//go:build !functional && !integration

package reportchargingprofiles_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/reportchargingprofiles"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		requestIdNumber   = 1
		evseIdNumber      = 1
		idNumber          = 1
		stackLevelNumber  = 1
		idNumber2         = 1
		startPeriodNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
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

	request, err := reportchargingprofiles.NewRequest(
		reportchargingprofiles.RequestFields{
			RequestId:           requestId,
			ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
			Tbc:                 nil,
			EvseId:              evseId,
			ChargingProfile:     []types.ChargingProfileType{chargingProfile},
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
	fmt.Println("evseId:", request.EvseId())
	// Output:
	// requestId: 1
	// chargingLimitSource: EMS
	// evseId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	response := reportchargingprofiles.NewResponse(
		reportchargingprofiles.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
