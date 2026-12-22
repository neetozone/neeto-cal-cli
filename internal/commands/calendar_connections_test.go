package commands

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestCalendarConnectionsListParams_SendsEmails(t *testing.T) {
	cmd := &cobra.Command{Use: "list"}
	addPaginationFlags(cmd)
	cmd.Flags().String("emails", "", "")
	setFlags(t, cmd, map[string]string{"emails": "oliver@example.com, sam@example.com"})

	params := calendarConnectionsListParams(cmd)

	want := url.Values{"emails[]": {"oliver@example.com", "sam@example.com"}}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}
