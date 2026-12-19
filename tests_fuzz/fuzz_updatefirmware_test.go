//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/updatefirmware"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzUpdateFirmwareResponse fuzzes the rules of status in
// updatefirmware.NewResponse.
func FuzzUpdateFirmwareResponse(f *testing.F) {
	f.Add(string(types.UpdateFirmwareStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UpdateFirmwareResponse()

			var failing []string

			statusItem := types.UpdateFirmwareStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := updatefirmware.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
