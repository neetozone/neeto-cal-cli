package commands

import (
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
