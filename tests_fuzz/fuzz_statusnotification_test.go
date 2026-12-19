//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/statusnotification"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzStatusNotificationRequest fuzzes the rules of connectorStatus in
// statusnotification.NewRequest.
func FuzzStatusNotificationRequest(f *testing.F) {
	f.Add(string(types.ConnectorStatusEnumTypeAvailable))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			connectorStatus string,
		) {
			fields := sample.StatusNotificationRequest()

			var failing []string

			connectorStatusItem := types.ConnectorStatusEnumType(
				connectorStatus,
			)
			connectorStatusBad := !connectorStatusItem.IsValid()
			fields.ConnectorStatus = connectorStatusItem
			failing = failIf(failing, "connectorStatus", connectorStatusBad)

			_, err := statusnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
