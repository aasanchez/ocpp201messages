//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/setdisplaymessage"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzSetDisplayMessageResponse fuzzes the rules of status in
// setdisplaymessage.NewResponse.
func FuzzSetDisplayMessageResponse(f *testing.F) {
	f.Add(string(types.DisplayMessageStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetDisplayMessageResponse()

			var failing []string

			statusItem := types.DisplayMessageStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setdisplaymessage.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
