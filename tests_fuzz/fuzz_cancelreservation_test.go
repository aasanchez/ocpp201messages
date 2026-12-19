//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/cancelreservation"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzCancelReservationResponse fuzzes the rules of status in
// cancelreservation.NewResponse.
func FuzzCancelReservationResponse(f *testing.F) {
	f.Add(string(types.CancelReservationStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.CancelReservationResponse()

			var failing []string

			statusItem := types.CancelReservationStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := cancelreservation.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
