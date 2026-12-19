package provider

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// projectServer fakes the endpoints used to create a project, with a "library"
// project already there, as on a fresh Harbor. It records the requests it gets.
func projectServer(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()

	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/projects":
			if r.URL.Query().Get("q") == "name=library" {
				_, _ = w.Write([]byte(`[{"project_id": 1, "name": "library", "metadata": {"public": "true"}}]`))
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && r.URL.Path == "/projects":
			w.Header().Set("Location", "/api/v2.0/projects/2")
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/projects/"):
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/projects/1":
			_, _ = w.Write([]byte(`{"project_id": 1, "name": "library", "metadata": {"public": "false"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/projects/2":
			_, _ = w.Write([]byte(`{"project_id": 2, "name": "other", "metadata": {"public": "false"}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(server.Close)

	return server, &requests
}

func hasRequest(requests []string, prefix string) bool {
	for _, request := range requests {
		if strings.HasPrefix(request, prefix) {
			return true
		}
	}
	return false
}

func TestProjectCreateAdoptsExisting(t *testing.T) {
	server, requests := projectServer(t)

	d := schema.TestResourceDataRaw(t, resourceProject().Schema, map[string]interface{}{
		"name":           "library",
		"adopt_existing": true,
	})

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
	if err := resourceProjectCreate(d, apiClient); err != nil {
		t.Fatal(err)
	}

	if d.Id() != "/projects/1" {
		t.Errorf("id = %q, want the existing project /projects/1", d.Id())
	}
	if hasRequest(*requests, "POST /projects") {
		t.Errorf("the existing project must not be created again: %v", *requests)
	}
	if !hasRequest(*requests, "PUT /projects/1") {
		t.Errorf("the existing project must be updated with the configuration: %v", *requests)
	}
	if d.Get("public").(bool) {
		t.Errorf("public = true, want the configured value read back")
	}
}

func TestProjectCreateAdoptWithoutExisting(t *testing.T) {
	server, requests := projectServer(t)

	d := schema.TestResourceDataRaw(t, resourceProject().Schema, map[string]interface{}{
		"name":           "other",
		"adopt_existing": true,
	})

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
	if err := resourceProjectCreate(d, apiClient); err != nil {
		t.Fatal(err)
	}

	if d.Id() != "/projects/2" {
		t.Errorf("id = %q, want the created project /projects/2", d.Id())
	}
	if !hasRequest(*requests, "POST /projects") {
		t.Errorf("a project that does not exist must be created: %v", *requests)
	}
}

func TestProjectCreateDoesNotAdoptByDefault(t *testing.T) {
	server, requests := projectServer(t)

	d := schema.TestResourceDataRaw(t, resourceProject().Schema, map[string]interface{}{
		"name": "library",
	})

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
	if err := resourceProjectCreate(d, apiClient); err != nil {
		t.Fatal(err)
	}

	if hasRequest(*requests, "GET /projects?q=") {
		t.Errorf("no lookup is expected without adopt_existing: %v", *requests)
	}
	if !hasRequest(*requests, "POST /projects") {
		t.Errorf("the project must be created: %v", *requests)
	}
}
