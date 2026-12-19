// Package sample builds, for each message of ocpp201messages, the fields of
// a valid Request and Response with every field set. The race, fuzz and
// bench suites start from them.
package sample

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/authorize"
	"github.com/aasanchez/ocpp201messages/bootnotification"
	"github.com/aasanchez/ocpp201messages/cancelreservation"
	"github.com/aasanchez/ocpp201messages/certificatesigned"
	"github.com/aasanchez/ocpp201messages/changeavailability"
	"github.com/aasanchez/ocpp201messages/clearcache"
	"github.com/aasanchez/ocpp201messages/clearchargingprofile"
	"github.com/aasanchez/ocpp201messages/cleardisplaymessage"
	"github.com/aasanchez/ocpp201messages/clearedcharginglimit"
	"github.com/aasanchez/ocpp201messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/costupdated"
	"github.com/aasanchez/ocpp201messages/customerinformation"
	"github.com/aasanchez/ocpp201messages/datatransfer"
	"github.com/aasanchez/ocpp201messages/deletecertificate"
	"github.com/aasanchez/ocpp201messages/firmwarestatusnotification"
	"github.com/aasanchez/ocpp201messages/get15118evcertificate"
	"github.com/aasanchez/ocpp201messages/getbasereport"
	"github.com/aasanchez/ocpp201messages/getcertificatestatus"
	"github.com/aasanchez/ocpp201messages/getchargingprofiles"
	"github.com/aasanchez/ocpp201messages/getcompositeschedule"
	"github.com/aasanchez/ocpp201messages/getdisplaymessages"
	"github.com/aasanchez/ocpp201messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp201messages/getlocallistversion"
	"github.com/aasanchez/ocpp201messages/getlog"
	"github.com/aasanchez/ocpp201messages/getmonitoringreport"
	"github.com/aasanchez/ocpp201messages/getreport"
	"github.com/aasanchez/ocpp201messages/gettransactionstatus"
	"github.com/aasanchez/ocpp201messages/getvariables"
	"github.com/aasanchez/ocpp201messages/heartbeat"
	"github.com/aasanchez/ocpp201messages/installcertificate"
	"github.com/aasanchez/ocpp201messages/internal/testutil"
	"github.com/aasanchez/ocpp201messages/logstatusnotification"
	"github.com/aasanchez/ocpp201messages/metervalues"
	"github.com/aasanchez/ocpp201messages/notifycharginglimit"
	"github.com/aasanchez/ocpp201messages/notifycustomerinformation"
	"github.com/aasanchez/ocpp201messages/notifydisplaymessages"
	"github.com/aasanchez/ocpp201messages/notifyevchargingneeds"
	"github.com/aasanchez/ocpp201messages/notifyevchargingschedule"
	"github.com/aasanchez/ocpp201messages/notifyevent"
	"github.com/aasanchez/ocpp201messages/notifymonitoringreport"
	"github.com/aasanchez/ocpp201messages/notifyreport"
	"github.com/aasanchez/ocpp201messages/publishfirmware"
	"github.com/aasanchez/ocpp201messages/publishfirmwarestatusnotification"
	"github.com/aasanchez/ocpp201messages/reportchargingprofiles"
	"github.com/aasanchez/ocpp201messages/requeststarttransaction"
	"github.com/aasanchez/ocpp201messages/requeststoptransaction"
	"github.com/aasanchez/ocpp201messages/reservationstatusupdate"
	"github.com/aasanchez/ocpp201messages/reservenow"
	"github.com/aasanchez/ocpp201messages/reset"
	"github.com/aasanchez/ocpp201messages/securityeventnotification"
	"github.com/aasanchez/ocpp201messages/sendlocallist"
	"github.com/aasanchez/ocpp201messages/setchargingprofile"
	"github.com/aasanchez/ocpp201messages/setdisplaymessage"
	"github.com/aasanchez/ocpp201messages/setmonitoringbase"
	"github.com/aasanchez/ocpp201messages/setmonitoringlevel"
	"github.com/aasanchez/ocpp201messages/setnetworkprofile"
	"github.com/aasanchez/ocpp201messages/setvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/setvariables"
	"github.com/aasanchez/ocpp201messages/signcertificate"
	"github.com/aasanchez/ocpp201messages/statusnotification"
	"github.com/aasanchez/ocpp201messages/transactionevent"
	"github.com/aasanchez/ocpp201messages/triggermessage"
	"github.com/aasanchez/ocpp201messages/unlockconnector"
	"github.com/aasanchez/ocpp201messages/unpublishfirmware"
	"github.com/aasanchez/ocpp201messages/updatefirmware"
	types "github.com/aasanchez/ocpp201types"
)

// validInteger is the value of each integer field.
const validInteger = 1

