//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/reservationstatusupdate"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzReservationStatusUpdateRequest fuzzes the rules of
// reservationUpdateStatus in reservationstatusupdate.NewRequest.
func FuzzReservationStatusUpdateRequest(f *testing.F) {
	f.Add(string(types.ReservationUpdateStatusEnumTypeExpired))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			updateStatus string,
		) {
			fields := sample.ReservationStatusUpdateRequest()

			var failing []string

			updateStatusItem := types.ReservationUpdateStatusEnumType(
				updateStatus,
			)
			updateStatusBad := !updateStatusItem.IsValid()
			fields.ReservationUpdateStatus = updateStatusItem
			failing = failIf(
				failing,
				"reservationUpdateStatus",
				updateStatusBad,
			)

			_, err := reservationstatusupdate.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
