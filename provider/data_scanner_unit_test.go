package provider

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// scannersAPI is a fake Harbor that lists the scanner registrations of the given pages.
func scannersAPI(t *testing.T, pages ...string) *client.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet || r.URL.Path != models.PathScanners {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil || page < 1 || page > len(pages) {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = w.Write([]byte(pages[page-1]))
	}))
	t.Cleanup(server.Close)

	return client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
}

func TestDataScannerReadFindsTheScannerOnALaterPage(t *testing.T) {
	apiClient := scannersAPI(t,
		`[{"uuid":"902f488c-f410-11f1-b448-82cd68226e60","name":"Trivy","url":"http://trivy:8080","is_default":true}]`,
		`[`+testScannerJSON(false)+`]`,
	)
	d := schema.TestResourceDataRaw(t, dataScanner().Schema, map[string]interface{}{
		"name": "external",
	})

	if err := dataScannerRead(d, apiClient); err != nil {
		t.Fatalf("read failed: %v", err)
	}

	if d.Id() != testScannerID {
		t.Fatalf("expected id %q, got %q", testScannerID, d.Id())
	}
	want := map[string]interface{}{
		"uuid":                    "5ee1e8b4-1f1f-11f0-a0ab-0242ac120002",
		"name":                    "external",
		"description":             "external scanner",
		"url":                     "http://scanner:8080",
		"auth":                    "APIKey",
		"skip_certificate_verify": true,
		"use_internal_addr":       true,
		"disabled":                false,
		"is_default":              false,
	}
	for k, v := range want {
		if got := d.Get(k); got != v {
			t.Errorf("%s = %v, want %v", k, got, v)
		}
	}
}

func TestDataScannerReadReportsAMissingScanner(t *testing.T) {
	apiClient := scannersAPI(t,
		`[{"uuid":"902f488c-f410-11f1-b448-82cd68226e60","name":"Trivy","url":"http://trivy:8080","is_default":true}]`,
	)
	d := schema.TestResourceDataRaw(t, dataScanner().Schema, map[string]interface{}{
		"name": "trivy",
	})

	err := dataScannerRead(d, apiClient)
	if err == nil || !strings.Contains(err.Error(), "unable to find the scanner named: trivy") {
		t.Fatalf("expected the missing scanner to be reported, got %v", err)
	}
}
