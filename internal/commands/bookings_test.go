package commands

import (
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func newBookingsListTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "list"}
	addPaginationFlags(cmd)
	for _, flag := range []string{
		"host-email", "client-email", "type", "sorting-key", "sorting-order",
		"search", "meeting-sid", "starts-after", "starts-before", "parent-booking-id",
	} {
		cmd.Flags().String(flag, "", "")
	}
	return cmd
}

func newBookingsUpdateTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "update"}
	for _, flag := range []string{
		"name", "email", "status", "cancel-reason", "rejection-reason", "slot-date",
		"slot-start-time", "time-zone", "reschedule-reason", "preferred-meeting-spot", "meeting-outcome-id",
		"phonenumber", "metadata",
	} {
		cmd.Flags().String(flag, "", "")
	}
	cmd.Flags().Bool("override-availability", false, "")
	cmd.Flags().StringArray("host-email", nil, "")
	return cmd
}

func newBookingsCreateTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "create"}
	for _, flag := range []string{
		"meeting-slug", "email", "name", "slot-date", "slot-start-time", "time-zone",
		"preferred-meeting-spot", "host-email", "phonenumber", "metadata", "form-responses", "add-on-service-ids",
		"discount-code", "payment-received-via", "transaction-id", "payment-notes", "utm-source",
	} {
		cmd.Flags().String(flag, "", "")
	}
	cmd.Flags().Bool("override-availability", false, "")
	cmd.Flags().Bool("reserve-slot", false, "")
	cmd.Flags().Bool("send-payment-link", true, "")
	cmd.Flags().Bool("confirm-without-payment", false, "")
	return cmd
}

func setFlags(t *testing.T, cmd *cobra.Command, values map[string]string) {
	t.Helper()
	for flag, value := range values {
		if err := cmd.Flags().Set(flag, value); err != nil {
			t.Fatalf("set %s: %v", flag, err)
		}
	}
}

var requiredBookingCreateFlags = map[string]string{
	"meeting-slug":    "meeting-with-oliver",
	"email":           "eve@example.com",
	"name":            "Eve Smith",
	"slot-date":       "2026-10-05",
	"slot-start-time": "08:00 PM",
	"time-zone":       "Asia/Kolkata",
}

var requiredBookingCreateBody = map[string]interface{}{
	"meeting_slug":    "meeting-with-oliver",
	"email":           "eve@example.com",
	"name":            "Eve Smith",
	"slot_date":       "2026-10-05",
	"slot_start_time": "08:00 PM",
	"time_zone":       "Asia/Kolkata",
}

func TestBookingCreateBody_SendsOnlyTheRequiredFieldsByDefault(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, requiredBookingCreateFlags)

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	if !reflect.DeepEqual(body, requiredBookingCreateBody) {
		t.Errorf("body = %v, want %v", body, requiredBookingCreateBody)
	}
}

