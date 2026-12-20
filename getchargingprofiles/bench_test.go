//go:build !functional && !integration

package getchargingprofiles_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/getchargingprofiles"
	"github.com/evcorehq/ocpp201messages/internal/testutil"
	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetChargingProfiles, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetChargingProfilesRequest,
		testutil.NoError(getchargingprofiles.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetChargingProfilesResponse,
		getchargingprofiles.NewResponse,
	))
}
