package internetdata

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/internetdata/sdk-go/v3"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// row runs a table's transforms over one answer, as Steampipe does.
func row(t *testing.T, table *plugin.Table, answer any) map[string]any {
	t.Helper()
	values := map[string]any{}
	for _, column := range table.Columns {
		value, err := column.Transform.Execute(context.Background(), &transform.TransformData{
			HydrateItem:    answer,
			HydrateResults: map[string]any{},
			ColumnName:     column.Name,
		})
		if err != nil {
			t.Fatalf("%s.%s: %v", table.Name, column.Name, err)
		}
		values[column.Name] = plain(value)
	}
	return values
}

// plain follows a pointer to its value, and reads a nil one as nil, as Steampipe does when it builds the row.
func plain(value any) any {
	v := reflect.ValueOf(value)
	for v.IsValid() && v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if !v.IsValid() {
		return nil
	}
	return v.Interface()
}

func decoded[T any](t *testing.T, body string) *T {
	t.Helper()
	var answer T
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatal(err)
	}
	return &answer
}

func TestEveryColumnReadsAFieldTheAnswerHas(t *testing.T) {
	answers := map[string]reflect.Type{
		"internetdata_ip":     reflect.TypeFor[sdk.Result](),
		"internetdata_asn":    reflect.TypeFor[sdk.AsnLookupResponse](),
		"internetdata_domain": reflect.TypeFor[sdk.DomainLookupResponse](),
	}
	for name, table := range Plugin(context.Background()).TableMap {
		for _, column := range table.Columns {
			if !strings.HasSuffix(column.Description, ".") {
				t.Errorf("%s.%s's description doesn't end with a period", name, column.Name)
			}
			for _, call := range column.Transform.Transforms {
				fields, ok := call.Param.([]string)
				if !ok {
					continue
				}
				for _, path := range fields {
					if !hasField(answers[name], path) {
						t.Errorf("%s.%s reads %s, which the answer doesn't have", name, column.Name, path)
					}
				}
			}
		}
	}
}

func hasField(answer reflect.Type, path string) bool {
	for name := range strings.SplitSeq(path, ".") {
		for answer.Kind() == reflect.Pointer {
			answer = answer.Elem()
		}
		field, ok := answer.FieldByName(name)
		if !ok {
			return false
		}
		answer = field.Type
	}
	return true
}

func TestAFieldThePlanLeavesOutIsNullAndAFalseFlagIsFalse(t *testing.T) {
	answer := decoded[sdk.Result](t, `{"ip":"8.8.8.8","is_tor":false,"is_anycast":true,"hostname":"",
		"location":{"country":"US"},"tor":{},"relay":{},"asn":{"asn":15169,"name":"Google LLC"}}`)
	got := row(t, tableIP(), answer)
	want := map[string]any{
		"country": "US", "city": nil, "latitude": nil, "hostname": nil, "company_name": nil,
		"is_tor": false, "is_anycast": true, "is_vpn": nil, "tor": nil, "vpn": nil, "asn_name": "Google LLC",
		"title": "8.8.8.8",
	}
	for name, value := range want {
		if !reflect.DeepEqual(got[name], value) {
			t.Errorf("%s = %#v, want %#v", name, got[name], value)
		}
	}
}

func TestAPaidAnswerFillsItsColumns(t *testing.T) {
	answer := decoded[sdk.Result](t, `{"ip":"1.2.3.4","is_vpn":true,"vpn":{"provider":"mullvad","confidence":"high"},
		"location":{"country":"US","city":"Chicago","latitude":37.751,"longitude":-97.822},"tor":{},"relay":{},
		"asn":{"asn":0},"company":{"name":"Example","domain":"example.com"}}`)
	got := row(t, tableIP(), answer)
	want := map[string]any{
		"city": "Chicago", "latitude": 37.751, "longitude": -97.822, "is_vpn": true, "asn": nil,
		"company_name": "Example", "vpn": map[string]any{"provider": "mullvad", "confidence": "high"},
	}
	for name, value := range want {
		if !reflect.DeepEqual(got[name], value) {
			t.Errorf("%s = %#v, want %#v", name, got[name], value)
		}
	}
}

func TestAnASNsTitleNamesIt(t *testing.T) {
	for body, title := range map[string]string{
		`{"asn":13335,"name":"Cloudflare, Inc."}`: "AS13335 Cloudflare, Inc.",
		`{"asn":64512,"name":""}`:                 "AS64512",
	} {
		got := row(t, tableASN(), decoded[sdk.AsnLookupResponse](t, body))
		if got["title"] != title {
			t.Errorf("title = %v, want %s", got["title"], title)
		}
	}
}

func TestEachRequestNamesThePluginFirstAndCarriesTheKey(t *testing.T) {
	var agent, authorization string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent, authorization = r.Header.Get("User-Agent"), r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"asn":13335,"name":"Cloudflare, Inc.","country":"US","registry":"arin",
			"allocated":"2010-07-14","domain":"cloudflare.com"}`))
	}))
	defer api.Close()
	c, err := newClient("key-1", sdk.WithBaseURL(api.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.LookupASN(context.Background(), 13335); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(agent, "internetdata-steampipe/"+version+" internetdata-go/") {
		t.Errorf("User-Agent = %q", agent)
	}
	if !strings.Contains(authorization, "key-1") {
		t.Errorf("the key was not sent")
	}
}

func TestAnInetIsReadAsItsOneAddress(t *testing.T) {
	for inet, want := range map[string]string{
		"8.8.8.8/32":               "8.8.8.8",
		"8.8.8.8":                  "8.8.8.8",
		"2001:4860:4860::8888/128": "2001:4860:4860::8888",
		"8.8.8.8/128":              "::ffff:8.8.8.8",
	} {
		if got, err := oneAddress(inet); err != nil || got != want {
			t.Errorf("oneAddress(%q) = %q, %v, want %q", inet, got, err, want)
		}
	}
	for _, inet := range []string{"8.8.8.0/24", "2001:db8::/32", "", "8.8.8.8/x"} {
		if got, err := oneAddress(inet); err == nil {
			t.Errorf("oneAddress(%q) = %q, want an error", inet, got)
		}
	}
}

func TestNoKnownLocationOrRankIsNullNotZero(t *testing.T) {
	ip := row(t, tableIP(), decoded[sdk.Result](t, `{"ip":"10.0.0.1","is_bogon":true,
		"location":{"latitude":0,"longitude":0,"accuracy_radius":0},"tor":{},"relay":{},"asn":{"asn":0}}`))
	for _, name := range []string{"latitude", "longitude", "accuracy_radius"} {
		if ip[name] != nil {
			t.Errorf("%s = %v, want null", name, ip[name])
		}
	}
	equator := row(t, tableIP(), decoded[sdk.Result](t, `{"ip":"1.2.3.4","location":{"latitude":0,"longitude":32.5,
		"accuracy_radius":20},"tor":{},"relay":{},"asn":{"asn":0}}`))
	if equator["latitude"] != 0.0 {
		t.Errorf("a latitude on the equator = %v, want 0", equator["latitude"])
	}
	if asn := row(t, tableASN(), decoded[sdk.AsnLookupResponse](t, `{"asn":64512,"rank":0,"num_peers":0}`)); asn["rank"] != nil || asn["num_peers"] != 0 {
		t.Errorf("rank = %v, num_peers = %v, want null and 0", asn["rank"], asn["num_peers"])
	}
}
