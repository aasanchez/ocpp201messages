//go:build !functional && !integration

package testutil_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil"
	types "github.com/evcorehq/ocpp201types"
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
