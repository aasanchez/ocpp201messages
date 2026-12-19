//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/reset"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzResetRequest fuzzes the rules of type in reset.NewRequest.
func FuzzResetRequest(f *testing.F) {
	f.Add(string(types.ResetEnumTypeImmediate))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			typ string,
		) {
			fields := sample.ResetRequest()

			var failing []string

			typItem := types.ResetEnumType(typ)
			typBad := !typItem.IsValid()
			fields.Type = typItem
			failing = failIf(failing, "type", typBad)

			_, err := reset.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzResetResponse fuzzes the rules of status in reset.NewResponse.
func FuzzResetResponse(f *testing.F) {
	f.Add(string(types.ResetStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ResetResponse()

			var failing []string

			statusItem := types.ResetStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := reset.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
