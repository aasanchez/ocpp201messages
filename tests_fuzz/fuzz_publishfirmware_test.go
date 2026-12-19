//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/publishfirmware"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzPublishFirmwareResponse fuzzes the rules of status in
// publishfirmware.NewResponse.
func FuzzPublishFirmwareResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.PublishFirmwareResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := publishfirmware.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
