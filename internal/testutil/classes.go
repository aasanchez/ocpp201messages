package testutil

import types "github.com/aasanchez/ocpp201types"

// ACChargingParametersType returns a valid ACChargingParametersType with its
// required fields.
func ACChargingParametersType() types.ACChargingParametersType {
	return types.NewACChargingParametersType(
		types.ACChargingParametersTypeFields{
			EnergyAmount: Integer(validInteger),
			EvMinCurrent: Integer(validInteger),
			EvMaxCurrent: Integer(validInteger),
			EvMaxVoltage: Integer(validInteger),
			CustomData:   nil,
		},
	)
}

// APNType returns a valid APNType with its required fields.
func APNType() types.APNType {
	return must(types.NewAPNType(types.APNTypeFields{
		Apn:                     String512(),
		ApnUserName:             nil,
		ApnPassword:             nil,
		SimPin:                  nil,
		PreferredNetwork:        nil,
		UseOnlyPreferredNetwork: nil,
		ApnAuthentication:       types.APNAuthenticationEnumTypeCHAP,
		CustomData:              nil,
	}))
}

// AdditionalInfoType returns a valid AdditionalInfoType with its required
// fields.
func AdditionalInfoType() types.AdditionalInfoType {
	return types.NewAdditionalInfoType(types.AdditionalInfoTypeFields{
		AdditionalIdToken: Identifier36(),
		Type:              String50(),
		CustomData:        nil,
	})
}

// AuthorizationData returns a valid AuthorizationData with its required fields.
func AuthorizationData() types.AuthorizationData {
	return must(types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTokenInfo: nil,
		IdToken:     IdTokenType(),
		CustomData:  nil,
	}))
}

// CertificateHashDataChainType returns a valid CertificateHashDataChainType
// with its required fields.
func CertificateHashDataChainType() types.CertificateHashDataChainType {
	return must(
		types.NewCertificateHashDataChainType(
			types.CertificateHashDataChainTypeFields{
				CertificateType:          types.GetCertificateIdUseEnumTypeV2GRootCertificate,
				CertificateHashData:      CertificateHashDataType(),
				ChildCertificateHashData: nil,
				CustomData:               nil,
			},
		),
	)
}

// CertificateHashDataType returns a valid CertificateHashDataType with its
// required fields.
func CertificateHashDataType() types.CertificateHashDataType {
	return must(
		types.NewCertificateHashDataType(types.CertificateHashDataTypeFields{
			HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
			IssuerNameHash: Identifier128(),
			IssuerKeyHash:  String128(),
			SerialNumber:   Identifier40(),
			CustomData:     nil,
		}),
	)
}

// ChargingLimitType returns a valid ChargingLimitType with its required fields.
func ChargingLimitType() types.ChargingLimitType {
	return must(types.NewChargingLimitType(types.ChargingLimitTypeFields{
		ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
		IsGridCritical:      nil,
		CustomData:          nil,
	}))
}

// ChargingNeedsType returns a valid ChargingNeedsType with its required fields.
func ChargingNeedsType() types.ChargingNeedsType {
	return must(types.NewChargingNeedsType(types.ChargingNeedsTypeFields{
		RequestedEnergyTransfer: types.EnergyTransferModeEnumTypeDC,
		DepartureTime:           nil,
		AcChargingParameters:    nil,
		DcChargingParameters:    nil,
		CustomData:              nil,
	}))
}

// ChargingProfileCriterionType returns a valid ChargingProfileCriterionType
// with its required fields.
func ChargingProfileCriterionType() types.ChargingProfileCriterionType {
	return must(
		types.NewChargingProfileCriterionType(
			types.ChargingProfileCriterionTypeFields{
				ChargingProfilePurpose: nil,
				StackLevel:             nil,
				ChargingProfileId:      nil,
				ChargingLimitSource:    nil,
				CustomData:             nil,
			},
		),
	)
}

// ChargingProfileType returns a valid ChargingProfileType with its required
// fields.
func ChargingProfileType() types.ChargingProfileType {
	return must(types.NewChargingProfileType(types.ChargingProfileTypeFields{
		Id:                     Integer(validInteger),
		StackLevel:             Integer(validInteger),
		ChargingProfilePurpose: types.ChargingProfilePurposeEnumTypeTxDefaultProfile,
		ChargingProfileKind:    types.ChargingProfileKindEnumTypeAbsolute,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		TransactionId:          nil,
		ChargingSchedule: []types.ChargingScheduleType{
			ChargingScheduleType(),
		},
		CustomData: nil,
	}))
}

