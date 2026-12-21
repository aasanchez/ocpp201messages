//go:build !functional && !integration

package notifycustomerinformation_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil"
	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp201messages/notifycustomerinformation"
)

// BenchmarkNew measures the constructors of NotifyCustomerInformation, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyCustomerInformationRequest,
		notifycustomerinformation.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyCustomerInformationResponse,
		testutil.NoError(notifycustomerinformation.NewResponse),
	))
}
