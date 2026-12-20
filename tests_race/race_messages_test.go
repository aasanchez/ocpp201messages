//go:build race

package race

import (
	"testing"

	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/cancelreservation"
	"github.com/evcorehq/ocpp201messages/certificatesigned"
	"github.com/evcorehq/ocpp201messages/changeavailability"
	"github.com/evcorehq/ocpp201messages/clearcache"
	"github.com/evcorehq/ocpp201messages/clearchargingprofile"
	"github.com/evcorehq/ocpp201messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp201messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp201messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/costupdated"
	"github.com/evcorehq/ocpp201messages/customerinformation"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/deletecertificate"
	"github.com/evcorehq/ocpp201messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/getbasereport"
	"github.com/evcorehq/ocpp201messages/getcertificatestatus"
	"github.com/evcorehq/ocpp201messages/getchargingprofiles"
	"github.com/evcorehq/ocpp201messages/getcompositeschedule"
	"github.com/evcorehq/ocpp201messages/getdisplaymessages"
	"github.com/evcorehq/ocpp201messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp201messages/getlocallistversion"
	"github.com/evcorehq/ocpp201messages/getlog"
	"github.com/evcorehq/ocpp201messages/getmonitoringreport"
	"github.com/evcorehq/ocpp201messages/getreport"
	"github.com/evcorehq/ocpp201messages/gettransactionstatus"
	"github.com/evcorehq/ocpp201messages/getvariables"
	"github.com/evcorehq/ocpp201messages/heartbeat"
	"github.com/evcorehq/ocpp201messages/installcertificate"
	"github.com/evcorehq/ocpp201messages/internal/testutil"
	"github.com/evcorehq/ocpp201messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp201messages/logstatusnotification"
	"github.com/evcorehq/ocpp201messages/metervalues"
	"github.com/evcorehq/ocpp201messages/notifycharginglimit"
	"github.com/evcorehq/ocpp201messages/notifycustomerinformation"
	"github.com/evcorehq/ocpp201messages/notifydisplaymessages"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp201messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp201messages/notifyevent"
	"github.com/evcorehq/ocpp201messages/notifymonitoringreport"
	"github.com/evcorehq/ocpp201messages/notifyreport"
	"github.com/evcorehq/ocpp201messages/publishfirmware"
	"github.com/evcorehq/ocpp201messages/publishfirmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/reportchargingprofiles"
	"github.com/evcorehq/ocpp201messages/requeststarttransaction"
	"github.com/evcorehq/ocpp201messages/requeststoptransaction"
	"github.com/evcorehq/ocpp201messages/reservationstatusupdate"
	"github.com/evcorehq/ocpp201messages/reservenow"
	"github.com/evcorehq/ocpp201messages/reset"
	"github.com/evcorehq/ocpp201messages/securityeventnotification"
	"github.com/evcorehq/ocpp201messages/sendlocallist"
	"github.com/evcorehq/ocpp201messages/setchargingprofile"
	"github.com/evcorehq/ocpp201messages/setdisplaymessage"
	"github.com/evcorehq/ocpp201messages/setmonitoringbase"
	"github.com/evcorehq/ocpp201messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp201messages/setnetworkprofile"
	"github.com/evcorehq/ocpp201messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/setvariables"
	"github.com/evcorehq/ocpp201messages/signcertificate"
	"github.com/evcorehq/ocpp201messages/statusnotification"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	"github.com/evcorehq/ocpp201messages/unlockconnector"
	"github.com/evcorehq/ocpp201messages/unpublishfirmware"
	"github.com/evcorehq/ocpp201messages/updatefirmware"
)

