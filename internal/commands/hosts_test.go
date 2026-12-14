package commands

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestHostsListParams_SendsSearchAndEmails(t *testing.T) {
	cmd := &cobra.Command{Use: "list"}
	addPaginationFlags(cmd)
	cmd.Flags().String("search", "", "")
	cmd.Flags().String("emails", "", "")
	setFlags(t, cmd, map[string]string{"search": "oliver", "emails": "oliver@example.com, sam@example.com"})

	params := hostsListParams(cmd)

	want := url.Values{"search": {"oliver"}, "emails[]": {"oliver@example.com", "sam@example.com"}}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}
