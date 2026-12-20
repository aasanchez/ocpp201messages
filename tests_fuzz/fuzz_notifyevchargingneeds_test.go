//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	types "github.com/evcorehq/ocpp201types"
)

// FuzzNotifyEVChargingNeedsResponse fuzzes the rules of status in
// notifyevchargingneeds.NewResponse.
func FuzzNotifyEVChargingNeedsResponse(f *testing.F) {
	f.Add(string(types.NotifyEVChargingNeedsStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifyEVChargingNeedsResponse()

			var failing []string

			statusItem := types.NotifyEVChargingNeedsStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifyevchargingneeds.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
