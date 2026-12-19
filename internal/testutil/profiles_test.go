package testutil_test

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/internal/testutil"
	types "github.com/aasanchez/ocpp201types"
)

func TestTxProfile(t *testing.T) {
	t.Parallel()

	testutil.RequireEqual(
		t,
		"ChargingProfilePurpose",
		testutil.TxProfile().ChargingProfilePurpose(),
		types.ChargingProfilePurposeEnumTypeTxProfile,
	)
}