// AuthorizeRequest returns authorize.RequestFields with every field set:
// optional fields too, and one item in each list.
func AuthorizeRequest() authorize.RequestFields {
	return authorize.RequestFields{
		Certificate: new(testutil.String5500()),
		IdToken:     testutil.IdTokenType(),
		Iso15118CertificateHashData: []types.OCSPRequestDataType{
			testutil.OCSPRequestDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// AuthorizeResponse returns authorize.ResponseFields with every field set:
// optional fields too, and one item in each list.
func AuthorizeResponse() authorize.ResponseFields {
	return authorize.ResponseFields{
		CertificateStatus: new(
			types.AuthorizeCertificateStatusEnumTypeAccepted,
		),
		IdTokenInfo: testutil.IdTokenInfoType(),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// BootNotificationRequest returns bootnotification.RequestFields with every
// field set: optional fields too, and one item in each list.
func BootNotificationRequest() bootnotification.RequestFields {
	return bootnotification.RequestFields{
		Reason:          types.BootReasonEnumTypeApplicationReset,
		ChargingStation: testutil.ChargingStationType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// BootNotificationResponse returns bootnotification.ResponseFields with every
// field set: optional fields too, and one item in each list.
func BootNotificationResponse() bootnotification.ResponseFields {
	return bootnotification.ResponseFields{
		CurrentTime: testutil.DateTime(),
		Interval:    testutil.Integer(validInteger),
		Status:      types.RegistrationStatusEnumTypeAccepted,
		StatusInfo:  new(testutil.StatusInfoType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// CancelReservationRequest returns cancelreservation.RequestFields with every
// field set: optional fields too, and one item in each list.
func CancelReservationRequest() cancelreservation.RequestFields {
	return cancelreservation.RequestFields{
		ReservationId: testutil.Integer(validInteger),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// CancelReservationResponse returns cancelreservation.ResponseFields with every
// field set: optional fields too, and one item in each list.
func CancelReservationResponse() cancelreservation.ResponseFields {
	return cancelreservation.ResponseFields{
		Status:     types.CancelReservationStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// CertificateSignedRequest returns certificatesigned.RequestFields with every
// field set: optional fields too, and one item in each list.
func CertificateSignedRequest() certificatesigned.RequestFields {
	return certificatesigned.RequestFields{
		CertificateChain: testutil.String10000(),
		CertificateType: new(
			types.CertificateSigningUseEnumTypeChargingStationCertificate,
		),
		CustomData: new(testutil.CustomDataType()),
	}
}

// CertificateSignedResponse returns certificatesigned.ResponseFields with every
// field set: optional fields too, and one item in each list.
func CertificateSignedResponse() certificatesigned.ResponseFields {
	return certificatesigned.ResponseFields{
		Status:     types.CertificateSignedStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ChangeAvailabilityRequest returns changeavailability.RequestFields with every
// field set: optional fields too, and one item in each list.
func ChangeAvailabilityRequest() changeavailability.RequestFields {
	return changeavailability.RequestFields{
		OperationalStatus: types.OperationalStatusEnumTypeInoperative,
		Evse:              new(testutil.EVSEType()),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// ChangeAvailabilityResponse returns changeavailability.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ChangeAvailabilityResponse() changeavailability.ResponseFields {
	return changeavailability.ResponseFields{
		Status:     types.ChangeAvailabilityStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearCacheRequest returns clearcache.RequestFields with every field set:
// optional fields too, and one item in each list.
func ClearCacheRequest() clearcache.RequestFields {
	return clearcache.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearCacheResponse returns clearcache.ResponseFields with every field set:
// optional fields too, and one item in each list.
func ClearCacheResponse() clearcache.ResponseFields {
	return clearcache.ResponseFields{
		Status:     types.ClearCacheStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearChargingProfileRequest returns clearchargingprofile.RequestFields with
// every field set: optional fields too, and one item in each list.
func ClearChargingProfileRequest() clearchargingprofile.RequestFields {
	return clearchargingprofile.RequestFields{
		ChargingProfileId:       new(testutil.Integer(validInteger)),
		ChargingProfileCriteria: new(testutil.ClearChargingProfileType()),
		CustomData:              new(testutil.CustomDataType()),
	}
}

// ClearChargingProfileResponse returns clearchargingprofile.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ClearChargingProfileResponse() clearchargingprofile.ResponseFields {
	return clearchargingprofile.ResponseFields{
		Status:     types.ClearChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearDisplayMessageRequest returns cleardisplaymessage.RequestFields with
// every field set: optional fields too, and one item in each list.
func ClearDisplayMessageRequest() cleardisplaymessage.RequestFields {
	return cleardisplaymessage.RequestFields{
		Id:         testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearDisplayMessageResponse returns cleardisplaymessage.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ClearDisplayMessageResponse() cleardisplaymessage.ResponseFields {
	return cleardisplaymessage.ResponseFields{
		Status:     types.ClearMessageStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearedChargingLimitRequest returns clearedcharginglimit.RequestFields with
// every field set: optional fields too, and one item in each list.
func ClearedChargingLimitRequest() clearedcharginglimit.RequestFields {
	return clearedcharginglimit.RequestFields{
		ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
		EvseId:              new(testutil.Integer(validInteger)),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// ClearedChargingLimitResponse returns clearedcharginglimit.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ClearedChargingLimitResponse() clearedcharginglimit.ResponseFields {
	return clearedcharginglimit.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearVariableMonitoringRequest returns clearvariablemonitoring.RequestFields
// with every field set: optional fields too, and one item in each list.
func ClearVariableMonitoringRequest() clearvariablemonitoring.RequestFields {
	return clearvariablemonitoring.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearVariableMonitoringResponse returns
// clearvariablemonitoring.ResponseFields with every field set: optional fields
// too, and one item in each list.
func ClearVariableMonitoringResponse() clearvariablemonitoring.ResponseFields {
	return clearvariablemonitoring.ResponseFields{
		ClearMonitoringResult: []types.ClearMonitoringResultType{
			testutil.ClearMonitoringResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// CostUpdatedRequest returns costupdated.RequestFields with every field set:
// optional fields too, and one item in each list.
func CostUpdatedRequest() costupdated.RequestFields {
	return costupdated.RequestFields{
		TotalCost:     testutil.Decimal(),
		TransactionId: testutil.Identifier36(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// CostUpdatedResponse returns costupdated.ResponseFields with every field set:
// optional fields too, and one item in each list.
func CostUpdatedResponse() costupdated.ResponseFields {
	return costupdated.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// CustomerInformationRequest returns customerinformation.RequestFields with
// every field set: optional fields too, and one item in each list.
func CustomerInformationRequest() customerinformation.RequestFields {
	return customerinformation.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		Report:              true,
		Clear:               true,
		CustomerIdentifier:  new(testutil.String64()),
		IdToken:             new(testutil.IdTokenType()),
		CustomerCertificate: new(testutil.CertificateHashDataType()),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// CustomerInformationResponse returns customerinformation.ResponseFields with
// every field set: optional fields too, and one item in each list.
func CustomerInformationResponse() customerinformation.ResponseFields {
	return customerinformation.ResponseFields{
		Status:     types.CustomerInformationStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// DataTransferRequest returns datatransfer.RequestFields with every field set:
// optional fields too, and one item in each list.
func DataTransferRequest() datatransfer.RequestFields {
	return datatransfer.RequestFields{
		MessageId:  new(testutil.String50()),
		Data:       json.RawMessage(`{"key":"value"}`),
		VendorId:   testutil.String255(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// DataTransferResponse returns datatransfer.ResponseFields with every field
// set: optional fields too, and one item in each list.
func DataTransferResponse() datatransfer.ResponseFields {
	return datatransfer.ResponseFields{
		Status:     types.DataTransferStatusEnumTypeAccepted,
		Data:       json.RawMessage(`{"key":"value"}`),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// DeleteCertificateRequest returns deletecertificate.RequestFields with every
// field set: optional fields too, and one item in each list.
func DeleteCertificateRequest() deletecertificate.RequestFields {
	return deletecertificate.RequestFields{
		CertificateHashData: testutil.CertificateHashDataType(),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// DeleteCertificateResponse returns deletecertificate.ResponseFields with every
// field set: optional fields too, and one item in each list.
func DeleteCertificateResponse() deletecertificate.ResponseFields {
	return deletecertificate.ResponseFields{
		Status:     types.DeleteCertificateStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// FirmwareStatusNotificationRequest returns
// firmwarestatusnotification.RequestFields with every field set: optional
// fields too, and one item in each list.
func FirmwareStatusNotificationRequest() firmwarestatusnotification.RequestFields {
	return firmwarestatusnotification.RequestFields{
		Status:     types.FirmwareStatusEnumTypeDownloaded,
		RequestId:  new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// FirmwareStatusNotificationResponse returns
// firmwarestatusnotification.ResponseFields with every field set: optional
// fields too, and one item in each list.
func FirmwareStatusNotificationResponse() firmwarestatusnotification.ResponseFields {
	return firmwarestatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// Get15118EVCertificateRequest returns get15118evcertificate.RequestFields with
// every field set: optional fields too, and one item in each list.
func Get15118EVCertificateRequest() get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion: testutil.String50(),
		Action:                types.CertificateActionEnumTypeInstall,
		ExiRequest:            testutil.String5600(),
		CustomData:            new(testutil.CustomDataType()),
	}
}

// Get15118EVCertificateResponse returns get15118evcertificate.ResponseFields
// with every field set: optional fields too, and one item in each list.
func Get15118EVCertificateResponse() get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:      types.Iso15118EVCertificateStatusEnumTypeAccepted,
		ExiResponse: testutil.String5600(),
		StatusInfo:  new(testutil.StatusInfoType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// GetBaseReportRequest returns getbasereport.RequestFields with every field
// set: optional fields too, and one item in each list.
func GetBaseReportRequest() getbasereport.RequestFields {
	return getbasereport.RequestFields{
		RequestId:  testutil.Integer(validInteger),
		ReportBase: types.ReportBaseEnumTypeConfigurationInventory,
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetBaseReportResponse returns getbasereport.ResponseFields with every field
// set: optional fields too, and one item in each list.
func GetBaseReportResponse() getbasereport.ResponseFields {
	return getbasereport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetCertificateStatusRequest returns getcertificatestatus.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetCertificateStatusRequest() getcertificatestatus.RequestFields {
	return getcertificatestatus.RequestFields{
		OcspRequestData: testutil.OCSPRequestDataType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// GetCertificateStatusResponse returns getcertificatestatus.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetCertificateStatusResponse() getcertificatestatus.ResponseFields {
	return getcertificatestatus.ResponseFields{
		Status:     types.GetCertificateStatusEnumTypeAccepted,
		OcspResult: new(testutil.String5500()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetChargingProfilesRequest returns getchargingprofiles.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetChargingProfilesRequest() getchargingprofiles.RequestFields {
	return getchargingprofiles.RequestFields{
		RequestId:       testutil.Integer(validInteger),
		EvseId:          new(testutil.Integer(validInteger)),
		ChargingProfile: testutil.ChargingProfileCriterionType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// GetChargingProfilesResponse returns getchargingprofiles.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetChargingProfilesResponse() getchargingprofiles.ResponseFields {
	return getchargingprofiles.ResponseFields{
		Status:     types.GetChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetCompositeScheduleRequest returns getcompositeschedule.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetCompositeScheduleRequest() getcompositeschedule.RequestFields {
	return getcompositeschedule.RequestFields{
		Duration:         testutil.Integer(validInteger),
		ChargingRateUnit: new(types.ChargingRateUnitEnumTypeW),
		EvseId:           testutil.Integer(validInteger),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// GetCompositeScheduleResponse returns getcompositeschedule.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetCompositeScheduleResponse() getcompositeschedule.ResponseFields {
	return getcompositeschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		Schedule:   new(testutil.CompositeScheduleType()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetDisplayMessagesRequest returns getdisplaymessages.RequestFields with every
// field set: optional fields too, and one item in each list.
func GetDisplayMessagesRequest() getdisplaymessages.RequestFields {
	return getdisplaymessages.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		RequestId:  testutil.Integer(validInteger),
		Priority:   new(types.MessagePriorityEnumTypeAlwaysFront),
		State:      new(types.MessageStateEnumTypeCharging),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetDisplayMessagesResponse returns getdisplaymessages.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetDisplayMessagesResponse() getdisplaymessages.ResponseFields {
	return getdisplaymessages.ResponseFields{
		Status:     types.GetDisplayMessagesStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetInstalledCertificateIDsRequest returns
// getinstalledcertificateids.RequestFields with every field set: optional
// fields too, and one item in each list.
func GetInstalledCertificateIDsRequest() getinstalledcertificateids.RequestFields {
	return getinstalledcertificateids.RequestFields{
		CertificateType: []types.GetCertificateIdUseEnumType{
			types.GetCertificateIdUseEnumTypeV2GRootCertificate,
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetInstalledCertificateIDsResponse returns
// getinstalledcertificateids.ResponseFields with every field set: optional
// fields too, and one item in each list.
func GetInstalledCertificateIDsResponse() getinstalledcertificateids.ResponseFields {
	return getinstalledcertificateids.ResponseFields{
		Status: types.GetInstalledCertificateStatusEnumTypeAccepted,
		CertificateHashDataChain: []types.CertificateHashDataChainType{
			testutil.CertificateHashDataChainType(),
		},
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetLocalListVersionRequest returns getlocallistversion.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetLocalListVersionRequest() getlocallistversion.RequestFields {
	return getlocallistversion.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetLocalListVersionResponse returns getlocallistversion.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetLocalListVersionResponse() getlocallistversion.ResponseFields {
	return getlocallistversion.ResponseFields{
		VersionNumber: testutil.Integer(validInteger),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// GetLogRequest returns getlog.RequestFields with every field set: optional
// fields too, and one item in each list.
func GetLogRequest() getlog.RequestFields {
	return getlog.RequestFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(validInteger),
		Retries:       new(testutil.Integer(validInteger)),
		RetryInterval: new(testutil.Integer(validInteger)),
		Log:           testutil.LogParametersType(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// GetLogResponse returns getlog.ResponseFields with every field set: optional
// fields too, and one item in each list.
func GetLogResponse() getlog.ResponseFields {
	return getlog.ResponseFields{
		Status:     types.LogStatusEnumTypeAccepted,
		Filename:   new(testutil.String255()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetMonitoringReportRequest returns getmonitoringreport.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetMonitoringReportRequest() getmonitoringreport.RequestFields {
	return getmonitoringreport.RequestFields{
		RequestId: testutil.Integer(validInteger),
		MonitoringCriteria: []types.MonitoringCriterionEnumType{
			types.MonitoringCriterionEnumTypeThresholdMonitoring,
		},
		ComponentVariable: []types.ComponentVariableType{
			testutil.ComponentVariableType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetMonitoringReportResponse returns getmonitoringreport.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetMonitoringReportResponse() getmonitoringreport.ResponseFields {
	return getmonitoringreport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetReportRequest returns getreport.RequestFields with every field set:
// optional fields too, and one item in each list.
func GetReportRequest() getreport.RequestFields {
	return getreport.RequestFields{
		RequestId: testutil.Integer(validInteger),
		ComponentCriteria: []types.ComponentCriterionEnumType{
			types.ComponentCriterionEnumTypeActive,
		},
		ComponentVariable: []types.ComponentVariableType{
			testutil.ComponentVariableType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetReportResponse returns getreport.ResponseFields with every field set:
// optional fields too, and one item in each list.
func GetReportResponse() getreport.ResponseFields {
	return getreport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetTransactionStatusRequest returns gettransactionstatus.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetTransactionStatusRequest() gettransactionstatus.RequestFields {
	return gettransactionstatus.RequestFields{
		TransactionId: new(testutil.Identifier36()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// GetTransactionStatusResponse returns gettransactionstatus.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetTransactionStatusResponse() gettransactionstatus.ResponseFields {
	return gettransactionstatus.ResponseFields{
		OngoingIndicator: new(true),
		MessagesInQueue:  true,
		CustomData:       new(testutil.CustomDataType()),
	}
}

// GetVariablesRequest returns getvariables.RequestFields with every field set:
// optional fields too, and one item in each list.
func GetVariablesRequest() getvariables.RequestFields {
	return getvariables.RequestFields{
		GetVariableData: []types.GetVariableDataType{
			testutil.GetVariableDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetVariablesResponse returns getvariables.ResponseFields with every field
// set: optional fields too, and one item in each list.
func GetVariablesResponse() getvariables.ResponseFields {
	return getvariables.ResponseFields{
		GetVariableResult: []types.GetVariableResultType{
			testutil.GetVariableResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// HeartbeatRequest returns heartbeat.RequestFields with every field set:
// optional fields too, and one item in each list.
func HeartbeatRequest() heartbeat.RequestFields {
	return heartbeat.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// HeartbeatResponse returns heartbeat.ResponseFields with every field set:
// optional fields too, and one item in each list.
func HeartbeatResponse() heartbeat.ResponseFields {
	return heartbeat.ResponseFields{
		CurrentTime: testutil.DateTime(),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// InstallCertificateRequest returns installcertificate.RequestFields with every
// field set: optional fields too, and one item in each list.
func InstallCertificateRequest() installcertificate.RequestFields {
	return installcertificate.RequestFields{
		CertificateType: types.InstallCertificateUseEnumTypeV2GRootCertificate,
		Certificate:     testutil.String5500(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// InstallCertificateResponse returns installcertificate.ResponseFields with
// every field set: optional fields too, and one item in each list.
func InstallCertificateResponse() installcertificate.ResponseFields {
	return installcertificate.ResponseFields{
		Status:     types.InstallCertificateStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// LogStatusNotificationRequest returns logstatusnotification.RequestFields with
// every field set: optional fields too, and one item in each list.
func LogStatusNotificationRequest() logstatusnotification.RequestFields {
	return logstatusnotification.RequestFields{
		Status:     types.UploadLogStatusEnumTypeBadMessage,
		RequestId:  new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// LogStatusNotificationResponse returns logstatusnotification.ResponseFields
// with every field set: optional fields too, and one item in each list.
func LogStatusNotificationResponse() logstatusnotification.ResponseFields {
	return logstatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// MeterValuesRequest returns metervalues.RequestFields with every field set:
// optional fields too, and one item in each list.
func MeterValuesRequest() metervalues.RequestFields {
	return metervalues.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		MeterValue: []types.MeterValueType{testutil.MeterValueType()},
		CustomData: new(testutil.CustomDataType()),
	}
}

// MeterValuesResponse returns metervalues.ResponseFields with every field set:
// optional fields too, and one item in each list.
func MeterValuesResponse() metervalues.ResponseFields {
	return metervalues.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyChargingLimitRequest returns notifycharginglimit.RequestFields with
// every field set: optional fields too, and one item in each list.
func NotifyChargingLimitRequest() notifycharginglimit.RequestFields {
	return notifycharginglimit.RequestFields{
		EvseId:        new(testutil.Integer(validInteger)),
		ChargingLimit: testutil.ChargingLimitType(),
		ChargingSchedule: []types.ChargingScheduleType{
			testutil.ChargingScheduleType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyChargingLimitResponse returns notifycharginglimit.ResponseFields with
// every field set: optional fields too, and one item in each list.
func NotifyChargingLimitResponse() notifycharginglimit.ResponseFields {
	return notifycharginglimit.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyCustomerInformationRequest returns
// notifycustomerinformation.RequestFields with every field set: optional fields
// too, and one item in each list.
func NotifyCustomerInformationRequest() notifycustomerinformation.RequestFields {
	return notifycustomerinformation.RequestFields{
		Data:        testutil.String512(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		RequestId:   testutil.Integer(validInteger),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyCustomerInformationResponse returns
// notifycustomerinformation.ResponseFields with every field set: optional
// fields too, and one item in each list.
func NotifyCustomerInformationResponse() notifycustomerinformation.ResponseFields {
	return notifycustomerinformation.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyDisplayMessagesRequest returns notifydisplaymessages.RequestFields with
// every field set: optional fields too, and one item in each list.
func NotifyDisplayMessagesRequest() notifydisplaymessages.RequestFields {
	return notifydisplaymessages.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         new(true),
		MessageInfo: []types.MessageInfoType{testutil.MessageInfoType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyDisplayMessagesResponse returns notifydisplaymessages.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyDisplayMessagesResponse() notifydisplaymessages.ResponseFields {
	return notifydisplaymessages.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingNeedsRequest returns notifyevchargingneeds.RequestFields with
// every field set: optional fields too, and one item in each list.
func NotifyEVChargingNeedsRequest() notifyevchargingneeds.RequestFields {
	return notifyevchargingneeds.RequestFields{
		MaxScheduleTuples: new(testutil.Integer(validInteger)),
		EvseId:            testutil.Integer(validInteger),
		ChargingNeeds:     testutil.ChargingNeedsType(),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingNeedsResponse returns notifyevchargingneeds.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyEVChargingNeedsResponse() notifyevchargingneeds.ResponseFields {
	return notifyevchargingneeds.ResponseFields{
		Status:     types.NotifyEVChargingNeedsStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingScheduleRequest returns
// notifyevchargingschedule.RequestFields with every field set: optional fields
// too, and one item in each list.
func NotifyEVChargingScheduleRequest() notifyevchargingschedule.RequestFields {
	return notifyevchargingschedule.RequestFields{
		TimeBase:         testutil.DateTime(),
		EvseId:           testutil.Integer(validInteger),
		ChargingSchedule: testutil.ChargingScheduleType(),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingScheduleResponse returns
// notifyevchargingschedule.ResponseFields with every field set: optional fields
// too, and one item in each list.
func NotifyEVChargingScheduleResponse() notifyevchargingschedule.ResponseFields {
	return notifyevchargingschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyEventRequest returns notifyevent.RequestFields with every field set:
// optional fields too, and one item in each list.
func NotifyEventRequest() notifyevent.RequestFields {
	return notifyevent.RequestFields{
		GeneratedAt: testutil.DateTime(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		EventData:   []types.EventDataType{testutil.EventDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyEventResponse returns notifyevent.ResponseFields with every field set:
// optional fields too, and one item in each list.
func NotifyEventResponse() notifyevent.ResponseFields {
	return notifyevent.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyMonitoringReportRequest returns notifymonitoringreport.RequestFields
// with every field set: optional fields too, and one item in each list.
func NotifyMonitoringReportRequest() notifymonitoringreport.RequestFields {
	return notifymonitoringreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Monitor:     []types.MonitoringDataType{testutil.MonitoringDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyMonitoringReportResponse returns notifymonitoringreport.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyMonitoringReportResponse() notifymonitoringreport.ResponseFields {
	return notifymonitoringreport.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyReportRequest returns notifyreport.RequestFields with every field set:
// optional fields too, and one item in each list.
func NotifyReportRequest() notifyreport.RequestFields {
	return notifyreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		ReportData:  []types.ReportDataType{testutil.ReportDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyReportResponse returns notifyreport.ResponseFields with every field
// set: optional fields too, and one item in each list.
func NotifyReportResponse() notifyreport.ResponseFields {
	return notifyreport.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// PublishFirmwareRequest returns publishfirmware.RequestFields with every field
// set: optional fields too, and one item in each list.
func PublishFirmwareRequest() publishfirmware.RequestFields {
	return publishfirmware.RequestFields{
		Location:      testutil.String512(),
		Retries:       new(testutil.Integer(validInteger)),
		Checksum:      testutil.Identifier32(),
		RequestId:     testutil.Integer(validInteger),
		RetryInterval: new(testutil.Integer(validInteger)),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// PublishFirmwareResponse returns publishfirmware.ResponseFields with every
// field set: optional fields too, and one item in each list.
func PublishFirmwareResponse() publishfirmware.ResponseFields {
	return publishfirmware.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// PublishFirmwareStatusNotificationRequest returns
// publishfirmwarestatusnotification.RequestFields with every field set:
// optional fields too, and one item in each list.
func PublishFirmwareStatusNotificationRequest() publishfirmwarestatusnotification.RequestFields {
	return publishfirmwarestatusnotification.RequestFields{
		Status:     types.PublishFirmwareStatusEnumTypeIdle,
		Location:   []types.String512{testutil.String512()},
		RequestId:  new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// PublishFirmwareStatusNotificationResponse returns
// publishfirmwarestatusnotification.ResponseFields with every field set:
// optional fields too, and one item in each list.
func PublishFirmwareStatusNotificationResponse() publishfirmwarestatusnotification.ResponseFields {
	return publishfirmwarestatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReportChargingProfilesRequest returns reportchargingprofiles.RequestFields
// with every field set: optional fields too, and one item in each list.
func ReportChargingProfilesRequest() reportchargingprofiles.RequestFields {
	return reportchargingprofiles.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		ChargingLimitSource: types.ChargingLimitSourceEnumTypeEMS,
		Tbc:                 new(true),
		EvseId:              testutil.Integer(validInteger),
		ChargingProfile: []types.ChargingProfileType{
			testutil.ChargingProfileType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReportChargingProfilesResponse returns reportchargingprofiles.ResponseFields
// with every field set: optional fields too, and one item in each list.
func ReportChargingProfilesResponse() reportchargingprofiles.ResponseFields {
	return reportchargingprofiles.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// RequestStartTransactionRequest returns requeststarttransaction.RequestFields
// with every field set: optional fields too, and one item in each list.
func RequestStartTransactionRequest() requeststarttransaction.RequestFields {
	return requeststarttransaction.RequestFields{
		EvseId:          new(testutil.Integer(validInteger)),
		RemoteStartId:   testutil.Integer(validInteger),
		IdToken:         testutil.IdTokenType(),
		ChargingProfile: new(testutil.TxProfile()),
		GroupIdToken:    new(testutil.IdTokenType()),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// RequestStartTransactionResponse returns
// requeststarttransaction.ResponseFields with every field set: optional fields
// too, and one item in each list.
func RequestStartTransactionResponse() requeststarttransaction.ResponseFields {
	return requeststarttransaction.ResponseFields{
		Status:        types.RequestStartStopStatusEnumTypeAccepted,
		TransactionId: new(testutil.Identifier36()),
		StatusInfo:    new(testutil.StatusInfoType()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// RequestStopTransactionRequest returns requeststoptransaction.RequestFields
// with every field set: optional fields too, and one item in each list.
func RequestStopTransactionRequest() requeststoptransaction.RequestFields {
	return requeststoptransaction.RequestFields{
		TransactionId: testutil.Identifier36(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// RequestStopTransactionResponse returns requeststoptransaction.ResponseFields
// with every field set: optional fields too, and one item in each list.
func RequestStopTransactionResponse() requeststoptransaction.ResponseFields {
	return requeststoptransaction.ResponseFields{
		Status:     types.RequestStartStopStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReservationStatusUpdateRequest returns reservationstatusupdate.RequestFields
// with every field set: optional fields too, and one item in each list.
func ReservationStatusUpdateRequest() reservationstatusupdate.RequestFields {
	return reservationstatusupdate.RequestFields{
		ReservationId:           testutil.Integer(validInteger),
		ReservationUpdateStatus: types.ReservationUpdateStatusEnumTypeExpired,
		CustomData:              new(testutil.CustomDataType()),
	}
}

// ReservationStatusUpdateResponse returns
// reservationstatusupdate.ResponseFields with every field set: optional fields
// too, and one item in each list.
func ReservationStatusUpdateResponse() reservationstatusupdate.ResponseFields {
	return reservationstatusupdate.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReserveNowRequest returns reservenow.RequestFields with every field set:
// optional fields too, and one item in each list.
func ReserveNowRequest() reservenow.RequestFields {
	return reservenow.RequestFields{
		Id:             testutil.Integer(validInteger),
		ExpiryDateTime: testutil.DateTime(),
		ConnectorType:  new(types.ConnectorEnumTypeCCCS1),
		EvseId:         new(testutil.Integer(validInteger)),
		IdToken:        testutil.IdTokenType(),
		GroupIdToken:   new(testutil.IdTokenType()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// ReserveNowResponse returns reservenow.ResponseFields with every field set:
// optional fields too, and one item in each list.
func ReserveNowResponse() reservenow.ResponseFields {
	return reservenow.ResponseFields{
		Status:     types.ReserveNowStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ResetRequest returns reset.RequestFields with every field set: optional
// fields too, and one item in each list.
func ResetRequest() reset.RequestFields {
	return reset.RequestFields{
		Type:       types.ResetEnumTypeImmediate,
		EvseId:     new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ResetResponse returns reset.ResponseFields with every field set: optional
// fields too, and one item in each list.
func ResetResponse() reset.ResponseFields {
	return reset.ResponseFields{
		Status:     types.ResetStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SecurityEventNotificationRequest returns
// securityeventnotification.RequestFields with every field set: optional fields
// too, and one item in each list.
func SecurityEventNotificationRequest() securityeventnotification.RequestFields {
	return securityeventnotification.RequestFields{
		Type:       testutil.String50(),
		Timestamp:  testutil.DateTime(),
		TechInfo:   new(testutil.String255()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SecurityEventNotificationResponse returns
// securityeventnotification.ResponseFields with every field set: optional
// fields too, and one item in each list.
func SecurityEventNotificationResponse() securityeventnotification.ResponseFields {
	return securityeventnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// SendLocalListRequest returns sendlocallist.RequestFields with every field
// set: optional fields too, and one item in each list.
func SendLocalListRequest() sendlocallist.RequestFields {
	return sendlocallist.RequestFields{
		VersionNumber: testutil.Integer(validInteger),
		UpdateType:    types.UpdateEnumTypeDifferential,
		LocalAuthorizationList: []types.AuthorizationData{
			testutil.AuthorizationData(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SendLocalListResponse returns sendlocallist.ResponseFields with every field
// set: optional fields too, and one item in each list.
func SendLocalListResponse() sendlocallist.ResponseFields {
	return sendlocallist.ResponseFields{
		Status:     types.SendLocalListStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetChargingProfileRequest returns setchargingprofile.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetChargingProfileRequest() setchargingprofile.RequestFields {
	return setchargingprofile.RequestFields{
		EvseId:          testutil.Integer(validInteger),
		ChargingProfile: testutil.ChargingProfileType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// SetChargingProfileResponse returns setchargingprofile.ResponseFields with
// every field set: optional fields too, and one item in each list.
func SetChargingProfileResponse() setchargingprofile.ResponseFields {
	return setchargingprofile.ResponseFields{
		Status:     types.ChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetDisplayMessageRequest returns setdisplaymessage.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetDisplayMessageRequest() setdisplaymessage.RequestFields {
	return setdisplaymessage.RequestFields{
		Message:    testutil.MessageInfoType(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetDisplayMessageResponse returns setdisplaymessage.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetDisplayMessageResponse() setdisplaymessage.ResponseFields {
	return setdisplaymessage.ResponseFields{
		Status:     types.DisplayMessageStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetMonitoringBaseRequest returns setmonitoringbase.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetMonitoringBaseRequest() setmonitoringbase.RequestFields {
	return setmonitoringbase.RequestFields{
		MonitoringBase: types.MonitoringBaseEnumTypeAll,
		CustomData:     new(testutil.CustomDataType()),
	}
}

// SetMonitoringBaseResponse returns setmonitoringbase.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetMonitoringBaseResponse() setmonitoringbase.ResponseFields {
	return setmonitoringbase.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetMonitoringLevelRequest returns setmonitoringlevel.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetMonitoringLevelRequest() setmonitoringlevel.RequestFields {
	return setmonitoringlevel.RequestFields{
		Severity:   testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetMonitoringLevelResponse returns setmonitoringlevel.ResponseFields with
// every field set: optional fields too, and one item in each list.
func SetMonitoringLevelResponse() setmonitoringlevel.ResponseFields {
	return setmonitoringlevel.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetNetworkProfileRequest returns setnetworkprofile.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetNetworkProfileRequest() setnetworkprofile.RequestFields {
	return setnetworkprofile.RequestFields{
		ConfigurationSlot: testutil.Integer(validInteger),
		ConnectionData:    testutil.NetworkConnectionProfileType(),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// SetNetworkProfileResponse returns setnetworkprofile.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetNetworkProfileResponse() setnetworkprofile.ResponseFields {
	return setnetworkprofile.ResponseFields{
		Status:     types.SetNetworkProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariableMonitoringRequest returns setvariablemonitoring.RequestFields with
// every field set: optional fields too, and one item in each list.
func SetVariableMonitoringRequest() setvariablemonitoring.RequestFields {
	return setvariablemonitoring.RequestFields{
		SetMonitoringData: []types.SetMonitoringDataType{
			testutil.SetMonitoringDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariableMonitoringResponse returns setvariablemonitoring.ResponseFields
// with every field set: optional fields too, and one item in each list.
func SetVariableMonitoringResponse() setvariablemonitoring.ResponseFields {
	return setvariablemonitoring.ResponseFields{
		SetMonitoringResult: []types.SetMonitoringResultType{
			testutil.SetMonitoringResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariablesRequest returns setvariables.RequestFields with every field set:
// optional fields too, and one item in each list.
func SetVariablesRequest() setvariables.RequestFields {
	return setvariables.RequestFields{
		SetVariableData: []types.SetVariableDataType{
			testutil.SetVariableDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariablesResponse returns setvariables.ResponseFields with every field
// set: optional fields too, and one item in each list.
func SetVariablesResponse() setvariables.ResponseFields {
	return setvariables.ResponseFields{
		SetVariableResult: []types.SetVariableResultType{
			testutil.SetVariableResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SignCertificateRequest returns signcertificate.RequestFields with every field
// set: optional fields too, and one item in each list.
func SignCertificateRequest() signcertificate.RequestFields {
	return signcertificate.RequestFields{
		Csr: testutil.String5500(),
		CertificateType: new(
			types.CertificateSigningUseEnumTypeChargingStationCertificate,
		),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SignCertificateResponse returns signcertificate.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SignCertificateResponse() signcertificate.ResponseFields {
	return signcertificate.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// StatusNotificationRequest returns statusnotification.RequestFields with every
// field set: optional fields too, and one item in each list.
func StatusNotificationRequest() statusnotification.RequestFields {
	return statusnotification.RequestFields{
		Timestamp:       testutil.DateTime(),
		ConnectorStatus: types.ConnectorStatusEnumTypeAvailable,
		EvseId:          testutil.Integer(validInteger),
		ConnectorId:     testutil.Integer(validInteger),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// StatusNotificationResponse returns statusnotification.ResponseFields with
// every field set: optional fields too, and one item in each list.
func StatusNotificationResponse() statusnotification.ResponseFields {
	return statusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// TransactionEventRequest returns transactionevent.RequestFields with every
// field set: optional fields too, and one item in each list.
func TransactionEventRequest() transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:          types.TransactionEventEnumTypeEnded,
		Timestamp:          testutil.DateTime(),
		TriggerReason:      types.TriggerReasonEnumTypeAuthorized,
		SeqNo:              testutil.Integer(validInteger),
		Offline:            new(true),
		NumberOfPhasesUsed: new(testutil.Integer(validInteger)),
		CableMaxCurrent:    new(testutil.Integer(validInteger)),
		ReservationId:      new(testutil.Integer(validInteger)),
		TransactionInfo:    testutil.TransactionType(),
		IdToken:            new(testutil.IdTokenType()),
		Evse:               new(testutil.EVSEType()),
		MeterValue:         []types.MeterValueType{testutil.MeterValueType()},
		CustomData:         new(testutil.CustomDataType()),
	}
}

// TransactionEventResponse returns transactionevent.ResponseFields with every
// field set: optional fields too, and one item in each list.
func TransactionEventResponse() transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:              new(testutil.Decimal()),
		ChargingPriority:       new(testutil.Integer(validInteger)),
		IdTokenInfo:            new(testutil.IdTokenInfoType()),
		UpdatedPersonalMessage: new(testutil.MessageContentType()),
		CustomData:             new(testutil.CustomDataType()),
	}
}

// TriggerMessageRequest returns triggermessage.RequestFields with every field
// set: optional fields too, and one item in each list.
func TriggerMessageRequest() triggermessage.RequestFields {
	return triggermessage.RequestFields{
		RequestedMessage: types.MessageTriggerEnumTypeBootNotification,
		Evse:             new(testutil.EVSEType()),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// TriggerMessageResponse returns triggermessage.ResponseFields with every field
// set: optional fields too, and one item in each list.
func TriggerMessageResponse() triggermessage.ResponseFields {
	return triggermessage.ResponseFields{
		Status:     types.TriggerMessageStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UnlockConnectorRequest returns unlockconnector.RequestFields with every field
// set: optional fields too, and one item in each list.
func UnlockConnectorRequest() unlockconnector.RequestFields {
	return unlockconnector.RequestFields{
		EvseId:      testutil.Integer(validInteger),
		ConnectorId: testutil.Integer(validInteger),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// UnlockConnectorResponse returns unlockconnector.ResponseFields with every
// field set: optional fields too, and one item in each list.
func UnlockConnectorResponse() unlockconnector.ResponseFields {
	return unlockconnector.ResponseFields{
		Status:     types.UnlockStatusEnumTypeUnlocked,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UnpublishFirmwareRequest returns unpublishfirmware.RequestFields with every
// field set: optional fields too, and one item in each list.
func UnpublishFirmwareRequest() unpublishfirmware.RequestFields {
	return unpublishfirmware.RequestFields{
		Checksum:   testutil.Identifier32(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UnpublishFirmwareResponse returns unpublishfirmware.ResponseFields with every
// field set: optional fields too, and one item in each list.
func UnpublishFirmwareResponse() unpublishfirmware.ResponseFields {
	return unpublishfirmware.ResponseFields{
		Status:     types.UnpublishFirmwareStatusEnumTypeDownloadOngoing,
		CustomData: new(testutil.CustomDataType()),
	}
}

// UpdateFirmwareRequest returns updatefirmware.RequestFields with every field
// set: optional fields too, and one item in each list.
func UpdateFirmwareRequest() updatefirmware.RequestFields {
	return updatefirmware.RequestFields{
		Retries:       new(testutil.Integer(validInteger)),
		RetryInterval: new(testutil.Integer(validInteger)),
		RequestId:     testutil.Integer(validInteger),
		Firmware:      testutil.FirmwareType(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// UpdateFirmwareResponse returns updatefirmware.ResponseFields with every field
// set: optional fields too, and one item in each list.
func UpdateFirmwareResponse() updatefirmware.ResponseFields {
	return updatefirmware.ResponseFields{
		Status:     types.UpdateFirmwareStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}