// ChargingSchedulePeriodType returns a valid ChargingSchedulePeriodType with
// its required fields.
func ChargingSchedulePeriodType() types.ChargingSchedulePeriodType {
	return must(
		types.NewChargingSchedulePeriodType(
			types.ChargingSchedulePeriodTypeFields{
				StartPeriod:  Integer(validInteger),
				Limit:        Decimal(),
				NumberPhases: nil,
				PhaseToUse:   nil,
				CustomData:   nil,
			},
		),
	)
}

// ChargingScheduleType returns a valid ChargingScheduleType with its required
// fields.
func ChargingScheduleType() types.ChargingScheduleType {
	return must(types.NewChargingScheduleType(types.ChargingScheduleTypeFields{
		Id:               Integer(validInteger),
		StartSchedule:    nil,
		Duration:         nil,
		ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
		MinChargingRate:  nil,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
			ChargingSchedulePeriodType(),
		},
		SalesTariff: nil,
		CustomData:  nil,
	}))
}

// ChargingStationType returns a valid ChargingStationType with its required
// fields.
func ChargingStationType() types.ChargingStationType {
	return types.NewChargingStationType(types.ChargingStationTypeFields{
		SerialNumber:    nil,
		Model:           String20(),
		VendorName:      String50(),
		FirmwareVersion: nil,
		Modem:           nil,
		CustomData:      nil,
	})
}

// ClearChargingProfileType returns a valid ClearChargingProfileType with its
// required fields.
func ClearChargingProfileType() types.ClearChargingProfileType {
	return must(
		types.NewClearChargingProfileType(types.ClearChargingProfileTypeFields{
			EvseId:                 nil,
			ChargingProfilePurpose: nil,
			StackLevel:             nil,
			CustomData:             nil,
		}),
	)
}

// ClearMonitoringResultType returns a valid ClearMonitoringResultType with its
// required fields.
func ClearMonitoringResultType() types.ClearMonitoringResultType {
	return must(
		types.NewClearMonitoringResultType(
			types.ClearMonitoringResultTypeFields{
				Status:     types.ClearMonitoringStatusEnumTypeAccepted,
				Id:         Integer(validInteger),
				StatusInfo: nil,
				CustomData: nil,
			},
		),
	)
}

// ComponentType returns a valid ComponentType with its required fields.
func ComponentType() types.ComponentType {
	return must(types.NewComponentType(types.ComponentTypeFields{
		Name:       Identifier50(),
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	}))
}

// ComponentVariableType returns a valid ComponentVariableType with its required
// fields.
func ComponentVariableType() types.ComponentVariableType {
	return types.NewComponentVariableType(types.ComponentVariableTypeFields{
		Component:  ComponentType(),
		Variable:   nil,
		CustomData: nil,
	})
}

// CompositeScheduleType returns a valid CompositeScheduleType with its required
// fields.
func CompositeScheduleType() types.CompositeScheduleType {
	return must(
		types.NewCompositeScheduleType(types.CompositeScheduleTypeFields{
			EvseId:           Integer(validInteger),
			Duration:         Integer(validInteger),
			ScheduleStart:    DateTime(),
			ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
				ChargingSchedulePeriodType(),
			},
			CustomData: nil,
		}),
	)
}

// ConsumptionCostType returns a valid ConsumptionCostType with its required
// fields.
func ConsumptionCostType() types.ConsumptionCostType {
	return must(types.NewConsumptionCostType(types.ConsumptionCostTypeFields{
		StartValue: Decimal(),
		Cost:       []types.CostType{CostType()},
		CustomData: nil,
	}))
}

// CostType returns a valid CostType with its required fields.
func CostType() types.CostType {
	return must(types.NewCostType(types.CostTypeFields{
		CostKind:         types.CostKindEnumTypeCarbonDioxideEmission,
		Amount:           Integer(validInteger),
		AmountMultiplier: nil,
		CustomData:       nil,
	}))
}

// CustomDataType returns a valid CustomDataType with its required fields.
func CustomDataType() types.CustomDataType {
	return types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId:   String255(),
		Properties: nil,
	})
}

// DCChargingParametersType returns a valid DCChargingParametersType with its
// required fields.
func DCChargingParametersType() types.DCChargingParametersType {
	return must(
		types.NewDCChargingParametersType(types.DCChargingParametersTypeFields{
			EvMaxCurrent:     Integer(validInteger),
			EvMaxVoltage:     Integer(validInteger),
			EnergyAmount:     nil,
			EvMaxPower:       nil,
			StateOfCharge:    nil,
			EvEnergyCapacity: nil,
			FullSoC:          nil,
			BulkSoC:          nil,
			CustomData:       nil,
		}),
	)
}

