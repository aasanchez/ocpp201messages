//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/customerinformation"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzCustomerInformationResponse fuzzes the rules of status in
// customerinformation.NewResponse.
func FuzzCustomerInformationResponse(f *testing.F) {
	f.Add(string(types.CustomerInformationStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.CustomerInformationResponse()

			var failing []string

			statusItem := types.CustomerInformationStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := customerinformation.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
