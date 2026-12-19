//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/getdisplaymessages"
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp201types"
)

// FuzzGetDisplayMessagesRequest fuzzes the rules of priority and state in
// getdisplaymessages.NewRequest.
func FuzzGetDisplayMessagesRequest(f *testing.F) {
	f.Add(
		string(types.MessagePriorityEnumTypeAlwaysFront),
		string(types.MessageStateEnumTypeCharging),
	)
	f.Add(seedBogus, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			priority string,
			state string,
		) {
			fields := sample.GetDisplayMessagesRequest()

			var failing []string

			priorityItem := types.MessagePriorityEnumType(priority)
			priorityBad := !priorityItem.IsValid()
			fields.Priority = &priorityItem
			failing = failIf(failing, "priority", priorityBad)
			stateItem := types.MessageStateEnumType(state)
			stateBad := !stateItem.IsValid()
			fields.State = &stateItem
			failing = failIf(failing, "state", stateBad)

			_, err := getdisplaymessages.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetDisplayMessagesResponse fuzzes the rules of status in
// getdisplaymessages.NewResponse.
func FuzzGetDisplayMessagesResponse(f *testing.F) {
	f.Add(string(types.GetDisplayMessagesStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetDisplayMessagesResponse()

			var failing []string

			statusItem := types.GetDisplayMessagesStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getdisplaymessages.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
