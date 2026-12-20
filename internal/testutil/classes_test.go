//go:build !functional && !integration

package testutil_test

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/internal/testutil"
)

// TestClasses checks that every builder of testutil builds a valid value:
// each one panics if the constructor of its class returns an error.
//
//nolint:funlen,revive // One line for each class of ocpp201types.
func TestClasses(t *testing.T) {
	t.Parallel()

	builders := map[string]func(){
		"ACChargingParametersType": func() {
			_ = testutil.ACChargingParametersType()
		},
		"APNType": func() {
			_ = testutil.APNType()
		},
		"AdditionalInfoType": func() {
			_ = testutil.AdditionalInfoType()
		},
		"AuthorizationData": func() {
			_ = testutil.AuthorizationData()
		},
		"CertificateHashDataChainType": func() {
			_ = testutil.CertificateHashDataChainType()
		},
		"CertificateHashDataType": func() {
			_ = testutil.CertificateHashDataType()
		},
		"ChargingLimitType": func() {
			_ = testutil.ChargingLimitType()
		},
		"ChargingNeedsType": func() {
			_ = testutil.ChargingNeedsType()
		},
		"ChargingProfileCriterionType": func() {
			_ = testutil.ChargingProfileCriterionType()
		},
		"ChargingProfileType": func() {
			_ = testutil.ChargingProfileType()
		},
		"ChargingSchedulePeriodType": func() {
			_ = testutil.ChargingSchedulePeriodType()
		},
		"ChargingScheduleType": func() {
			_ = testutil.ChargingScheduleType()
		},
		"ChargingStationType": func() {
			_ = testutil.ChargingStationType()
		},
		"ClearChargingProfileType": func() {
			_ = testutil.ClearChargingProfileType()
		},
		"ClearMonitoringResultType": func() {
			_ = testutil.ClearMonitoringResultType()
		},
		"ComponentType": func() {
			_ = testutil.ComponentType()
		},
		"ComponentVariableType": func() {
			_ = testutil.ComponentVariableType()
		},
		"CompositeScheduleType": func() {
			_ = testutil.CompositeScheduleType()
		},
		"ConsumptionCostType": func() {
			_ = testutil.ConsumptionCostType()
		},
		"CostType": func() {
			_ = testutil.CostType()
		},
		"CustomDataType": func() {
			_ = testutil.CustomDataType()
		},
		"DCChargingParametersType": func() {
			_ = testutil.DCChargingParametersType()
		},
		"EVSEType": func() {
			_ = testutil.EVSEType()
		},
		"EventDataType": func() {
			_ = testutil.EventDataType()
		},
		"FirmwareType": func() {
			_ = testutil.FirmwareType()
		},
		"GetVariableDataType": func() {
			_ = testutil.GetVariableDataType()
		},
		"GetVariableResultType": func() {
			_ = testutil.GetVariableResultType()
		},
		"IdTokenInfoType": func() {
			_ = testutil.IdTokenInfoType()
		},
		"IdTokenType": func() {
			_ = testutil.IdTokenType()
		},
		"LogParametersType": func() {
			_ = testutil.LogParametersType()
		},
		"MessageContentType": func() {
			_ = testutil.MessageContentType()
		},
		"MessageInfoType": func() {
			_ = testutil.MessageInfoType()
		},
		"MeterValueType": func() {
			_ = testutil.MeterValueType()
		},
		"ModemType": func() {
			_ = testutil.ModemType()
		},
		"MonitoringDataType": func() {
			_ = testutil.MonitoringDataType()
		},
		"NetworkConnectionProfileType": func() {
			_ = testutil.NetworkConnectionProfileType()
		},
		"OCSPRequestDataType": func() {
			_ = testutil.OCSPRequestDataType()
		},
		"RelativeTimeIntervalType": func() {
			_ = testutil.RelativeTimeIntervalType()
		},
		"ReportDataType": func() {
			_ = testutil.ReportDataType()
		},
		"SalesTariffEntryType": func() {
			_ = testutil.SalesTariffEntryType()
		},
		"SalesTariffType": func() {
			_ = testutil.SalesTariffType()
		},
		"SampledValueType": func() {
			_ = testutil.SampledValueType()
		},
		"SetMonitoringDataType": func() {
			_ = testutil.SetMonitoringDataType()
		},
		"SetMonitoringResultType": func() {
			_ = testutil.SetMonitoringResultType()
		},
		"SetVariableDataType": func() {
			_ = testutil.SetVariableDataType()
		},
		"SetVariableResultType": func() {
			_ = testutil.SetVariableResultType()
		},
		"SignedMeterValueType": func() {
			_ = testutil.SignedMeterValueType()
		},
		"StatusInfoType": func() {
			_ = testutil.StatusInfoType()
		},
		"TransactionType": func() {
			_ = testutil.TransactionType()
		},
		"UnitOfMeasureType": func() {
			_ = testutil.UnitOfMeasureType()
		},
		"VPNType": func() {
			_ = testutil.VPNType()
		},
		"VariableAttributeType": func() {
			_ = testutil.VariableAttributeType()
		},
		"VariableCharacteristicsType": func() {
			_ = testutil.VariableCharacteristicsType()
		},
		"VariableMonitoringType": func() {
			_ = testutil.VariableMonitoringType()
		},
		"VariableType": func() {
			_ = testutil.VariableType()
		},
	}

	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			build()
		})
	}
}
