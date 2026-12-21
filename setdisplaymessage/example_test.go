//go:build !functional && !integration

package setdisplaymessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/setdisplaymessage"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	const (
		idNumber = 1
	)

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	content, err := types.NewString512("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	messageContent, err := types.NewMessageContentType(
		types.MessageContentTypeFields{
			Format:     types.MessageFormatEnumTypeASCII,
			Language:   nil,
			Content:    content,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	messageInfo, err := types.NewMessageInfoType(types.MessageInfoTypeFields{
		Id:            idValue,
		Priority:      types.MessagePriorityEnumTypeAlwaysFront,
		State:         nil,
		StartDateTime: nil,
		EndDateTime:   nil,
		TransactionId: nil,
		Message:       messageContent,
		Display:       nil,
		CustomData:    nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setdisplaymessage.NewRequest(
		setdisplaymessage.RequestFields{
			Message:    messageInfo,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("message:", request.Message())
	// Output:
	// message: MessageInfoType{id: 1, priority: AlwaysFront, message: MessageContentType{format: ASCII, content: example}}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.DisplayMessageStatusEnumTypeAccepted

	response, err := setdisplaymessage.NewResponse(
		setdisplaymessage.ResponseFields{
			Status:     status,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
