//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/notifycharginglimit"
)

// FuzzNotifyChargingLimitRequest fuzzes the rules of evseId in
// notifycharginglimit.NewRequest.
func FuzzNotifyChargingLimitRequest(f *testing.F) {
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
			fields := sample.NotifyChargingLimitRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := notifycharginglimit.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
