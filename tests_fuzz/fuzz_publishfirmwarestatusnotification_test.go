//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/publishfirmwarestatusnotification"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzPublishFirmwareStatusNotificationRequest fuzzes the rules of status in
// publishfirmwarestatusnotification.NewRequest.
func FuzzPublishFirmwareStatusNotificationRequest(f *testing.F) {
	f.Add(string(types.PublishFirmwareStatusEnumTypeIdle))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.PublishFirmwareStatusNotificationRequest()

			var failing []string

			statusItem := types.PublishFirmwareStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := publishfirmwarestatusnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
