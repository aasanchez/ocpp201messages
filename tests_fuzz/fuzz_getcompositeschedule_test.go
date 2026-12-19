//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/getcompositeschedule"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzGetCompositeScheduleRequest fuzzes the rules of chargingRateUnit in
// getcompositeschedule.NewRequest.
func FuzzGetCompositeScheduleRequest(f *testing.F) {
	f.Add(string(types.ChargingRateUnitEnumTypeW))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			rateUnit string,
		) {
			fields := sample.GetCompositeScheduleRequest()

			var failing []string

			rateUnitItem := types.ChargingRateUnitEnumType(rateUnit)
			rateUnitBad := !rateUnitItem.IsValid()
			fields.ChargingRateUnit = &rateUnitItem
			failing = failIf(failing, "chargingRateUnit", rateUnitBad)

			_, err := getcompositeschedule.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetCompositeScheduleResponse fuzzes the rules of status in
// getcompositeschedule.NewResponse.
func FuzzGetCompositeScheduleResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetCompositeScheduleResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getcompositeschedule.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
