package provider

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
)

func TestRoleResourceUsesPathIDAndReadsPermissions(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if r.URL.Path != "/roles/42" {
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"id":42,"name":"dev","description":"desc","permissions":[{"kind":"project","namespace":"project/1","access":[{"resource":"repository","action":"*","effect":"allow"}]}]}`))
		}
	}))
	t.Cleanup(server.Close)

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
	d := resourceRoles().TestResourceData()
	d.SetId("/roles/42")
	d.Set("name", "dev")

	if err := resourceRolesRead(d, apiClient); err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := resourceRolesUpdate(d, apiClient); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := resourceRolesDelete(d, apiClient); err != nil {
		t.Fatalf("delete: %v", err)
	}

	perms := d.Get("permissions").([]interface{})
	if len(perms) != 1 {
		t.Fatalf("permissions = %#v", perms)
	}
	want := []string{"GET /roles/42", "PUT /roles/42", "GET /roles/42", "DELETE /roles/42"}
	if len(requests) != len(want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
	for i := range want {
		if requests[i] != want[i] {
			t.Fatalf("requests = %v, want %v", requests, want)
		}
	}
}
