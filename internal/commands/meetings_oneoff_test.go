package commands

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestOneOffLinkCreateBody_SendsNotes(t *testing.T) {
	cmd := &cobra.Command{Use: "create"}
	addOneOffLinkCreateFlags(cmd)
	setFlags(t, cmd, map[string]string{"notes": "VIP client"})

	want := map[string]any{"notes": "VIP client"}
	if body := oneOffLinkCreateBody(cmd); !reflect.DeepEqual(body, want) {
		t.Errorf("body = %#v, want %#v", body, want)
	}
}

func TestOneOffLinkCreateBody_OmitsUnsetNotes(t *testing.T) {
	cmd := &cobra.Command{Use: "create"}
	addOneOffLinkCreateFlags(cmd)

	if body := oneOffLinkCreateBody(cmd); len(body) != 0 {
		t.Errorf("body = %#v, want empty", body)
	}
}