func TestBookingCreateBody_SendsOverrideAvailabilityAndHostEmail(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, requiredBookingCreateFlags)
	setFlags(t, cmd, map[string]string{
		"override-availability":  "true",
		"host-email":             "oliver@example.com",
		"preferred-meeting-spot": "zoom",
	})

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{
		"override_availability":  true,
		"host_email":             "oliver@example.com",
		"preferred_meeting_spot": "zoom",
	}
	for key, value := range requiredBookingCreateBody {
		want[key] = value
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingUpdateBody_SendsOverrideAvailabilityWithTheReschedule(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()
	setFlags(t, cmd, map[string]string{
		"slot-date":             "2026-10-05",
		"slot-start-time":       "09:00 PM",
		"time-zone":             "Asia/Kolkata",
		"override-availability": "true",
	})

	body, err := bookingUpdateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{
		"slot_date":             "2026-10-05",
		"slot_start_time":       "09:00 PM",
		"time_zone":             "Asia/Kolkata",
		"override_availability": true,
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingsListParams_SendsSearchAndDateRangeFilters(t *testing.T) {
	cmd := newBookingsListTestCmd()
	for flag, value := range map[string]string{
		"search":        "acme.com",
		"meeting-sid":   "abc123x",
		"starts-after":  "2026-10-01",
		"starts-before": "2026-10-31T23:59:59-04:00",
	} {
		if err := cmd.Flags().Set(flag, value); err != nil {
			t.Fatalf("set %s: %v", flag, err)
		}
	}

	params := bookingsListParams(cmd)

	for param, want := range map[string]string{
		"search":        "acme.com",
		"meeting_sid":   "abc123x",
		"starts_after":  "2026-10-01",
		"starts_before": "2026-10-31T23:59:59-04:00",
	} {
		if got := params.Get(param); got != want {
			t.Errorf("%s = %q, want %q", param, got, want)
		}
	}
}

func TestBookingsListParams_Empty(t *testing.T) {
	cmd := newBookingsListTestCmd()

	params := bookingsListParams(cmd)

	if len(params) != 0 {
		t.Errorf("params = %v, want empty", params)
	}
}

func TestBookingUpdateBody_SendsRescheduleSpotAndOutcome(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()
	for flag, value := range map[string]string{
		"slot-date":              "2026-10-06",
		"slot-start-time":        "10:00",
		"preferred-meeting-spot": "zoom",
		"meeting-outcome-id":     "outcome-1",
	} {
		if err := cmd.Flags().Set(flag, value); err != nil {
			t.Fatalf("set %s: %v", flag, err)
		}
	}

	body, err := bookingUpdateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{
		"slot_date":              "2026-10-06",
		"slot_start_time":        "10:00",
		"preferred_meeting_spot": "zoom",
		"meeting_outcome_id":     "outcome-1",
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingUpdateBody_SendsAnExplicitlyEmptyOutcomeToClearIt(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()
	if err := cmd.Flags().Set("meeting-outcome-id", ""); err != nil {
		t.Fatalf("set meeting-outcome-id: %v", err)
	}

	body, err := bookingUpdateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{"meeting_outcome_id": ""}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingUpdateBody_OmitsFlagsTheCallerNeverSet(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()

	body, err := bookingUpdateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	if len(body) != 0 {
		t.Errorf("body = %v, want empty", body)
	}
}

func TestBookingCreateBody_SendsPhoneMetadataFormResponsesAndAddOns(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, map[string]string{
		"meeting-slug":       "meeting-with-oliver",
		"name":               "Eve Smith",
		"slot-date":          "2026-10-05",
		"slot-start-time":    "08:00 PM",
		"time-zone":          "Asia/Kolkata",
		"phonenumber":        "+14155550100",
		"metadata":           `{"source":"crm"}`,
		"form-responses":     `{"company":"Acme"}`,
		"add-on-service-ids": "a1,a2",
		"reserve-slot":       "true",
		"send-payment-link":  "false",
	})

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{
		"meeting_slug":       "meeting-with-oliver",
		"name":               "Eve Smith",
		"slot_date":          "2026-10-05",
		"slot_start_time":    "08:00 PM",
		"time_zone":          "Asia/Kolkata",
		"phonenumber":        "+14155550100",
		"metadata":           map[string]any{"source": "crm"},
		"form_responses":     map[string]any{"company": "Acme"},
		"add_on_service_ids": []string{"a1", "a2"},
		"reserve_slot":       true,
		"send_payment_link":  false,
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingCreateBody_SendsConfirmWithoutPaymentWithCollectedPaymentAndDiscountCode(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, map[string]string{
		"meeting-slug":            "meeting-with-oliver",
		"name":                    "Eve Smith",
		"email":                   "eve@example.com",
		"slot-date":               "2026-10-05",
		"slot-start-time":         "10:00 AM",
		"time-zone":               "Asia/Kolkata",
		"metadata":                `{"fee_id":"fee-1"}`,
		"discount-code":           "SAVE50",
		"confirm-without-payment": "true",
		"payment-received-via":    "online",
		"transaction-id":          "TXN 77",
		"payment-notes":           "Paid by UPI",
	})

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{
		"meeting_slug":            "meeting-with-oliver",
		"name":                    "Eve Smith",
		"email":                   "eve@example.com",
		"slot_date":               "2026-10-05",
		"slot_start_time":         "10:00 AM",
		"time_zone":               "Asia/Kolkata",
		"metadata":                map[string]any{"fee_id": "fee-1"},
		"discount_code":           "SAVE50",
		"confirm_without_payment": true,
		"collected_payment": map[string]interface{}{
			"received_via":   "online",
			"transaction_id": "TXN 77",
			"notes":          "Paid by UPI",
		},
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingCreateBody_SendsUtmSource(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, requiredBookingCreateFlags)
	setFlags(t, cmd, map[string]string{"utm-source": "linkedin"})

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	if body["utm_source"] != "linkedin" {
		t.Errorf("utm_source = %v, want linkedin", body["utm_source"])
	}
}

func TestBookingCreateBody_OmitsCollectedPaymentWhenNoPaymentFlagIsSet(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, map[string]string{"email": "eve@example.com", "confirm-without-payment": "true"})

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	if _, ok := body["collected_payment"]; ok {
		t.Errorf("body = %v, want no collected_payment", body)
	}
}

func TestBookingCreateBody_RejectsInvalidMetadata(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, map[string]string{"email": "eve@example.com", "metadata": "not json"})

	_, err := bookingCreateBody(cmd)

	if err == nil || !strings.HasPrefix(err.Error(), "--metadata must be a JSON object: ") {
		t.Errorf("err = %v, want --metadata must be a JSON object", err)
	}
}

func TestBookingCreateBody_RejectsInvalidFormResponses(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, map[string]string{"email": "eve@example.com", "form-responses": "[1]"})

	_, err := bookingCreateBody(cmd)

	if err == nil || !strings.HasPrefix(err.Error(), "--form-responses must be a JSON object: ") {
		t.Errorf("err = %v, want --form-responses must be a JSON object", err)
	}
}

func TestBookingUpdateBody_SendsPhoneAndMetadata(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()
	setFlags(t, cmd, map[string]string{"phonenumber": "+14155550100", "metadata": `{"source":"crm"}`})

	body, err := bookingUpdateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{"phonenumber": "+14155550100", "metadata": map[string]any{"source": "crm"}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingsListParams_SendsParentBookingID(t *testing.T) {
	cmd := newBookingsListTestCmd()
	setFlags(t, cmd, map[string]string{"parent-booking-id": "bkg_1"})

	params := bookingsListParams(cmd)

	if got := params.Get("parent_booking_id"); got != "bkg_1" {
		t.Errorf("parent_booking_id = %q, want bkg_1", got)
	}
}

func TestBookingCreateBody_RequiresEmailOrPhoneNumber(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, requiredBookingCreateFlags)
	setFlags(t, cmd, map[string]string{"email": ""})

	_, err := bookingCreateBody(cmd)

	if err == nil || err.Error() != "pass --email or --phonenumber" {
		t.Errorf("err = %v, want pass --email or --phonenumber", err)
	}
}

func TestBookingCreateBody_AcceptsPhoneNumberWithoutEmail(t *testing.T) {
	cmd := newBookingsCreateTestCmd()
	setFlags(t, cmd, requiredBookingCreateFlags)
	setFlags(t, cmd, map[string]string{"email": "", "phonenumber": "+15551234567"})

	body, err := bookingCreateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	if body["phonenumber"] != "+15551234567" {
		t.Errorf("phonenumber = %v, want +15551234567", body["phonenumber"])
	}
	if _, present := body["email"]; present {
		t.Errorf("email present without --email")
	}
}

func TestBookingUpdateBody_RejectsInvalidMetadata(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()
	setFlags(t, cmd, map[string]string{"metadata": "not json"})

	_, err := bookingUpdateBody(cmd)

	if err == nil || !strings.HasPrefix(err.Error(), "--metadata must be a JSON object: ") {
		t.Errorf("err = %v, want --metadata must be a JSON object", err)
	}
}

func TestBookingUpdateBody_SendsEveryHostEmailAsHostEmails(t *testing.T) {
	cmd := newBookingsUpdateTestCmd()
	for _, email := range []string{"oliver@example.com", "maya@example.com"} {
		if err := cmd.Flags().Set("host-email", email); err != nil {
			t.Fatalf("set host-email: %v", err)
		}
	}

	body, err := bookingUpdateBody(cmd)
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	want := map[string]interface{}{"host_emails": []string{"oliver@example.com", "maya@example.com"}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}
