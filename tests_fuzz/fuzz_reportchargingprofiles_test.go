//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/reportchargingprofiles"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzReportChargingProfilesRequest fuzzes the rules of chargingLimitSource and
// chargingProfile in reportchargingprofiles.NewRequest.
func FuzzReportChargingProfilesRequest(f *testing.F) {
	const (
		chargingProfileMinItems = 1
	)

	f.Add(string(types.ChargingLimitSourceEnumTypeEMS), uint8(seedOneItem))
	f.Add(seedBogus, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			limitSource string,
			chargingProfileCount uint8,
		) {
			fields := sample.ReportChargingProfilesRequest()

			var failing []string

			limitSourceItem := types.ChargingLimitSourceEnumType(limitSource)
			limitSourceBad := !limitSourceItem.IsValid()
			fields.ChargingLimitSource = limitSourceItem
			failing = failIf(failing, "chargingLimitSource", limitSourceBad)
			fields.ChargingProfile = slices.Repeat(
				[]types.ChargingProfileType{fields.ChargingProfile[firstItem]},
				int(chargingProfileCount),
			)
			failing = failIf(
				failing,
				"chargingProfile",
				int(chargingProfileCount) < chargingProfileMinItems,
			)

			_, err := reportchargingprofiles.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
