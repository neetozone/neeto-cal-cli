package commands

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func newIntroPagesUpdateTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "update"}
	addIntroPageFlags(cmd)
	cmd.Flags().String("profession", "", "")
	cmd.Flags().Bool("disabled", false, "")
	return cmd
}

func TestIntroPagesListParams_SendsSearch(t *testing.T) {
	cmd := &cobra.Command{Use: "list"}
	addPaginationFlags(cmd)
	cmd.Flags().String("search", "", "")
	setFlags(t, cmd, map[string]string{"search": "coach"})

	if params := introPagesListParams(cmd); !reflect.DeepEqual(params, url.Values{"search": {"coach"}}) {
		t.Errorf("params = %v", params)
	}
}

func TestIntroPageBody_WrapsOnlyTheFlagsTheCallerSet(t *testing.T) {
	cmd := newIntroPagesUpdateTestCmd()
	setFlags(t, cmd, map[string]string{"title": "Calm Minds", "disabled": "false"})

	body, err := introPageBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"intro_page": map[string]any{"title": "Calm Minds", "disabled": false}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageBody_ReadsSelectionsAsIDsOrJSON(t *testing.T) {
	cmd := newIntroPagesUpdateTestCmd()
	setFlags(t, cmd, map[string]string{
		"scheduling-links": "abc123, def456",
		"packages":         `[{"id":"pkg-1","badge":"Best value","card_description":"Five sessions"}]`,
	})

	body, err := introPageBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"intro_page": map[string]any{
		"scheduling_links": []map[string]any{{"sid": "abc123"}, {"sid": "def456"}},
		"packages":         []map[string]any{{"id": "pkg-1", "badge": "Best value", "card_description": "Five sessions"}},
	}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageBody_EmptySelectionClearsTheList(t *testing.T) {
	cmd := newIntroPagesUpdateTestCmd()
	setFlags(t, cmd, map[string]string{"packages": ""})

	body, err := introPageBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"intro_page": map[string]any{"packages": []map[string]any{}}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageBody_RejectsBrokenSelectionJSON(t *testing.T) {
	cmd := newIntroPagesUpdateTestCmd()
	setFlags(t, cmd, map[string]string{"packages": `[{"id":`})

	if _, err := introPageBody(cmd); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}

func TestIntroPageBody_FlagsOverrideTheJSONFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.json")
	if err := os.WriteFile(path, []byte(`{"title":"From file","slug":"from-file"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := newIntroPagesUpdateTestCmd()
	setFlags(t, cmd, map[string]string{"json-file": path, "title": "From flag"})

	body, err := introPageBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"intro_page": map[string]any{"title": "From flag", "slug": "from-file"}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageSeoBody_SendsKeywordsAndCrawl(t *testing.T) {
	cmd := &cobra.Command{Use: "update-seo"}
	for _, flag := range []string{"title", "title-suffix", "description", "keywords", "json-file"} {
		cmd.Flags().String(flag, "", "")
	}
	cmd.Flags().Bool("allow-search-engine-crawl", true, "")
	setFlags(t, cmd, map[string]string{"title": "", "keywords": "therapy, calm", "allow-search-engine-crawl": "false"})

	body, err := introPageSeoBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"seo": map[string]any{
		"title": "", "keywords": []string{"therapy", "calm"}, "allow_search_engine_crawl": false,
	}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageAccessControlBody_LeavesInvitationEmailToTheServerDefault(t *testing.T) {
	cmd := &cobra.Command{Use: "update-access-control"}
	for _, flag := range []string{"auth", "password", "allowed-keywords", "invite-emails",
		"json-file"} {
		cmd.Flags().String(flag, "", "")
	}
	cmd.Flags().Bool("send-invitation-email", true, "")
	setFlags(t, cmd, map[string]string{"auth": "invited", "invite-emails": "ana@example.com, li@example.com"})

	body, err := introPageAccessControlBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"access_control": map[string]any{
		"auth": "invited", "invite_emails": []string{"ana@example.com", "li@example.com"},
	}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageSectionUpdateBody_SendsPropertiesAndVisibility(t *testing.T) {
	cmd := &cobra.Command{Use: "update"}
	cmd.Flags().String("properties", "", "")
	cmd.Flags().String("json-file", "", "")
	cmd.Flags().Bool("enabled", true, "")
	setFlags(t, cmd, map[string]string{"properties": `{"title":"Feel better"}`, "enabled": "false"})

	body, err := introPageSectionUpdateBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"section": map[string]any{
		"properties": map[string]any{"title": "Feel better"}, "enabled": false,
	}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageSectionUpdateBody_PutsTheJSONFileUnderProperties(t *testing.T) {
	path := filepath.Join(t.TempDir(), "section.json")
	if err := os.WriteFile(path, []byte(`{"title":"Feel better"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{Use: "update"}
	cmd.Flags().String("properties", "", "")
	cmd.Flags().String("json-file", "", "")
	cmd.Flags().Bool("enabled", true, "")
	setFlags(t, cmd, map[string]string{"json-file": path})

	body, err := introPageSectionUpdateBody(cmd)
	if err != nil {
		t.Fatalf("build body: %v", err)
	}

	want := map[string]any{"section": map[string]any{"properties": map[string]any{"title": "Feel better"}}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestIntroPageSectionPath_EscapesIDs(t *testing.T) {
	if got := introPageSectionPath("page 1", "sec/2"); got != "/intro-pages/page%201/sections/sec%2F2" {
		t.Errorf("path = %q", got)
	}
}