// EVSEType returns a valid EVSEType with its required fields.
func EVSEType() types.EVSEType {
	return must(types.NewEVSEType(types.EVSETypeFields{
		Id:          Integer(validInteger),
		ConnectorId: nil,
		CustomData:  nil,
	}))
}

// EventDataType returns a valid EventDataType with its required fields.
func EventDataType() types.EventDataType {
	return must(types.NewEventDataType(types.EventDataTypeFields{
		EventId:               Integer(validInteger),
		Timestamp:             DateTime(),
		Trigger:               types.EventTriggerEnumTypeAlerting,
		Cause:                 nil,
		ActualValue:           String2500(),
		TechCode:              nil,
		TechInfo:              nil,
		Cleared:               nil,
		TransactionId:         nil,
		VariableMonitoringId:  nil,
		EventNotificationType: types.EventNotificationEnumTypeHardWiredNotification,
		Component:             ComponentType(),
		Variable:              VariableType(),
		CustomData:            nil,
	}))
}

// FirmwareType returns a valid FirmwareType with its required fields.
func FirmwareType() types.FirmwareType {
	return types.NewFirmwareType(types.FirmwareTypeFields{
		Location:           String512(),
		RetrieveDateTime:   DateTime(),
		InstallDateTime:    nil,
		SigningCertificate: nil,
		Signature:          nil,
		CustomData:         nil,
	})
}

// GetVariableDataType returns a valid GetVariableDataType with its required
// fields.
func GetVariableDataType() types.GetVariableDataType {
	return must(types.NewGetVariableDataType(types.GetVariableDataTypeFields{
		AttributeType: nil,
		Component:     ComponentType(),
		Variable:      VariableType(),
		CustomData:    nil,
	}))
}

// GetVariableResultType returns a valid GetVariableResultType with its required
// fields.
func GetVariableResultType() types.GetVariableResultType {
	return must(
		types.NewGetVariableResultType(types.GetVariableResultTypeFields{
			AttributeStatus:     types.GetVariableStatusEnumTypeAccepted,
			AttributeType:       nil,
			AttributeValue:      new(String2500()),
			Component:           ComponentType(),
			Variable:            VariableType(),
			AttributeStatusInfo: nil,
			CustomData:          nil,
		}),
	)
}

// IdTokenInfoType returns a valid IdTokenInfoType with its required fields.
func IdTokenInfoType() types.IdTokenInfoType {
	return must(types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              types.AuthorizationStatusEnumTypeAccepted,
		CacheExpiryDateTime: nil,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	}))
}

// IdTokenType returns a valid IdTokenType with its required fields.
func IdTokenType() types.IdTokenType {
	return must(types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        Identifier36(),
		Type:           types.IdTokenEnumTypeCentral,
		AdditionalInfo: nil,
		CustomData:     nil,
	}))
}

// LogParametersType returns a valid LogParametersType with its required fields.
func LogParametersType() types.LogParametersType {
	return types.NewLogParametersType(types.LogParametersTypeFields{
		RemoteLocation:  String512(),
		OldestTimestamp: nil,
		LatestTimestamp: nil,
		CustomData:      nil,
	})
}

// MessageContentType returns a valid MessageContentType with its required
// fields.
func MessageContentType() types.MessageContentType {
	return must(types.NewMessageContentType(types.MessageContentTypeFields{
		Format:     types.MessageFormatEnumTypeASCII,
		Language:   nil,
		Content:    String512(),
		CustomData: nil,
	}))
}

// MessageInfoType returns a valid MessageInfoType with its required fields.
func MessageInfoType() types.MessageInfoType {
	return must(types.NewMessageInfoType(types.MessageInfoTypeFields{
		Id:            Integer(validInteger),
		Priority:      types.MessagePriorityEnumTypeAlwaysFront,
		State:         nil,
		StartDateTime: nil,
		EndDateTime:   nil,
		TransactionId: nil,
		Message:       MessageContentType(),
		Display:       nil,
		CustomData:    nil,
	}))
}

// MeterValueType returns a valid MeterValueType with its required fields.
func MeterValueType() types.MeterValueType {
	return must(types.NewMeterValueType(types.MeterValueTypeFields{
		Timestamp:    DateTime(),
		SampledValue: []types.SampledValueType{SampledValueType()},
		CustomData:   nil,
	}))
}

// ModemType returns a valid ModemType with its required fields.
func ModemType() types.ModemType {
	return types.NewModemType(types.ModemTypeFields{
		Iccid:      nil,
		Imsi:       nil,
		CustomData: nil,
	})
}

