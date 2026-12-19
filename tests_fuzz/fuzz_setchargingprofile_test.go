//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/setchargingprofile"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzSetChargingProfileResponse fuzzes the rules of status in
// setchargingprofile.NewResponse.
func FuzzSetChargingProfileResponse(f *testing.F) {
	f.Add(string(types.ChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetChargingProfileResponse()

			var failing []string

			statusItem := types.ChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setchargingprofile.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
