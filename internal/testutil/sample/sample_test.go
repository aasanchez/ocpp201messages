package sample_test

import (
	"testing"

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
	"github.com/aasanchez/ocpp201messages/internal/testutil/sample"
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
)

// TestSamples checks that each sample builds its message with no error.
//
//nolint:funlen,maintidx,revive // One entry for each message part.
func TestSamples(t *testing.T) {
	t.Parallel()

	tests := map[string]func() error{
		"authorize.Request": testutil.Build(
			sample.AuthorizeRequest,
			authorize.NewRequest,
		),
		"authorize.Response": testutil.Build(
			sample.AuthorizeResponse,
			authorize.NewResponse,
		),
		"bootnotification.Request": testutil.Build(
			sample.BootNotificationRequest,
			bootnotification.NewRequest,
		),
		"bootnotification.Response": testutil.Build(
			sample.BootNotificationResponse,
			bootnotification.NewResponse,
		),
		"cancelreservation.Request": testutil.Build(
			sample.CancelReservationRequest,
			testutil.NoError(cancelreservation.NewRequest),
		),
		"cancelreservation.Response": testutil.Build(
			sample.CancelReservationResponse,
			cancelreservation.NewResponse,
		),
		"certificatesigned.Request": testutil.Build(
			sample.CertificateSignedRequest,
			certificatesigned.NewRequest,
		),
		"certificatesigned.Response": testutil.Build(
			sample.CertificateSignedResponse,
			certificatesigned.NewResponse,
		),
		"changeavailability.Request": testutil.Build(
			sample.ChangeAvailabilityRequest,
			changeavailability.NewRequest,
		),
		"changeavailability.Response": testutil.Build(
			sample.ChangeAvailabilityResponse,
			changeavailability.NewResponse,
		),
		"clearcache.Request": testutil.Build(
			sample.ClearCacheRequest,
			testutil.NoError(clearcache.NewRequest),
		),
		"clearcache.Response": testutil.Build(
			sample.ClearCacheResponse,
			clearcache.NewResponse,
		),
		"clearchargingprofile.Request": testutil.Build(
			sample.ClearChargingProfileRequest,
			testutil.NoError(clearchargingprofile.NewRequest),
		),
		"clearchargingprofile.Response": testutil.Build(
			sample.ClearChargingProfileResponse,
			clearchargingprofile.NewResponse,
		),
		"cleardisplaymessage.Request": testutil.Build(
			sample.ClearDisplayMessageRequest,
			testutil.NoError(cleardisplaymessage.NewRequest),
		),
		"cleardisplaymessage.Response": testutil.Build(
			sample.ClearDisplayMessageResponse,
			cleardisplaymessage.NewResponse,
		),
		"clearedcharginglimit.Request": testutil.Build(
			sample.ClearedChargingLimitRequest,
			clearedcharginglimit.NewRequest,
		),
		"clearedcharginglimit.Response": testutil.Build(
			sample.ClearedChargingLimitResponse,
			testutil.NoError(clearedcharginglimit.NewResponse),
		),
		"clearvariablemonitoring.Request": testutil.Build(
			sample.ClearVariableMonitoringRequest,
			clearvariablemonitoring.NewRequest,
		),
		"clearvariablemonitoring.Response": testutil.Build(
			sample.ClearVariableMonitoringResponse,
			clearvariablemonitoring.NewResponse,
		),
		"costupdated.Request": testutil.Build(
			sample.CostUpdatedRequest,
			costupdated.NewRequest,
		),
		"costupdated.Response": testutil.Build(
			sample.CostUpdatedResponse,
			testutil.NoError(costupdated.NewResponse),
		),
		"customerinformation.Request": testutil.Build(
			sample.CustomerInformationRequest,
			customerinformation.NewRequest,
		),
		"customerinformation.Response": testutil.Build(
			sample.CustomerInformationResponse,
			customerinformation.NewResponse,
		),
		"datatransfer.Request": testutil.Build(
			sample.DataTransferRequest,
			testutil.NoError(datatransfer.NewRequest),
		),
		"datatransfer.Response": testutil.Build(
			sample.DataTransferResponse,
			datatransfer.NewResponse,
		),
		"deletecertificate.Request": testutil.Build(
			sample.DeleteCertificateRequest,
			deletecertificate.NewRequest,
		),
		"deletecertificate.Response": testutil.Build(
			sample.DeleteCertificateResponse,
			deletecertificate.NewResponse,
		),
		"firmwarestatusnotification.Request": testutil.Build(
			sample.FirmwareStatusNotificationRequest,
			firmwarestatusnotification.NewRequest,
		),
		"firmwarestatusnotification.Response": testutil.Build(
			sample.FirmwareStatusNotificationResponse,
			testutil.NoError(firmwarestatusnotification.NewResponse),
		),
		"get15118evcertificate.Request": testutil.Build(
			sample.Get15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		),
		"get15118evcertificate.Response": testutil.Build(
			sample.Get15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		),
		"getbasereport.Request": testutil.Build(
			sample.GetBaseReportRequest,
			getbasereport.NewRequest,
		),
		"getbasereport.Response": testutil.Build(
			sample.GetBaseReportResponse,
			getbasereport.NewResponse,
		),
		"getcertificatestatus.Request": testutil.Build(
			sample.GetCertificateStatusRequest,
			getcertificatestatus.NewRequest,
		),
		"getcertificatestatus.Response": testutil.Build(
			sample.GetCertificateStatusResponse,
			getcertificatestatus.NewResponse,
		),
		"getchargingprofiles.Request": testutil.Build(
			sample.GetChargingProfilesRequest,
			testutil.NoError(getchargingprofiles.NewRequest),
		),
		"getchargingprofiles.Response": testutil.Build(
			sample.GetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		),
		"getcompositeschedule.Request": testutil.Build(
			sample.GetCompositeScheduleRequest,
			getcompositeschedule.NewRequest,
		),
		"getcompositeschedule.Response": testutil.Build(
			sample.GetCompositeScheduleResponse,
			getcompositeschedule.NewResponse,
		),
		"getdisplaymessages.Request": testutil.Build(
			sample.GetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		),
		"getdisplaymessages.Response": testutil.Build(
			sample.GetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		),
		"getinstalledcertificateids.Request": testutil.Build(
			sample.GetInstalledCertificateIDsRequest,
			getinstalledcertificateids.NewRequest,
		),
		"getinstalledcertificateids.Response": testutil.Build(
			sample.GetInstalledCertificateIDsResponse,
			getinstalledcertificateids.NewResponse,
		),
		"getlocallistversion.Request": testutil.Build(
			sample.GetLocalListVersionRequest,
			testutil.NoError(getlocallistversion.NewRequest),
		),
		"getlocallistversion.Response": testutil.Build(
			sample.GetLocalListVersionResponse,
			testutil.NoError(getlocallistversion.NewResponse),
		),
		"getlog.Request": testutil.Build(
			sample.GetLogRequest,
			getlog.NewRequest,
		),
		"getlog.Response": testutil.Build(
			sample.GetLogResponse,
			getlog.NewResponse,
		),
		"getmonitoringreport.Request": testutil.Build(
			sample.GetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		),
		"getmonitoringreport.Response": testutil.Build(
			sample.GetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		),
		"getreport.Request": testutil.Build(
			sample.GetReportRequest,
			getreport.NewRequest,
		),
		"getreport.Response": testutil.Build(
			sample.GetReportResponse,
			getreport.NewResponse,
		),
		"gettransactionstatus.Request": testutil.Build(
			sample.GetTransactionStatusRequest,
			testutil.NoError(gettransactionstatus.NewRequest),
		),
		"gettransactionstatus.Response": testutil.Build(
			sample.GetTransactionStatusResponse,
			testutil.NoError(gettransactionstatus.NewResponse),
		),
		"getvariables.Request": testutil.Build(
			sample.GetVariablesRequest,
			getvariables.NewRequest,
		),
		"getvariables.Response": testutil.Build(
			sample.GetVariablesResponse,
			getvariables.NewResponse,
		),
		"heartbeat.Request": testutil.Build(
			sample.HeartbeatRequest,
			testutil.NoError(heartbeat.NewRequest),
		),
		"heartbeat.Response": testutil.Build(
			sample.HeartbeatResponse,
			testutil.NoError(heartbeat.NewResponse),
		),
		"installcertificate.Request": testutil.Build(
			sample.InstallCertificateRequest,
			installcertificate.NewRequest,
		),
		"installcertificate.Response": testutil.Build(
			sample.InstallCertificateResponse,
			installcertificate.NewResponse,
		),
		"logstatusnotification.Request": testutil.Build(
			sample.LogStatusNotificationRequest,
			logstatusnotification.NewRequest,
		),
		"logstatusnotification.Response": testutil.Build(
			sample.LogStatusNotificationResponse,
			testutil.NoError(logstatusnotification.NewResponse),
		),
		"metervalues.Request": testutil.Build(
			sample.MeterValuesRequest,
			metervalues.NewRequest,
		),
		"metervalues.Response": testutil.Build(
			sample.MeterValuesResponse,
			testutil.NoError(metervalues.NewResponse),
		),
		"notifycharginglimit.Request": testutil.Build(
			sample.NotifyChargingLimitRequest,
			notifycharginglimit.NewRequest,
		),
		"notifycharginglimit.Response": testutil.Build(
			sample.NotifyChargingLimitResponse,
			testutil.NoError(notifycharginglimit.NewResponse),
		),
		"notifycustomerinformation.Request": testutil.Build(
			sample.NotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		),
		"notifycustomerinformation.Response": testutil.Build(
			sample.NotifyCustomerInformationResponse,
			testutil.NoError(notifycustomerinformation.NewResponse),
		),
		"notifydisplaymessages.Request": testutil.Build(
			sample.NotifyDisplayMessagesRequest,
			notifydisplaymessages.NewRequest,
		),
		"notifydisplaymessages.Response": testutil.Build(
			sample.NotifyDisplayMessagesResponse,
			testutil.NoError(notifydisplaymessages.NewResponse),
		),
		"notifyevchargingneeds.Request": testutil.Build(
			sample.NotifyEVChargingNeedsRequest,
			notifyevchargingneeds.NewRequest,
		),
		"notifyevchargingneeds.Response": testutil.Build(
			sample.NotifyEVChargingNeedsResponse,
			notifyevchargingneeds.NewResponse,
		),
		"notifyevchargingschedule.Request": testutil.Build(
			sample.NotifyEVChargingScheduleRequest,
			notifyevchargingschedule.NewRequest,
		),
		"notifyevchargingschedule.Response": testutil.Build(
			sample.NotifyEVChargingScheduleResponse,
			notifyevchargingschedule.NewResponse,
		),
		"notifyevent.Request": testutil.Build(
			sample.NotifyEventRequest,
			notifyevent.NewRequest,
		),
		"notifyevent.Response": testutil.Build(
			sample.NotifyEventResponse,
			testutil.NoError(notifyevent.NewResponse),
		),
		"notifymonitoringreport.Request": testutil.Build(
			sample.NotifyMonitoringReportRequest,
			notifymonitoringreport.NewRequest,
		),
		"notifymonitoringreport.Response": testutil.Build(
			sample.NotifyMonitoringReportResponse,
			testutil.NoError(notifymonitoringreport.NewResponse),
		),
		"notifyreport.Request": testutil.Build(
			sample.NotifyReportRequest,
			notifyreport.NewRequest,
		),
		"notifyreport.Response": testutil.Build(
			sample.NotifyReportResponse,
			testutil.NoError(notifyreport.NewResponse),
		),
		"publishfirmware.Request": testutil.Build(
			sample.PublishFirmwareRequest,
			testutil.NoError(publishfirmware.NewRequest),
		),
		"publishfirmware.Response": testutil.Build(
			sample.PublishFirmwareResponse,
			publishfirmware.NewResponse,
		),
		"publishfirmwarestatusnotification.Request": testutil.Build(
			sample.PublishFirmwareStatusNotificationRequest,
			publishfirmwarestatusnotification.NewRequest,
		),
		"publishfirmwarestatusnotification.Response": testutil.Build(
			sample.PublishFirmwareStatusNotificationResponse,
			testutil.NoError(publishfirmwarestatusnotification.NewResponse),
		),
		"reportchargingprofiles.Request": testutil.Build(
			sample.ReportChargingProfilesRequest,
			reportchargingprofiles.NewRequest,
		),
		"reportchargingprofiles.Response": testutil.Build(
			sample.ReportChargingProfilesResponse,
			testutil.NoError(reportchargingprofiles.NewResponse),
		),
		"requeststarttransaction.Request": testutil.Build(
			sample.RequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
		),
		"requeststarttransaction.Response": testutil.Build(
			sample.RequestStartTransactionResponse,
			requeststarttransaction.NewResponse,
		),
		"requeststoptransaction.Request": testutil.Build(
			sample.RequestStopTransactionRequest,
			testutil.NoError(requeststoptransaction.NewRequest),
		),
		"requeststoptransaction.Response": testutil.Build(
			sample.RequestStopTransactionResponse,
			requeststoptransaction.NewResponse,
		),
		"reservationstatusupdate.Request": testutil.Build(
			sample.ReservationStatusUpdateRequest,
			reservationstatusupdate.NewRequest,
		),
		"reservationstatusupdate.Response": testutil.Build(
			sample.ReservationStatusUpdateResponse,
			testutil.NoError(reservationstatusupdate.NewResponse),
		),
		"reservenow.Request": testutil.Build(
			sample.ReserveNowRequest,
			reservenow.NewRequest,
		),
		"reservenow.Response": testutil.Build(
			sample.ReserveNowResponse,
			reservenow.NewResponse,
		),
		"reset.Request": testutil.Build(
			sample.ResetRequest,
			reset.NewRequest,
		),
		"reset.Response": testutil.Build(
			sample.ResetResponse,
			reset.NewResponse,
		),
		"securityeventnotification.Request": testutil.Build(
			sample.SecurityEventNotificationRequest,
			testutil.NoError(securityeventnotification.NewRequest),
		),
		"securityeventnotification.Response": testutil.Build(
			sample.SecurityEventNotificationResponse,
			testutil.NoError(securityeventnotification.NewResponse),
		),
		"sendlocallist.Request": testutil.Build(
			sample.SendLocalListRequest,
			sendlocallist.NewRequest,
		),
		"sendlocallist.Response": testutil.Build(
			sample.SendLocalListResponse,
			sendlocallist.NewResponse,
		),
		"setchargingprofile.Request": testutil.Build(
			sample.SetChargingProfileRequest,
			setchargingprofile.NewRequest,
		),
		"setchargingprofile.Response": testutil.Build(
			sample.SetChargingProfileResponse,
			setchargingprofile.NewResponse,
		),
		"setdisplaymessage.Request": testutil.Build(
			sample.SetDisplayMessageRequest,
			setdisplaymessage.NewRequest,
		),
		"setdisplaymessage.Response": testutil.Build(
			sample.SetDisplayMessageResponse,
			setdisplaymessage.NewResponse,
		),
		"setmonitoringbase.Request": testutil.Build(
			sample.SetMonitoringBaseRequest,
			setmonitoringbase.NewRequest,
		),
		"setmonitoringbase.Response": testutil.Build(
			sample.SetMonitoringBaseResponse,
			setmonitoringbase.NewResponse,
		),
		"setmonitoringlevel.Request": testutil.Build(
			sample.SetMonitoringLevelRequest,
			setmonitoringlevel.NewRequest,
		),
		"setmonitoringlevel.Response": testutil.Build(
			sample.SetMonitoringLevelResponse,
			setmonitoringlevel.NewResponse,
		),
		"setnetworkprofile.Request": testutil.Build(
			sample.SetNetworkProfileRequest,
			setnetworkprofile.NewRequest,
		),
		"setnetworkprofile.Response": testutil.Build(
			sample.SetNetworkProfileResponse,
			setnetworkprofile.NewResponse,
		),
		"setvariablemonitoring.Request": testutil.Build(
			sample.SetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
		),
		"setvariablemonitoring.Response": testutil.Build(
			sample.SetVariableMonitoringResponse,
			setvariablemonitoring.NewResponse,
		),
		"setvariables.Request": testutil.Build(
			sample.SetVariablesRequest,
			setvariables.NewRequest,
		),
		"setvariables.Response": testutil.Build(
			sample.SetVariablesResponse,
			setvariables.NewResponse,
		),
		"signcertificate.Request": testutil.Build(
			sample.SignCertificateRequest,
			signcertificate.NewRequest,
		),
		"signcertificate.Response": testutil.Build(
			sample.SignCertificateResponse,
			signcertificate.NewResponse,
		),
		"statusnotification.Request": testutil.Build(
			sample.StatusNotificationRequest,
			statusnotification.NewRequest,
		),
		"statusnotification.Response": testutil.Build(
			sample.StatusNotificationResponse,
			testutil.NoError(statusnotification.NewResponse),
		),
		"transactionevent.Request": testutil.Build(
			sample.TransactionEventRequest,
			transactionevent.NewRequest,
		),
		"transactionevent.Response": testutil.Build(
			sample.TransactionEventResponse,
			transactionevent.NewResponse,
		),
		"triggermessage.Request": testutil.Build(
			sample.TriggerMessageRequest,
			triggermessage.NewRequest,
		),
		"triggermessage.Response": testutil.Build(
			sample.TriggerMessageResponse,
			triggermessage.NewResponse,
		),
		"unlockconnector.Request": testutil.Build(
			sample.UnlockConnectorRequest,
			testutil.NoError(unlockconnector.NewRequest),
		),
		"unlockconnector.Response": testutil.Build(
			sample.UnlockConnectorResponse,
			unlockconnector.NewResponse,
		),
		"unpublishfirmware.Request": testutil.Build(
			sample.UnpublishFirmwareRequest,
			testutil.NoError(unpublishfirmware.NewRequest),
		),
		"unpublishfirmware.Response": testutil.Build(
			sample.UnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		),
		"updatefirmware.Request": testutil.Build(
			sample.UpdateFirmwareRequest,
			testutil.NoError(updatefirmware.NewRequest),
		),
		"updatefirmware.Response": testutil.Build(
			sample.UpdateFirmwareResponse,
			updatefirmware.NewResponse,
		),
	}

	for name, build := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testutil.RequireNoError(t, build())
		})
	}
}
