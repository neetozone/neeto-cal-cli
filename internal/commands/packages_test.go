package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	product "github.com/neetozone/neeto-cal-cli"
	"github.com/neetozone/neeto-cli-commons/v2/auth"
	"github.com/neetozone/neeto-cli-commons/v2/cli"
	"github.com/neetozone/neeto-cli-commons/v2/config"
)

const (
	bookingsPackage  = `{"id":"pkg-bookings","name":"Coaching","slug":"coaching","status":"enabled","duration":null,"limit_by":"bookings","total_bookings":5,"code_expiry_in_days":30,"code_validity_applies_to":"meeting_date","fees":[]}`
	durationPackage  = `{"id":"pkg-duration","name":"Lessons","slug":"lessons","status":"enabled","duration":120,"limit_by":"duration","total_bookings":null,"code_expiry_in_days":null,"code_validity_applies_to":"booking_date","fees":[]}`
	overridePurchase = `{"id":"override","name":"Alex","email":"alex@example.com","purchase_code":"LESSONS-A","duration_remaining":90,"bookings_remaining":null,"status":"confirmed","notes":null,"package_id":"pkg-duration","duration":120,"created_at":"2026-06-01T12:00:00Z","updated_at":"2026-06-02T12:00:00Z","limit_by":"duration","code_expires_at":"2026-07-15T23:59:59.999999Z"}`
	noExpiryPurchase = `{"id":"no-expiry","name":"Sam","email":"sam@example.com","purchase_code":"LESSONS-B","duration_remaining":120,"bookings_remaining":null,"status":"confirmed","notes":null,"package_id":"pkg-duration","duration":120,"created_at":"2026-06-01T12:00:00Z","updated_at":"2026-06-01T12:00:00Z","limit_by":"duration","code_expires_at":null}`
)

func TestPackageListColumnPriorities(t *testing.T) {
	cfg, err := config.Parse(product.ConfigYAML)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		row  string
		want []string
	}{
		{"packages", bookingsPackage, []string{"id", "name", "status", "slug", "limit_by", "total_bookings", "code_expiry_in_days"}},
		{"purchases", overridePurchase, []string{"id", "name", "email", "status", "limit_by", "code_expires_at", "duration"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal([]byte(tc.row), &fields); err != nil {
				t.Fatal(err)
			}
			var prioritized []string
			for _, field := range cfg.PriorityFields {
				if _, ok := fields[field]; ok {
					prioritized = append(prioritized, field)
				}
			}
			if got := prioritized[:min(len(prioritized), 7)]; !slices.Equal(got, tc.want) {
				t.Errorf("priority fields within the table limit = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPackageCommandsPreserveV2JSON(t *testing.T) {
	cfg, err := config.Parse(product.ConfigYAML)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("NEETO_SKIP_VERSION_CHECK", "1")

	a := cli.New(*cfg)
	var out bytes.Buffer
	a.Printer.Out = &out
	if err := a.Auth.SaveStore(&auth.Store{Credentials: []auth.Credentials{{Subdomain: "example", SessionToken: "test-token"}}}); err != nil {
		t.Fatal(err)
	}
	Register(a)

	for _, tc := range []struct {
		command string
		path    string
		listKey string
		data    string
	}{
		{"packages list", "/packages", "packages", `[` + bookingsPackage + `,` + durationPackage + `]`},
		{"packages show pkg-bookings", "/packages/pkg-bookings", "", `{"package":` + bookingsPackage + `}`},
		{"packages purchases list pkg-duration", "/packages/pkg-duration/purchases", "purchases", `[` + overridePurchase + `,` + noExpiryPurchase + `]`},
		{"packages purchases show pkg-duration override", "/packages/pkg-duration/purchases/override", "", `{"purchase":` + overridePurchase + `}`},
		{"packages purchases show pkg-duration no-expiry", "/packages/pkg-duration/purchases/no-expiry", "", `{"purchase":` + noExpiryPurchase + `}`},
	} {
		t.Run(tc.command, func(t *testing.T) {
			const pagination = `"pagination":{"current_page_number":2,"total_pages":3,"total_records":5,"page_size":2}`
			body := tc.data
			want := `{"data":` + tc.data + `}`
			args := append(strings.Fields(tc.command), "--json")
			var query string
			if tc.listKey != "" {
				body = fmt.Sprintf(`{"%s":%s,%s}`, tc.listKey, tc.data, pagination)
				want = `{"data":` + tc.data + `,` + pagination + `}`
				args = append(args, "--page", "2", "--page-size", "2")
				query = "page=2&page_number=2&page_size=2"
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/external/v2"+tc.path || r.URL.RawQuery != query {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			t.Setenv(cfg.BaseURLEnvVar(), server.URL)

			out.Reset()
			a.Root().SetArgs(args)
			if err := a.Root().Execute(); err != nil {
				t.Fatal(err)
			}

			var got, expected any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output: %v\n%s", err, out.String())
			}
			if err := json.Unmarshal([]byte(want), &expected); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, expected) {
				t.Errorf("JSON output = %s\nwant %s", out.String(), want)
			}
		})
	}
}
