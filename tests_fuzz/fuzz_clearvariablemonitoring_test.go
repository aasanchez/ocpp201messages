//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp201messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzClearVariableMonitoringRequest fuzzes the rules of id in
// clearvariablemonitoring.NewRequest.
func FuzzClearVariableMonitoringRequest(f *testing.F) {
	const (
		idValueMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			idValueCount uint8,
		) {
			fields := sample.ClearVariableMonitoringRequest()

			var failing []string

			fields.Id = slices.Repeat(
				[]types.Integer{fields.Id[firstItem]},
				int(idValueCount),
			)
			failing = failIf(failing, "id", int(idValueCount) < idValueMinItems)

			_, err := clearvariablemonitoring.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzClearVariableMonitoringResponse fuzzes the rules of clearMonitoringResult
// in clearvariablemonitoring.NewResponse.
func FuzzClearVariableMonitoringResponse(f *testing.F) {
	const (
		monitoringResultMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			monitoringResultCount uint8,
		) {
			fields := sample.ClearVariableMonitoringResponse()

			var failing []string

			fields.ClearMonitoringResult = slices.Repeat(
				[]types.ClearMonitoringResultType{
					fields.ClearMonitoringResult[firstItem],
				},
				int(monitoringResultCount),
			)
			failing = failIf(
				failing,
				"clearMonitoringResult",
				int(monitoringResultCount) < monitoringResultMinItems,
			)

			_, err := clearvariablemonitoring.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
