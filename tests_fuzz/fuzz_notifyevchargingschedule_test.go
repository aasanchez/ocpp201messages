//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/notifyevchargingschedule"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzNotifyEVChargingScheduleRequest fuzzes the rules of evseId in
// notifyevchargingschedule.NewRequest.
func FuzzNotifyEVChargingScheduleRequest(f *testing.F) {
	const (
		evseIdMin      = 1
		evseIdBelowMin = 0
	)

	f.Add(evseIdMin)
	f.Add(evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
		) {
			fields := sample.NotifyEVChargingScheduleRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := notifyevchargingschedule.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzNotifyEVChargingScheduleResponse fuzzes the rules of status in
// notifyevchargingschedule.NewResponse.
func FuzzNotifyEVChargingScheduleResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifyEVChargingScheduleResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifyevchargingschedule.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
