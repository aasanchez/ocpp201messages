//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/cleardisplaymessage"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzClearDisplayMessageResponse fuzzes the rules of status in
// cleardisplaymessage.NewResponse.
func FuzzClearDisplayMessageResponse(f *testing.F) {
	f.Add(string(types.ClearMessageStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ClearDisplayMessageResponse()

			var failing []string

			statusItem := types.ClearMessageStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := cleardisplaymessage.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
