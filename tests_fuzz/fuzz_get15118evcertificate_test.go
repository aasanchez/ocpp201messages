//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/get15118evcertificate"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzGet15118EVCertificateRequest fuzzes the rules of action in
// get15118evcertificate.NewRequest.
func FuzzGet15118EVCertificateRequest(f *testing.F) {
	f.Add(string(types.CertificateActionEnumTypeInstall))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			action string,
		) {
			fields := sample.Get15118EVCertificateRequest()

			var failing []string

			actionItem := types.CertificateActionEnumType(action)
			actionBad := !actionItem.IsValid()
			fields.Action = actionItem
			failing = failIf(failing, "action", actionBad)

			_, err := get15118evcertificate.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGet15118EVCertificateResponse fuzzes the rules of status in
// get15118evcertificate.NewResponse.
func FuzzGet15118EVCertificateResponse(f *testing.F) {
	f.Add(string(types.Iso15118EVCertificateStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.Get15118EVCertificateResponse()

			var failing []string

			statusItem := types.Iso15118EVCertificateStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := get15118evcertificate.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
