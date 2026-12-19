//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp201messages/notifycustomerinformation"
)

// FuzzNotifyCustomerInformationRequest fuzzes the rules of seqNo in
// notifycustomerinformation.NewRequest.
func FuzzNotifyCustomerInformationRequest(f *testing.F) {
	const (
		seqNoMin      = 0
		seqNoBelowMin = -1
	)

	f.Add(seqNoMin)
	f.Add(seqNoBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			seqNo int,
		) {
			fields := sample.NotifyCustomerInformationRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)

			_, err := notifycustomerinformation.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
