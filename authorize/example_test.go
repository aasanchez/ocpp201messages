//go:build !functional && !integration

package authorize_test

import (
	"fmt"

	"github.com/evcorehq/ocpp201messages/authorize"
	types "github.com/evcorehq/ocpp201types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp201types.
func ExampleNewRequest() {
	idToken, err := types.NewIdentifierString36("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken2, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           types.IdTokenEnumTypeCentral,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := authorize.NewRequest(authorize.RequestFields{
		Certificate:                 nil,
		IdToken:                     idToken2,
		Iso15118CertificateHashData: nil,
		CustomData:                  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("idToken:", request.IdToken())
	// Output:
	// idToken: IdTokenType{idToken: 04A1B2C3, type: Central}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp201types.
func ExampleNewResponse() {
	status := types.AuthorizationStatusEnumTypeAccepted

	idTokenInfo, err := types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              status,
		CacheExpiryDateTime: nil,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := authorize.NewResponse(authorize.ResponseFields{
		CertificateStatus: nil,
		IdTokenInfo:       idTokenInfo,
		CustomData:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("idTokenInfo:", response.IdTokenInfo())
	// Output:
	// idTokenInfo: IdTokenInfoType{status: Accepted}
}
