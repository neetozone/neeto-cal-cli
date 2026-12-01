package commands

import (
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func bookingLimitsUpdateCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "update"}
	addBookingLimitsUpdateFlags(cmd)
	return cmd
}

func TestBookingLimitsBody_ClearSendsEmptyList(t *testing.T) {
	cmd := bookingLimitsUpdateCommand()
	setFlags(t, cmd, map[string]string{"clear": "true"})

	body, err := bookingLimitsBody(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if limits, ok := body["booking_limits"].([]any); !ok || len(limits) != 0 {
		t.Errorf("booking_limits = %#v, want empty list", body["booking_limits"])
	}
}

func TestBookingLimitsBody_ReadsJSONFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "limits.json")
	if err := os.WriteFile(path, []byte(`{"booking_limits": [{"period": "week", "limit": 10}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := bookingLimitsUpdateCommand()
	setFlags(t, cmd, map[string]string{"json-file": path})

	body, err := bookingLimitsBody(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if limits, ok := body["booking_limits"].([]any); !ok || len(limits) != 1 {
		t.Errorf("booking_limits = %#v, want one limit", body["booking_limits"])
	}
}

func TestBookingLimitsBody_RejectsMissingOrConflictingInput(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"missing.json": `{"limits": []}`,
		"null.json":    `{"booking_limits": null}`,
		"string.json":  `{"booking_limits": "week"}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "missing.json")

	for name, flags := range map[string]map[string]string{
		"neither":               {},
		"both":                  {"clear": "true", "json-file": path},
		"no booking_limits":     {"json-file": path},
		"null booking_limits":   {"json-file": filepath.Join(dir, "null.json")},
		"string booking_limits": {"json-file": filepath.Join(dir, "string.json")},
	} {
		cmd := bookingLimitsUpdateCommand()
		setFlags(t, cmd, flags)

		if _, err := bookingLimitsBody(cmd); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestReadableBookingLimits_SummarizesWeekdayLimits(t *testing.T) {
	data := `{"email":"o@x.com","booking_limits":[` +
		`{"period":"day","limit":null,"limits_by_weekday":[{"days":["Monday","Tuesday"],"limit":2},{"days":["Friday"],"limit":1}]},` +
		`{"period":"week","limit":10,"limits_by_weekday":[]}]}`

	var got struct {
		BookingLimits []struct {
			Period          string `json:"period"`
			LimitsByWeekday string `json:"limits_by_weekday"`
		} `json:"booking_limits"`
	}
	if err := json.Unmarshal(readableBookingLimits([]byte(data)), &got); err != nil {
		t.Fatal(err)
	}

	want := []string{"Monday, Tuesday: 2; Friday: 1", ""}
	for i, limit := range got.BookingLimits {
		if limit.LimitsByWeekday != want[i] {
			t.Errorf("%s limits_by_weekday = %q, want %q", limit.Period, limit.LimitsByWeekday, want[i])
		}
	}
}

func TestReadableBookingLimits_LeavesUnexpectedDataAlone(t *testing.T) {
	data := `{"error":"nope"}`

	if got := string(readableBookingLimits([]byte(data))); got != data {
		t.Errorf("got %s, want %s", got, data)
	}
}
