//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/getchargingprofiles"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzGetChargingProfilesResponse fuzzes the rules of status in
// getchargingprofiles.NewResponse.
func FuzzGetChargingProfilesResponse(f *testing.F) {
	f.Add(string(types.GetChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetChargingProfilesResponse()

			var failing []string

			statusItem := types.GetChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getchargingprofiles.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
