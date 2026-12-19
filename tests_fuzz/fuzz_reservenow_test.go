//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/reservenow"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzReserveNowRequest fuzzes the rules of connectorType in
// reservenow.NewRequest.
func FuzzReserveNowRequest(f *testing.F) {
	f.Add(string(types.ConnectorEnumTypeCCCS1))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			connectorType string,
		) {
			fields := sample.ReserveNowRequest()

			var failing []string

			connectorTypeItem := types.ConnectorEnumType(connectorType)
			connectorTypeBad := !connectorTypeItem.IsValid()
			fields.ConnectorType = &connectorTypeItem
			failing = failIf(failing, "connectorType", connectorTypeBad)

			_, err := reservenow.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzReserveNowResponse fuzzes the rules of status in reservenow.NewResponse.
func FuzzReserveNowResponse(f *testing.F) {
	f.Add(string(types.ReserveNowStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ReserveNowResponse()

			var failing []string

			statusItem := types.ReserveNowStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := reservenow.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
