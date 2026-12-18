package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
)

func TestRoleResourceUsesPathIDAndReadsPermissions(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodPost && r.URL.Path == "/roles" {
			var body models.RoleBody
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode create: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body.Name != "dev" || len(body.Permissions) != 1 || body.Permissions[0].Kind != "project-role" {
				t.Errorf("unexpected create body: %#v", body)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Location", "/api/v2.0/roles/42")
			w.WriteHeader(http.StatusCreated)
			return
		}
		if r.URL.Path != "/roles/42" {
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"id":42,"name":"dev","description":"desc","permissions":[{"kind":"project-role","namespace":"*","access":[{"resource":"repository","action":"pull","effect":"allow"}]}]}`))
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
	d.SetId("")
	if err := resourceRolesCreate(d, apiClient); err != nil {
		t.Fatalf("create: %v", err)
	}
	if d.Id() != "/roles/42" {
		t.Fatalf("create ID = %q", d.Id())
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
	want := []string{"GET /roles/42", "POST /roles", "GET /roles/42", "PUT /roles/42", "GET /roles/42", "DELETE /roles/42"}
	if len(requests) != len(want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
	for i := range want {
		if requests[i] != want[i] {
			t.Fatalf("requests = %v, want %v", requests, want)
		}
	}
}