// MonitoringDataType returns a valid MonitoringDataType with its required
// fields.
func MonitoringDataType() types.MonitoringDataType {
	return must(types.NewMonitoringDataType(types.MonitoringDataTypeFields{
		Component: ComponentType(),
		Variable:  VariableType(),
		VariableMonitoring: []types.VariableMonitoringType{
			VariableMonitoringType(),
		},
		CustomData: nil,
	}))
}

// NetworkConnectionProfileType returns a valid NetworkConnectionProfileType
// with its required fields.
func NetworkConnectionProfileType() types.NetworkConnectionProfileType {
	return must(
		types.NewNetworkConnectionProfileType(
			types.NetworkConnectionProfileTypeFields{
				OcppVersion:     types.OCPPVersionEnumTypeOCPP12,
				OcppTransport:   types.OCPPTransportEnumTypeJSON,
				OcppCsmsUrl:     String512(),
				MessageTimeout:  Integer(validInteger),
				SecurityProfile: Integer(validInteger),
				OcppInterface:   types.OCPPInterfaceEnumTypeWired0,
				Vpn:             nil,
				Apn:             nil,
				CustomData:      nil,
			},
		),
	)
}

// OCSPRequestDataType returns a valid OCSPRequestDataType with its required
// fields.
func OCSPRequestDataType() types.OCSPRequestDataType {
	return must(types.NewOCSPRequestDataType(types.OCSPRequestDataTypeFields{
		HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
		IssuerNameHash: Identifier128(),
		IssuerKeyHash:  String128(),
		SerialNumber:   Identifier40(),
		ResponderURL:   String512(),
		CustomData:     nil,
	}))
}

// RelativeTimeIntervalType returns a valid RelativeTimeIntervalType with its
// required fields.
func RelativeTimeIntervalType() types.RelativeTimeIntervalType {
	return types.NewRelativeTimeIntervalType(
		types.RelativeTimeIntervalTypeFields{
			Start:      Integer(validInteger),
			Duration:   nil,
			CustomData: nil,
		},
	)
}

// ReportDataType returns a valid ReportDataType with its required fields.
func ReportDataType() types.ReportDataType {
	return must(types.NewReportDataType(types.ReportDataTypeFields{
		Component: ComponentType(),
		Variable:  VariableType(),
		VariableAttribute: []types.VariableAttributeType{
			VariableAttributeType(),
		},
		VariableCharacteristics: nil,
		CustomData:              nil,
	}))
}

// SalesTariffEntryType returns a valid SalesTariffEntryType with its required
// fields.
func SalesTariffEntryType() types.SalesTariffEntryType {
	return must(types.NewSalesTariffEntryType(types.SalesTariffEntryTypeFields{
		EPriceLevel:          nil,
		RelativeTimeInterval: RelativeTimeIntervalType(),
		ConsumptionCost:      nil,
		CustomData:           nil,
	}))
}

// SalesTariffType returns a valid SalesTariffType with its required fields.
func SalesTariffType() types.SalesTariffType {
	return must(types.NewSalesTariffType(types.SalesTariffTypeFields{
		Id:                     Integer(validInteger),
		SalesTariffDescription: nil,
		NumEPriceLevels:        nil,
		SalesTariffEntry: []types.SalesTariffEntryType{
			SalesTariffEntryType(),
		},
		CustomData: nil,
	}))
}

// SampledValueType returns a valid SampledValueType with its required fields.
func SampledValueType() types.SampledValueType {
	return must(types.NewSampledValueType(types.SampledValueTypeFields{
		Value:            Decimal(),
		Context:          nil,
		Measurand:        nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	}))
}

// SetMonitoringDataType returns a valid SetMonitoringDataType with its required
// fields.
func SetMonitoringDataType() types.SetMonitoringDataType {
	return must(
		types.NewSetMonitoringDataType(types.SetMonitoringDataTypeFields{
			Id:          nil,
			Transaction: nil,
			Value:       Decimal(),
			Type:        types.MonitorEnumTypeUpperThreshold,
			Severity:    Integer(validInteger),
			Component:   ComponentType(),
			Variable:    VariableType(),
			CustomData:  nil,
		}),
	)
}

