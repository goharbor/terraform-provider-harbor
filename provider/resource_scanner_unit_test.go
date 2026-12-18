package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const testScannerID = "/scanners/5ee1e8b4-1f1f-11f0-a0ab-0242ac120002"

// testScannerJSON is a scanner registration as Harbor returns it, without the access credential.
func testScannerJSON(isDefault bool) string {
	return fmt.Sprintf(`{"uuid":"5ee1e8b4-1f1f-11f0-a0ab-0242ac120002","name":"external","description":"external scanner","url":"http://scanner:8080","auth":"APIKey","access_credential":"","skip_certVerify":true,"use_internal_addr":true,"disabled":false,"is_default":%t}`, isDefault)
}

// testScannerState is the state of a scanner registration, with the given attributes overridden.
func testScannerState(attributes map[string]string) *terraform.InstanceState {
	state := &terraform.InstanceState{
		ID: testScannerID,
		Attributes: map[string]string{
			"id":                      testScannerID,
			"uuid":                    "5ee1e8b4-1f1f-11f0-a0ab-0242ac120002",
			"name":                    "external",
			"description":             "",
			"url":                     "http://scanner:8080",
			"auth":                    "",
			"skip_certificate_verify": "false",
			"use_internal_addr":       "false",
			"disabled":                "false",
			"is_default":              "false",
		},
	}
	for k, v := range attributes {
		state.Attributes[k] = v
	}
	return state
}

// scannerAPI is a fake Harbor that serves the given scanner registration and records the requests it receives.
func scannerAPI(t *testing.T, scanner string) (*client.Client, func() []string) {
	t.Helper()

	var mu sync.Mutex
	var requests []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == testScannerID:
			_, _ = w.Write([]byte(scanner))
		case (r.Method == http.MethodPut || r.Method == http.MethodPatch) && r.URL.Path == testScannerID:
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"NOT_FOUND","message":"scanner not found"}]}`))
		}
	}))
	t.Cleanup(server.Close)

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)

	return apiClient, func() []string {
		mu.Lock()
		defer mu.Unlock()

		return append([]string(nil), requests...)
	}
}

func TestScannerReadRemovesTheResourceWhenTheScannerIsGone(t *testing.T) {
	apiClient, _ := scannerAPI(t, testScannerJSON(false))
	d := resourceScanner().TestResourceData()
	d.SetId("/scanners/0e5e0c1c-1f20-11f0-a0ab-0242ac120002")

	if err := resourceScannerRead(d, apiClient); err != nil {
		t.Fatalf("expected no error for a scanner deleted outside Terraform, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("expected the resource to be removed from state, got id %q", d.Id())
	}
}

func TestScannerReadReportsOtherErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
	d := resourceScanner().TestResourceData()
	d.SetId(testScannerID)

	if err := resourceScannerRead(d, apiClient); err == nil {
		t.Fatal("expected the server error to be reported")
	}
	if d.Id() != testScannerID {
		t.Fatalf("expected the id to be kept, got %q", d.Id())
	}
}

func TestScannerReadSetsTheAttributesAndKeepsTheAccessCredential(t *testing.T) {
	apiClient, _ := scannerAPI(t, testScannerJSON(true))
	d := schema.TestResourceDataRaw(t, resourceScanner().Schema, map[string]interface{}{
		"name":              "external",
		"url":               "http://scanner:8080",
		"auth":              "APIKey",
		"access_credential": "api-key",
	})
	d.SetId(testScannerID)

	if err := resourceScannerRead(d, apiClient); err != nil {
		t.Fatalf("read failed: %v", err)
	}

	want := map[string]interface{}{
		"uuid":                    "5ee1e8b4-1f1f-11f0-a0ab-0242ac120002",
		"name":                    "external",
		"description":             "external scanner",
		"url":                     "http://scanner:8080",
		"auth":                    "APIKey",
		"access_credential":       "api-key",
		"skip_certificate_verify": true,
		"use_internal_addr":       true,
		"disabled":                false,
		"is_default":              true,
	}
	for k, v := range want {
		if got := d.Get(k); got != v {
			t.Errorf("%s = %v, want %v", k, got, v)
		}
	}
}

func TestGetScannerBodyAccessCredential(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceScanner().Schema, map[string]interface{}{
		"name":              "external",
		"url":               "http://scanner:8080",
		"auth":              "Bearer",
		"access_credential": "token",
	})

	body, err := getScannerBodyWithWriteOnly(d, testEmptyWriteOnlyString)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if body.AccessCredential != "token" {
		t.Fatalf("unexpected access credential: got %q", body.AccessCredential)
	}

	// Harbor replaces every field of a scanner on update, so empty and false values are sent as well.
	out, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"description":""`, `"skip_certVerify":false`, `"use_internal_addr":false`, `"disabled":false`} {
		if !strings.Contains(string(out), field) {
			t.Errorf("%s missing from request body: %s", field, out)
		}
	}
}

