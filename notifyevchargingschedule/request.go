package notifyevchargingschedule

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp201messages/internal/check"
	"github.com/aasanchez/ocpp201messages/internal/clone"
	types "github.com/aasanchez/ocpp201types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyEVChargingScheduleRequest.
	requestSection = "Messages 1.37.1"
	// requestEvseIdType is the type of evseId as the spec writes it.
	requestEvseIdType = "integer"
	// requestEvseIdRule is the rule of evseId in section 1.37.1.
	requestEvseIdRule = "EvseId must be > 0."
	// requestEvseIdMin is the smallest value of evseId.
	requestEvseIdMin = 1
)

// RequestFields holds the fields of a NotifyEVChargingScheduleRequest message
// (section 1.37.1). Build each field with its constructor in ocpp201types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// TimeBase is timeBase, dateTime, 1..1. Spec: "Required. Periods contained
	// in the charging profile are relative to this point in time."
	TimeBase types.DateTime
	// EvseId is evseId, integer, 1..1. Spec: "Required. The charging schedule
	// contained in this notification applies to an EVSE. EvseId must be > 0."
	EvseId types.Integer
	// ChargingSchedule is chargingSchedule, [types.ChargingScheduleType], 1..1.
	// Spec: "Required. Planned energy consumption of the EV over time. Always
	// relative to timeBase."
	ChargingSchedule types.ChargingScheduleType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.0.1 NotifyEVChargingScheduleRequest message. Spec: "The
// Charging Station uses this message to communicate the charging schedule as
// calculated by the EV to the CSMS."
//
// Fields: timeBase (dateTime, 1..1), evseId (integer, 1..1), chargingSchedule
// ([types.ChargingScheduleType], 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.0.1 Edition 4, Part 2, Messages, section 1.37.1
// NotifyEVChargingScheduleRequest.
type Request struct {
	timeBase         types.DateTime
	evseId           types.Integer
	chargingSchedule types.ChargingScheduleType
	customData       *types.CustomDataType
}

// NewRequest returns the NotifyEVChargingScheduleRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, at least 1: "EvseId must be > 0."
//   - chargingSchedule: a value built by [types.NewChargingScheduleType], not
//     the zero value ChargingScheduleType{}, which breaks the rules of its
//     type.
//
// Each field type checks its own rules in its constructor in ocpp201types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"evseId",
			requestEvseIdType,
			requestEvseIdRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.Class(
			"chargingSchedule",
			fields.ChargingSchedule,
			types.NewChargingScheduleType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		timeBase:         fields.TimeBase,
		evseId:           fields.EvseId,
		chargingSchedule: fields.ChargingSchedule,
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// TimeBase returns timeBase (section 1.37.1): "Periods contained in the
// charging profile are relative to this point in time."
func (r Request) TimeBase() types.DateTime {
	return r.timeBase
}

// EvseId returns evseId (section 1.37.1): "The charging schedule contained in
// this notification applies to an EVSE. EvseId must be > 0."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ChargingSchedule returns chargingSchedule (section 1.37.1): "Planned energy
// consumption of the EV over time. Always relative to timeBase."
func (r Request) ChargingSchedule() types.ChargingScheduleType {
	return r.chargingSchedule
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
