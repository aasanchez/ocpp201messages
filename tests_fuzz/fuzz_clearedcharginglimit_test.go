//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/clearedcharginglimit"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzClearedChargingLimitRequest fuzzes the rules of chargingLimitSource in
// clearedcharginglimit.NewRequest.
func FuzzClearedChargingLimitRequest(f *testing.F) {
	f.Add(string(types.ChargingLimitSourceEnumTypeEMS))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			limitSource string,
		) {
			fields := sample.ClearedChargingLimitRequest()

			var failing []string

			limitSourceItem := types.ChargingLimitSourceEnumType(limitSource)
			limitSourceBad := !limitSourceItem.IsValid()
			fields.ChargingLimitSource = limitSourceItem
			failing = failIf(failing, "chargingLimitSource", limitSourceBad)

			_, err := clearedcharginglimit.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
