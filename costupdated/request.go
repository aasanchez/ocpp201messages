package costupdated

import (
	"errors"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

// RequestFields holds the fields of a CostUpdatedRequest message (section
// 1.11.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// TotalCost is totalCost, decimal, 1..1. Spec: "Required. Current total
	// cost, based on the information known by the CSMS, of the transaction
	// including taxes. In the currency configured with the configuration
	// Variable: [Currency]"
	TotalCost types.Decimal
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. Transaction Id of the transaction the current cost are asked
	// for."
	TransactionId types.IdentifierString36
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 CostUpdatedRequest message. Spec: "This contains
// the field definition of the CostUpdatedRequest PDU sent by the CSMS to the
// Charging Station. With this request the CSMS can send the current cost of a
// transaction to a Charging Station."
//
// Fields: totalCost (decimal, 1..1), transactionId (identifierString[0..36],
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.11.1
// CostUpdatedRequest.
type Request struct {
	totalCost     types.Decimal
	transactionId types.IdentifierString36
	customData    *types.CustomDataType
}

// NewRequest returns the CostUpdatedRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - Every decimal of the message, also inside a class: at most six decimal
//     places. The message goes towards the Charging Station, and Part 2,
//     Generic, section 2.1.4 says: "The decimal sent towards the Charging
//     Station SHALL NOT have more than six decimal places." The Field is the
//     path of the decimal.
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Decimals(fields),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		totalCost:     fields.TotalCost,
		transactionId: fields.TransactionId,
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// TotalCost returns totalCost (section 1.11.1): "Current total cost, based on
// the information known by the CSMS, of the transaction including taxes. In the
// currency configured with the configuration Variable: [Currency]"
func (r Request) TotalCost() types.Decimal {
	return r.totalCost
}

// TransactionId returns transactionId (section 1.11.1): "Transaction Id of the
// transaction the current cost are asked for."
func (r Request) TransactionId() types.IdentifierString36 {
	return r.transactionId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