func TestGetScannerBodyAccessCredentialWriteOnly(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceScanner().Schema, map[string]interface{}{
		"name":                         "external",
		"url":                          "http://scanner:8080",
		"auth":                         "Bearer",
		"access_credential_wo":         "write-only-token",
		"access_credential_wo_version": 1,
	})

	body, err := getScannerBodyWithWriteOnly(d, func(d *schema.ResourceData, key string) (string, error) {
		return "write-only-token", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if body.AccessCredential != "write-only-token" {
		t.Fatalf("unexpected access credential: got %q", body.AccessCredential)
	}
}

func TestScannerURLDiff(t *testing.T) {
	cases := []struct {
		name     string
		state    string
		config   string
		wantDiff bool
	}{
		{"same url", "http://scanner:8080", "http://scanner:8080", false},
		{"trailing slash", "http://scanner:8080", "http://scanner:8080/", false},
		{"other url", "http://scanner:8080", "http://other-scanner:8080", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := testScannerState(map[string]string{"url": tc.state})
			cfg := terraform.NewResourceConfigRaw(map[string]interface{}{
				"name": "external",
				"url":  tc.config,
			})
			diff, err := resourceScanner().SimpleDiff(context.Background(), state, cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := false
			if diff != nil {
				_, got = diff.Attributes["url"]
			}
			if got != tc.wantDiff {
				t.Errorf("url %q -> %q: diff = %v, want %v", tc.state, tc.config, got, tc.wantDiff)
			}
		})
	}
}

func TestScannerDiffRejectsADisabledDefaultScanner(t *testing.T) {
	cases := []struct {
		name      string
		isDefault string
		config    map[string]interface{}
		wantErr   bool
	}{
		{"disabled scanner marked as default", "false", map[string]interface{}{"is_default": true, "disabled": true}, true},
		{"default scanner disabled", "true", map[string]interface{}{"disabled": true}, true},
		{"disabled scanner", "false", map[string]interface{}{"disabled": true}, false},
		{"default scanner", "true", map[string]interface{}{"is_default": true}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := map[string]interface{}{
				"name": "external",
				"url":  "http://scanner:8080",
			}
			for k, v := range tc.config {
				raw[k] = v
			}
			state := testScannerState(map[string]string{"is_default": tc.isDefault})

			_, err := resourceScanner().SimpleDiff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func applyScannerDefault(t *testing.T, apiClient *client.Client, stateDefault string, configDefault bool) error {
	t.Helper()

	state := testScannerState(map[string]string{"is_default": stateDefault})
	cfg := terraform.NewResourceConfigRaw(map[string]interface{}{
		"name":       "external",
		"url":        "http://scanner:8080",
		"is_default": configDefault,
	})
	diff, err := resourceScanner().SimpleDiff(context.Background(), state, cfg, apiClient)
	if err != nil {
		t.Fatal(err)
	}

	_, diags := resourceScanner().Apply(context.Background(), state, diff, apiClient)
	if diags.HasError() {
		return fmt.Errorf("%v", diags)
	}
	return nil
}

func TestScannerUpdateMarksTheScannerAsDefault(t *testing.T) {
	apiClient, requests := scannerAPI(t, testScannerJSON(true))

	if err := applyScannerDefault(t, apiClient, "false", true); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	// Only is_default changed, so the registration itself is not updated.
	want := []string{"PATCH " + testScannerID, "GET " + testScannerID}
	if got := requests(); !reflect.DeepEqual(got, want) {
		t.Fatalf("requests = %v, want %v", got, want)
	}
}

func TestScannerUpdateReportsThatTheDefaultCanNotBeUnset(t *testing.T) {
	apiClient, requests := scannerAPI(t, testScannerJSON(true))

	err := applyScannerDefault(t, apiClient, "true", false)
	if err == nil || !strings.Contains(err.Error(), "still the default scanner") {
		t.Fatalf("expected the default scanner to be reported, got %v", err)
	}

	want := []string{"GET " + testScannerID}
	if got := requests(); !reflect.DeepEqual(got, want) {
		t.Fatalf("requests = %v, want %v", got, want)
	}
}

func TestScannerUpdateAcceptsADefaultMovedToAnotherScanner(t *testing.T) {
	apiClient, _ := scannerAPI(t, testScannerJSON(false))

	if err := applyScannerDefault(t, apiClient, "true", false); err != nil {
		t.Fatalf("expected no error once another scanner is the default, got %v", err)
	}
}