// TestRace_Messages builds each message part from its sample, then changes
// the fields that the caller passed in (worker 0) while the other workers
// compare the message with a second one built from the same sample. A
// message that shared memory with its fields would fail.
//
//nolint:funlen,maintidx,revive // One entry for each message part.
func TestRace_Messages(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"authorize.Request": raceOf(
			sample.AuthorizeRequest,
			authorize.NewRequest,
		),
		"authorize.Response": raceOf(
			sample.AuthorizeResponse,
			authorize.NewResponse,
		),
		"bootnotification.Request": raceOf(
			sample.BootNotificationRequest,
			bootnotification.NewRequest,
		),
		"bootnotification.Response": raceOf(
			sample.BootNotificationResponse,
			bootnotification.NewResponse,
		),
		"cancelreservation.Request": raceOf(
			sample.CancelReservationRequest,
			testutil.NoError(cancelreservation.NewRequest),
		),
		"cancelreservation.Response": raceOf(
			sample.CancelReservationResponse,
			cancelreservation.NewResponse,
		),
		"certificatesigned.Request": raceOf(
			sample.CertificateSignedRequest,
			certificatesigned.NewRequest,
		),
		"certificatesigned.Response": raceOf(
			sample.CertificateSignedResponse,
			certificatesigned.NewResponse,
		),
		"changeavailability.Request": raceOf(
			sample.ChangeAvailabilityRequest,
			changeavailability.NewRequest,
		),
		"changeavailability.Response": raceOf(
			sample.ChangeAvailabilityResponse,
			changeavailability.NewResponse,
		),
		"clearcache.Request": raceOf(
			sample.ClearCacheRequest,
			testutil.NoError(clearcache.NewRequest),
		),
		"clearcache.Response": raceOf(
			sample.ClearCacheResponse,
			clearcache.NewResponse,
		),
		"clearchargingprofile.Request": raceOf(
			sample.ClearChargingProfileRequest,
			testutil.NoError(clearchargingprofile.NewRequest),
		),
		"clearchargingprofile.Response": raceOf(
			sample.ClearChargingProfileResponse,
			clearchargingprofile.NewResponse,
		),
		"cleardisplaymessage.Request": raceOf(
			sample.ClearDisplayMessageRequest,
			testutil.NoError(cleardisplaymessage.NewRequest),
		),
		"cleardisplaymessage.Response": raceOf(
			sample.ClearDisplayMessageResponse,
			cleardisplaymessage.NewResponse,
		),
		"clearedcharginglimit.Request": raceOf(
			sample.ClearedChargingLimitRequest,
			clearedcharginglimit.NewRequest,
		),
		"clearedcharginglimit.Response": raceOf(
			sample.ClearedChargingLimitResponse,
			testutil.NoError(clearedcharginglimit.NewResponse),
		),
		"clearvariablemonitoring.Request": raceOf(
			sample.ClearVariableMonitoringRequest,
			clearvariablemonitoring.NewRequest,
		),
		"clearvariablemonitoring.Response": raceOf(
			sample.ClearVariableMonitoringResponse,
			clearvariablemonitoring.NewResponse,
		),
		"costupdated.Request": raceOf(
			sample.CostUpdatedRequest,
			costupdated.NewRequest,
		),
		"costupdated.Response": raceOf(
			sample.CostUpdatedResponse,
			testutil.NoError(costupdated.NewResponse),
		),
		"customerinformation.Request": raceOf(
			sample.CustomerInformationRequest,
			customerinformation.NewRequest,
		),
		"customerinformation.Response": raceOf(
			sample.CustomerInformationResponse,
			customerinformation.NewResponse,
		),
		"datatransfer.Request": raceOf(
			sample.DataTransferRequest,
			testutil.NoError(datatransfer.NewRequest),
		),
		"datatransfer.Response": raceOf(
			sample.DataTransferResponse,
			datatransfer.NewResponse,
		),
		"deletecertificate.Request": raceOf(
			sample.DeleteCertificateRequest,
			deletecertificate.NewRequest,
		),
		"deletecertificate.Response": raceOf(
			sample.DeleteCertificateResponse,
			deletecertificate.NewResponse,
		),
		"firmwarestatusnotification.Request": raceOf(
			sample.FirmwareStatusNotificationRequest,
			firmwarestatusnotification.NewRequest,
		),
		"firmwarestatusnotification.Response": raceOf(
			sample.FirmwareStatusNotificationResponse,
			testutil.NoError(firmwarestatusnotification.NewResponse),
		),
		"get15118evcertificate.Request": raceOf(
			sample.Get15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		),
		"get15118evcertificate.Response": raceOf(
			sample.Get15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		),
		"getbasereport.Request": raceOf(
			sample.GetBaseReportRequest,
			getbasereport.NewRequest,
		),
		"getbasereport.Response": raceOf(
			sample.GetBaseReportResponse,
			getbasereport.NewResponse,
		),
		"getcertificatestatus.Request": raceOf(
			sample.GetCertificateStatusRequest,
			getcertificatestatus.NewRequest,
		),
		"getcertificatestatus.Response": raceOf(
			sample.GetCertificateStatusResponse,
			getcertificatestatus.NewResponse,
		),
		"getchargingprofiles.Request": raceOf(
			sample.GetChargingProfilesRequest,
			testutil.NoError(getchargingprofiles.NewRequest),
		),
		"getchargingprofiles.Response": raceOf(
			sample.GetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		),
		"getcompositeschedule.Request": raceOf(
			sample.GetCompositeScheduleRequest,
			getcompositeschedule.NewRequest,
		),
		"getcompositeschedule.Response": raceOf(
			sample.GetCompositeScheduleResponse,
			getcompositeschedule.NewResponse,
		),
		"getdisplaymessages.Request": raceOf(
			sample.GetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		),
		"getdisplaymessages.Response": raceOf(
			sample.GetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		),
		"getinstalledcertificateids.Request": raceOf(
			sample.GetInstalledCertificateIDsRequest,
			getinstalledcertificateids.NewRequest,
		),
		"getinstalledcertificateids.Response": raceOf(
			sample.GetInstalledCertificateIDsResponse,
			getinstalledcertificateids.NewResponse,
		),
		"getlocallistversion.Request": raceOf(
			sample.GetLocalListVersionRequest,
			testutil.NoError(getlocallistversion.NewRequest),
		),
		"getlocallistversion.Response": raceOf(
			sample.GetLocalListVersionResponse,
			testutil.NoError(getlocallistversion.NewResponse),
		),
		"getlog.Request": raceOf(
			sample.GetLogRequest,
			getlog.NewRequest,
		),
		"getlog.Response": raceOf(
			sample.GetLogResponse,
			getlog.NewResponse,
		),
		"getmonitoringreport.Request": raceOf(
			sample.GetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		),
		"getmonitoringreport.Response": raceOf(
			sample.GetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		),
		"getreport.Request": raceOf(
			sample.GetReportRequest,
			getreport.NewRequest,
		),
		"getreport.Response": raceOf(
			sample.GetReportResponse,
			getreport.NewResponse,
		),
		"gettransactionstatus.Request": raceOf(
			sample.GetTransactionStatusRequest,
			testutil.NoError(gettransactionstatus.NewRequest),
		),
		"gettransactionstatus.Response": raceOf(
			sample.GetTransactionStatusResponse,
			testutil.NoError(gettransactionstatus.NewResponse),
		),
		"getvariables.Request": raceOf(
			sample.GetVariablesRequest,
			getvariables.NewRequest,
		),
		"getvariables.Response": raceOf(
			sample.GetVariablesResponse,
			getvariables.NewResponse,
		),
		"heartbeat.Request": raceOf(
			sample.HeartbeatRequest,
			testutil.NoError(heartbeat.NewRequest),
		),
		"heartbeat.Response": raceOf(
			sample.HeartbeatResponse,
			testutil.NoError(heartbeat.NewResponse),
		),
		"installcertificate.Request": raceOf(
			sample.InstallCertificateRequest,
			installcertificate.NewRequest,
		),
		"installcertificate.Response": raceOf(
			sample.InstallCertificateResponse,
			installcertificate.NewResponse,
		),
		"logstatusnotification.Request": raceOf(
			sample.LogStatusNotificationRequest,
			logstatusnotification.NewRequest,
		),
		"logstatusnotification.Response": raceOf(
			sample.LogStatusNotificationResponse,
			testutil.NoError(logstatusnotification.NewResponse),
		),
		"metervalues.Request": raceOf(
			sample.MeterValuesRequest,
			metervalues.NewRequest,
		),
		"metervalues.Response": raceOf(
			sample.MeterValuesResponse,
			testutil.NoError(metervalues.NewResponse),
		),
		"notifycharginglimit.Request": raceOf(
			sample.NotifyChargingLimitRequest,
			notifycharginglimit.NewRequest,
		),
		"notifycharginglimit.Response": raceOf(
			sample.NotifyChargingLimitResponse,
			testutil.NoError(notifycharginglimit.NewResponse),
		),
		"notifycustomerinformation.Request": raceOf(
			sample.NotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		),
		"notifycustomerinformation.Response": raceOf(
			sample.NotifyCustomerInformationResponse,
			testutil.NoError(notifycustomerinformation.NewResponse),
		),
		"notifydisplaymessages.Request": raceOf(
			sample.NotifyDisplayMessagesRequest,
			notifydisplaymessages.NewRequest,
		),
		"notifydisplaymessages.Response": raceOf(
			sample.NotifyDisplayMessagesResponse,
			testutil.NoError(notifydisplaymessages.NewResponse),
		),
		"notifyevchargingneeds.Request": raceOf(
			sample.NotifyEVChargingNeedsRequest,
			notifyevchargingneeds.NewRequest,
		),
		"notifyevchargingneeds.Response": raceOf(
			sample.NotifyEVChargingNeedsResponse,
			notifyevchargingneeds.NewResponse,
		),
		"notifyevchargingschedule.Request": raceOf(
			sample.NotifyEVChargingScheduleRequest,
			notifyevchargingschedule.NewRequest,
		),
		"notifyevchargingschedule.Response": raceOf(
			sample.NotifyEVChargingScheduleResponse,
			notifyevchargingschedule.NewResponse,
		),
		"notifyevent.Request": raceOf(
			sample.NotifyEventRequest,
			notifyevent.NewRequest,
		),
		"notifyevent.Response": raceOf(
			sample.NotifyEventResponse,
			testutil.NoError(notifyevent.NewResponse),
		),
		"notifymonitoringreport.Request": raceOf(
			sample.NotifyMonitoringReportRequest,
			notifymonitoringreport.NewRequest,
		),
		"notifymonitoringreport.Response": raceOf(
			sample.NotifyMonitoringReportResponse,
			testutil.NoError(notifymonitoringreport.NewResponse),
		),
		"notifyreport.Request": raceOf(
			sample.NotifyReportRequest,
			notifyreport.NewRequest,
		),
		"notifyreport.Response": raceOf(
			sample.NotifyReportResponse,
			testutil.NoError(notifyreport.NewResponse),
		),
		"publishfirmware.Request": raceOf(
			sample.PublishFirmwareRequest,
			testutil.NoError(publishfirmware.NewRequest),
		),
		"publishfirmware.Response": raceOf(
			sample.PublishFirmwareResponse,
			publishfirmware.NewResponse,
		),
		"publishfirmwarestatusnotification.Request": raceOf(
			sample.PublishFirmwareStatusNotificationRequest,
			publishfirmwarestatusnotification.NewRequest,
		),
		"publishfirmwarestatusnotification.Response": raceOf(
			sample.PublishFirmwareStatusNotificationResponse,
			testutil.NoError(publishfirmwarestatusnotification.NewResponse),
		),
		"reportchargingprofiles.Request": raceOf(
			sample.ReportChargingProfilesRequest,
			reportchargingprofiles.NewRequest,
		),
		"reportchargingprofiles.Response": raceOf(
			sample.ReportChargingProfilesResponse,
			testutil.NoError(reportchargingprofiles.NewResponse),
		),
		"requeststarttransaction.Request": raceOf(
			sample.RequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
		),
		"requeststarttransaction.Response": raceOf(
			sample.RequestStartTransactionResponse,
			requeststarttransaction.NewResponse,
		),
		"requeststoptransaction.Request": raceOf(
			sample.RequestStopTransactionRequest,
			testutil.NoError(requeststoptransaction.NewRequest),
		),
		"requeststoptransaction.Response": raceOf(
			sample.RequestStopTransactionResponse,
			requeststoptransaction.NewResponse,
		),
		"reservationstatusupdate.Request": raceOf(
			sample.ReservationStatusUpdateRequest,
			reservationstatusupdate.NewRequest,
		),
		"reservationstatusupdate.Response": raceOf(
			sample.ReservationStatusUpdateResponse,
			testutil.NoError(reservationstatusupdate.NewResponse),
		),
		"reservenow.Request": raceOf(
			sample.ReserveNowRequest,
			reservenow.NewRequest,
		),
		"reservenow.Response": raceOf(
			sample.ReserveNowResponse,
			reservenow.NewResponse,
		),
		"reset.Request": raceOf(
			sample.ResetRequest,
			reset.NewRequest,
		),
		"reset.Response": raceOf(
			sample.ResetResponse,
			reset.NewResponse,
		),
		"securityeventnotification.Request": raceOf(
			sample.SecurityEventNotificationRequest,
			testutil.NoError(securityeventnotification.NewRequest),
		),
		"securityeventnotification.Response": raceOf(
			sample.SecurityEventNotificationResponse,
			testutil.NoError(securityeventnotification.NewResponse),
		),
		"sendlocallist.Request": raceOf(
			sample.SendLocalListRequest,
			sendlocallist.NewRequest,
		),
		"sendlocallist.Response": raceOf(
			sample.SendLocalListResponse,
			sendlocallist.NewResponse,
		),
		"setchargingprofile.Request": raceOf(
			sample.SetChargingProfileRequest,
			setchargingprofile.NewRequest,
		),
		"setchargingprofile.Response": raceOf(
			sample.SetChargingProfileResponse,
			setchargingprofile.NewResponse,
		),
		"setdisplaymessage.Request": raceOf(
			sample.SetDisplayMessageRequest,
			setdisplaymessage.NewRequest,
		),
		"setdisplaymessage.Response": raceOf(
			sample.SetDisplayMessageResponse,
			setdisplaymessage.NewResponse,
		),
		"setmonitoringbase.Request": raceOf(
			sample.SetMonitoringBaseRequest,
			setmonitoringbase.NewRequest,
		),
		"setmonitoringbase.Response": raceOf(
			sample.SetMonitoringBaseResponse,
			setmonitoringbase.NewResponse,
		),
		"setmonitoringlevel.Request": raceOf(
			sample.SetMonitoringLevelRequest,
			setmonitoringlevel.NewRequest,
		),
		"setmonitoringlevel.Response": raceOf(
			sample.SetMonitoringLevelResponse,
			setmonitoringlevel.NewResponse,
		),
		"setnetworkprofile.Request": raceOf(
			sample.SetNetworkProfileRequest,
			setnetworkprofile.NewRequest,
		),
		"setnetworkprofile.Response": raceOf(
			sample.SetNetworkProfileResponse,
			setnetworkprofile.NewResponse,
		),
		"setvariablemonitoring.Request": raceOf(
			sample.SetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
		),
		"setvariablemonitoring.Response": raceOf(
			sample.SetVariableMonitoringResponse,
			setvariablemonitoring.NewResponse,
		),
		"setvariables.Request": raceOf(
			sample.SetVariablesRequest,
			setvariables.NewRequest,
		),
		"setvariables.Response": raceOf(
			sample.SetVariablesResponse,
			setvariables.NewResponse,
		),
		"signcertificate.Request": raceOf(
			sample.SignCertificateRequest,
			signcertificate.NewRequest,
		),
		"signcertificate.Response": raceOf(
			sample.SignCertificateResponse,
			signcertificate.NewResponse,
		),
		"statusnotification.Request": raceOf(
			sample.StatusNotificationRequest,
			statusnotification.NewRequest,
		),
		"statusnotification.Response": raceOf(
			sample.StatusNotificationResponse,
			testutil.NoError(statusnotification.NewResponse),
		),
		"transactionevent.Request": raceOf(
			sample.TransactionEventRequest,
			transactionevent.NewRequest,
		),
		"transactionevent.Response": raceOf(
			sample.TransactionEventResponse,
			transactionevent.NewResponse,
		),
		"triggermessage.Request": raceOf(
			sample.TriggerMessageRequest,
			triggermessage.NewRequest,
		),
		"triggermessage.Response": raceOf(
			sample.TriggerMessageResponse,
			triggermessage.NewResponse,
		),
		"unlockconnector.Request": raceOf(
			sample.UnlockConnectorRequest,
			testutil.NoError(unlockconnector.NewRequest),
		),
		"unlockconnector.Response": raceOf(
			sample.UnlockConnectorResponse,
			unlockconnector.NewResponse,
		),
		"unpublishfirmware.Request": raceOf(
			sample.UnpublishFirmwareRequest,
			testutil.NoError(unpublishfirmware.NewRequest),
		),
		"unpublishfirmware.Response": raceOf(
			sample.UnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		),
		"updatefirmware.Request": raceOf(
			sample.UpdateFirmwareRequest,
			testutil.NoError(updatefirmware.NewRequest),
		),
		"updatefirmware.Response": raceOf(
			sample.UpdateFirmwareResponse,
			updatefirmware.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
