package sendlocallist

import (
	"errors"
	"slices"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// requestSection is the section of Part 2 that defines
	// SendLocalListRequest.
	requestSection = "Messages 1.50.1"
	// requestUpdateTypeRule is the description of updateType in section 1.50.1.
	requestUpdateTypeRule = "Required. This contains the type of update " +
		"(full or differential) of this request."
	// requestUniqueRule is the rule of localAuthorizationList in section
	// 1.50.1.
	requestUniqueRule = "All IdTokens in the localAuthorizationList MUST " +
		"be unique, no duplicate values are allowed."
	// idTokenInfoRule is the rule of idTokenInfo in AuthorizationData,
	// section 2.4.
	idTokenInfoRule = "Optional. Required when UpdateType is Full. This " +
		"contains information about authorization status, expiry and " +
		"group id. For a Differential update the following applies: If " +
		"this element is present, then this entry SHALL be added or " +
		"updated in the Local Authorization List. If this element is " +
		"absent, the entry for this IdToken in the Local " +
		"Authorization List SHALL be deleted."
	// authorizationDataSection is the section of Part 2 that defines
	// AuthorizationData.
	authorizationDataSection = "Datatypes 2.4"
	// localAuthorizationListField is the spec name of
	// localAuthorizationList.
	localAuthorizationListField = "localAuthorizationList"
	// idTokenPath is the path of idToken inside an item of
	// localAuthorizationList.
	idTokenPath = ".idToken"
	// idTokenInfoPath is the path of idTokenInfo inside an item of
	// localAuthorizationList.
	idTokenInfoPath = ".idTokenInfo"
	// idTokenType is the OCPP type of idToken.
	idTokenType = "IdTokenType"
	// idTokenInfoType is the OCPP type of idTokenInfo.
	idTokenInfoType = "IdTokenInfoType"
)

// RequestFields holds the fields of a SendLocalListRequest message (section
// 1.50.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// VersionNumber is versionNumber, integer, 1..1. Spec: "Required. In case
	// of a full update this is the version number of the full list. In case of
	// a differential update it is the version number of the list after the
	// update has been applied."
	VersionNumber types.Integer
	// UpdateType is updateType, [types.UpdateEnumType], 1..1. Spec: "Required.
	// This contains the type of update (full or differential) of this request."
	UpdateType types.UpdateEnumType
	// LocalAuthorizationList is localAuthorizationList,
	// [types.AuthorizationData], 0..*. Spec: "Optional. This contains the Local
	// Authorization List entries."
	LocalAuthorizationList []types.AuthorizationData
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 SendLocalListRequest message. Spec: "This contains
// the field definition of the SendLocalListRequest PDU sent by the CSMS to the
// Charging Station. If no (empty) localAuthorizationList is given and the
// updateType is Full, all IdTokens are removed from the list. Requesting a
// Differential update without or with empty localAuthorizationList will have no
// effect on the list. All IdTokens in the localAuthorizationList MUST be
// unique, no duplicate values are allowed."
//
// Fields: versionNumber (integer, 1..1), updateType ([types.UpdateEnumType],
// 1..1), localAuthorizationList ([types.AuthorizationData], 0..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.50.1
// SendLocalListRequest.
type Request struct {
	versionNumber          types.Integer
	updateType             types.UpdateEnumType
	localAuthorizationList []types.AuthorizationData
	customData             *types.CustomDataType
}

// NewRequest returns the SendLocalListRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - updateType: required, and a value of [types.UpdateEnumType] (section
//     3.85). The empty string wraps [types.ErrEmptyValue].
//   - localAuthorizationList: a value built by [types.NewAuthorizationData],
//     not the zero value AuthorizationData{}, which breaks the rules of its
//     type.
//   - localAuthorizationList: "All IdTokens in the localAuthorizationList
//     MUST be unique, no duplicate values are allowed." Two IdTokens are the
//     same when their idToken values are equal, compared case-insensitively
//     as identifierString requires, and their types are equal. The error is
//     for the later item, such as "localAuthorizationList[1].idToken", and
//     wraps [types.ErrInvalidValue].
//   - localAuthorizationList: when updateType is Full, each item needs
//     idTokenInfo. Section 2.4 says of idTokenInfo: "Required when
//     UpdateType is Full." The error is for the item, such as
//     "localAuthorizationList[0].idTokenInfo", and wraps
//     [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"updateType",
			"UpdateEnumType",
			fields.UpdateType,
			requestUpdateTypeRule,
			requestSection,
			"Enumerations 3.85",
		),
		check.ClassItems(
			"localAuthorizationList",
			fields.LocalAuthorizationList,
			types.NewAuthorizationData,
		),
		checkUnique(fields.LocalAuthorizationList),
		checkFull(fields),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		versionNumber:          fields.VersionNumber,
		updateType:             fields.UpdateType,
		localAuthorizationList: clone.Slice(fields.LocalAuthorizationList),
		customData:             clone.Pointer(fields.CustomData),
	}, nil
}

// VersionNumber returns versionNumber (section 1.50.1): "In case of a full
// update this is the version number of the full list. In case of a differential
// update it is the version number of the list after the update has been
// applied."
func (r Request) VersionNumber() types.Integer {
	return r.versionNumber
}

// UpdateType returns updateType (section 1.50.1): "This contains the type of
// update (full or differential) of this request."
func (r Request) UpdateType() types.UpdateEnumType {
	return r.updateType
}

// LocalAuthorizationList returns a copy of localAuthorizationList (section
// 1.50.1): "This contains the Local Authorization List entries." It copies the
// list on each call: call it once and keep the result.
func (r Request) LocalAuthorizationList() []types.AuthorizationData {
	return clone.Slice(r.localAuthorizationList)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}

// checkUnique returns a [*types.ValidationError] for each item of list
// whose IdToken an earlier item already has (section 1.50.1).
func checkUnique(list []types.AuthorizationData) error {
	var errs []error

	for index, item := range list {
		idToken := item.IdToken()

		duplicate := slices.ContainsFunc(
			list[:index],
			func(earlier types.AuthorizationData) bool {
				return sameIdToken(earlier.IdToken(), idToken)
			},
		)
		if duplicate {
			errs = append(errs, check.Invalid(
				check.Index(localAuthorizationListField, index)+idTokenPath,
				idTokenType,
				idToken.IdToken().Value(),
				requestUniqueRule,
				requestSection,
			))
		}
	}

	return errors.Join(errs...)
}

// sameIdToken reports whether two IdTokens are the same: equal idToken
// values, compared case-insensitively, and equal types.
func sameIdToken(first, second types.IdTokenType) bool {
	return first.IdToken().Equal(second.IdToken()) &&
		first.Type() == second.Type()
}

// checkFull returns a [*types.ValidationError] for each item of
// localAuthorizationList without idTokenInfo when updateType is Full
// (section 2.4).
func checkFull(fields RequestFields) error {
	if fields.UpdateType != types.UpdateEnumTypeFull {
		return nil
	}

	var errs []error

	for index, item := range fields.LocalAuthorizationList {
		if item.IdTokenInfo() == nil {
			errs = append(errs, check.Empty(
				check.Index(localAuthorizationListField, index)+
					idTokenInfoPath,
				idTokenInfoType,
				idTokenInfoRule,
				authorizationDataSection,
			))
		}
	}

	return errors.Join(errs...)
}