// SetMonitoringResultType returns a valid SetMonitoringResultType with its
// required fields.
func SetMonitoringResultType() types.SetMonitoringResultType {
	return must(
		types.NewSetMonitoringResultType(types.SetMonitoringResultTypeFields{
			Id:         nil,
			Status:     types.SetMonitoringStatusEnumTypeAccepted,
			Type:       types.MonitorEnumTypeUpperThreshold,
			Severity:   Integer(validInteger),
			Component:  ComponentType(),
			Variable:   VariableType(),
			StatusInfo: nil,
			CustomData: nil,
		}),
	)
}

// SetVariableDataType returns a valid SetVariableDataType with its required
// fields.
func SetVariableDataType() types.SetVariableDataType {
	return must(types.NewSetVariableDataType(types.SetVariableDataTypeFields{
		AttributeType:  nil,
		AttributeValue: String1000(),
		Component:      ComponentType(),
		Variable:       VariableType(),
		CustomData:     nil,
	}))
}

// SetVariableResultType returns a valid SetVariableResultType with its required
// fields.
func SetVariableResultType() types.SetVariableResultType {
	return must(
		types.NewSetVariableResultType(types.SetVariableResultTypeFields{
			AttributeType:       nil,
			AttributeStatus:     types.SetVariableStatusEnumTypeAccepted,
			Component:           ComponentType(),
			Variable:            VariableType(),
			AttributeStatusInfo: nil,
			CustomData:          nil,
		}),
	)
}

// SignedMeterValueType returns a valid SignedMeterValueType with its required
// fields.
func SignedMeterValueType() types.SignedMeterValueType {
	return types.NewSignedMeterValueType(types.SignedMeterValueTypeFields{
		SignedMeterData: String2500(),
		SigningMethod:   String50(),
		EncodingMethod:  String50(),
		PublicKey:       String2500(),
		CustomData:      nil,
	})
}

// StatusInfoType returns a valid StatusInfoType with its required fields.
func StatusInfoType() types.StatusInfoType {
	return types.NewStatusInfoType(types.StatusInfoTypeFields{
		ReasonCode:     String20(),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
}

// TransactionType returns a valid TransactionType with its required fields.
func TransactionType() types.TransactionType {
	return must(types.NewTransactionType(types.TransactionTypeFields{
		TransactionId:     Identifier36(),
		ChargingState:     nil,
		TimeSpentCharging: nil,
		StoppedReason:     nil,
		RemoteStartId:     nil,
		CustomData:        nil,
	}))
}

// UnitOfMeasureType returns a valid UnitOfMeasureType with its required fields.
func UnitOfMeasureType() types.UnitOfMeasureType {
	return types.NewUnitOfMeasureType(types.UnitOfMeasureTypeFields{
		Unit:       nil,
		Multiplier: nil,
		CustomData: nil,
	})
}

// VPNType returns a valid VPNType with its required fields.
func VPNType() types.VPNType {
	return must(types.NewVPNType(types.VPNTypeFields{
		Server:     String512(),
		User:       String20(),
		Group:      nil,
		Password:   String20(),
		Key:        String255(),
		Type:       types.VPNEnumTypeIKEv2,
		CustomData: nil,
	}))
}

// VariableAttributeType returns a valid VariableAttributeType with its required
// fields.
func VariableAttributeType() types.VariableAttributeType {
	return must(
		types.NewVariableAttributeType(types.VariableAttributeTypeFields{
			Type:       nil,
			Value:      new(String2500()),
			Mutability: nil,
			Persistent: nil,
			Constant:   nil,
			CustomData: nil,
		}),
	)
}

// VariableCharacteristicsType returns a valid VariableCharacteristicsType with
// its required fields.
func VariableCharacteristicsType() types.VariableCharacteristicsType {
	return must(
		types.NewVariableCharacteristicsType(
			types.VariableCharacteristicsTypeFields{
				Unit:               nil,
				DataType:           types.DataEnumTypeString,
				MinLimit:           nil,
				MaxLimit:           nil,
				ValuesList:         nil,
				SupportsMonitoring: true,
				CustomData:         nil,
			},
		),
	)
}

// VariableMonitoringType returns a valid VariableMonitoringType with its
// required fields.
func VariableMonitoringType() types.VariableMonitoringType {
	return must(
		types.NewVariableMonitoringType(types.VariableMonitoringTypeFields{
			Id:          Integer(validInteger),
			Transaction: true,
			Value:       Decimal(),
			Type:        types.MonitorEnumTypeUpperThreshold,
			Severity:    Integer(validInteger),
			CustomData:  nil,
		}),
	)
}

// VariableType returns a valid VariableType with its required fields.
func VariableType() types.VariableType {
	return types.NewVariableType(types.VariableTypeFields{
		Name:       Identifier50(),
		Instance:   nil,
		CustomData: nil,
	})
}
