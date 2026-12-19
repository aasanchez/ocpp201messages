package notifyevent

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// requestSection is the section of Part 2 that defines NotifyEventRequest.
	requestSection = "Messages 1.38.1"
	// requestSeqNoType is the type of seqNo as the spec writes it.
	requestSeqNoType = "integer"
	// requestSeqNoRule is the rule of seqNo in section 1.38.1.
	requestSeqNoRule = "First message starts at 0."
	// requestSeqNoMin is the smallest value of seqNo.
	requestSeqNoMin = 0
	// requestEventDataMinItems is the least number of items of eventData
	// (1..*).
	requestEventDataMinItems = 1
	// requestEventDataMaxItems is the largest number of items of eventData
	// (1..*); 0 means no maximum.
	requestEventDataMaxItems = 0
	// requestEventDataRule is the description of eventData in section 1.38.1.
	requestEventDataRule = "Required. List of EventData. An EventData " +
		"element contains only the Component, Variable and " +
		"VariableMonitoring data that caused the event. The list of " +
		"EventData will usally contain one eventData element, but the " +
		"Charging Station may decide to group multiple events in one " +
		"notification. For example, when multiple events triggered at the " +
		"same time."
)

// RequestFields holds the fields of a NotifyEventRequest message (section
// 1.38.1). Build each field with its constructor in ocpp201types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// GeneratedAt is generatedAt, dateTime, 1..1. Spec: "Required. Timestamp of
	// the moment this message was generated at the Charging Station."
	GeneratedAt types.DateTime
	// Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator.
	// Indicates whether another part of the report follows in an upcoming
	// notifyEventRequest message. Default value when omitted is false."
	Tbc *bool
	// SeqNo is seqNo, integer, 1..1. Spec: "Required. Sequence number of this
	// message. First message starts at 0."
	SeqNo types.Integer
	// EventData is eventData, [types.EventDataType], 1..*. Spec: "Required.
	// List of EventData. An EventData element contains only the Component,
	// Variable and VariableMonitoring data that caused the event. The list of
	// EventData will usally contain one eventData element, but the Charging
	// Station may decide to group multiple events in one notification. For
	// example, when multiple events triggered at the same time."
	EventData []types.EventDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 NotifyEventRequest message. Spec: "This contains
// the field definition of the NotifyEventRequest PDU sent by the Charging
// Station to the CSMS."
//
// Fields: generatedAt (dateTime, 1..1), tbc (boolean, 0..1), seqNo (integer,
// 1..1), eventData ([types.EventDataType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.38.1
// NotifyEventRequest.
type Request struct {
	generatedAt types.DateTime
	tbc         *bool
	seqNo       types.Integer
	eventData   []types.EventDataType
	customData  *types.CustomDataType
}

// NewRequest returns the NotifyEventRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - seqNo: integer, at least 0: "First message starts at 0."
//   - eventData: at least one item (1..*).
//   - eventData: a value built by [types.NewEventDataType], not the zero value
//     EventDataType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"seqNo",
			requestSeqNoType,
			requestSeqNoRule,
			requestSection,
			fields.SeqNo,
			requestSeqNoMin,
			math.MaxInt32,
		),
		check.Items(
			"eventData",
			"EventDataType",
			requestEventDataRule,
			requestSection,
			len(fields.EventData),
			requestEventDataMinItems,
			requestEventDataMaxItems,
		),
		check.ClassItems(
			"eventData",
			fields.EventData,
			types.NewEventDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		generatedAt: fields.GeneratedAt,
		tbc:         clone.Pointer(fields.Tbc),
		seqNo:       fields.SeqNo,
		eventData:   clone.Slice(fields.EventData),
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// GeneratedAt returns generatedAt (section 1.38.1): "Timestamp of the moment
// this message was generated at the Charging Station."
func (r Request) GeneratedAt() types.DateTime {
	return r.generatedAt
}

// Tbc returns a copy of tbc (section 1.38.1), or nil if the field is absent:
// "'to be continued' indicator. Indicates whether another part of the report
// follows in an upcoming notifyEventRequest message. Default value when omitted
// is false."
func (r Request) Tbc() *bool {
	return clone.Pointer(r.tbc)
}

// SeqNo returns seqNo (section 1.38.1): "Sequence number of this message. First
// message starts at 0."
func (r Request) SeqNo() types.Integer {
	return r.seqNo
}

// EventData returns a copy of eventData (section 1.38.1): "List of EventData.
// An EventData element contains only the Component, Variable and
// VariableMonitoring data that caused the event. The list of EventData will
// usally contain one eventData element, but the Charging Station may decide to
// group multiple events in one notification. For example, when multiple events
// triggered at the same time." It copies the list on each call: call it once
// and keep the result.
func (r Request) EventData() []types.EventDataType {
	return clone.Slice(r.eventData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
