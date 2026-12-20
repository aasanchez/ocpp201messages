//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp201messages/unlockconnector"
	types "github.com/evcorehq/ocpp201types"
)

// FuzzUnlockConnectorResponse fuzzes the rules of status in
// unlockconnector.NewResponse.
func FuzzUnlockConnectorResponse(f *testing.F) {
	f.Add(string(types.UnlockStatusEnumTypeUnlocked))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UnlockConnectorResponse()

			var failing []string

			statusItem := types.UnlockStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := unlockconnector.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
