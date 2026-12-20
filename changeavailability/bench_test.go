//go:build !functional && !integration

package changeavailability_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/changeavailability"
	"github.com/evcorehq/ocpp201messages/internal/testutil"
	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ChangeAvailability, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ChangeAvailabilityRequest,
		changeavailability.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ChangeAvailabilityResponse,
		changeavailability.NewResponse,
	))
}
