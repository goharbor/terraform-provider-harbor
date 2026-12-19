package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func groupDiff(t *testing.T, state map[string]string, config map[string]interface{}) *terraform.InstanceDiff {
	t.Helper()
	s := &terraform.InstanceState{ID: "/usergroups/7", Attributes: state}
	diff, err := resourceGroup().Diff(context.Background(), s, terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}
	return diff
}

// Harbor can only rename a user group, so a new group_type or ldap_group_dn
// has to replace the group instead of being planned as an in-place update.
func TestGroupTypeAndLdapDnChangesReplaceTheGroup(t *testing.T) {
	state := map[string]string{
		"id":            "/usergroups/7",
		"group_name":    "devs",
		"group_type":    "1",
		"ldap_group_dn": "cn=devs,dc=example,dc=com",
	}

	cases := map[string]map[string]interface{}{
		"group_type": {
			"group_name":    "devs",
			"group_type":    3,
			"ldap_group_dn": "cn=devs,dc=example,dc=com",
		},
		"ldap_group_dn": {
			"group_name":    "devs",
			"group_type":    1,
			"ldap_group_dn": "cn=ops,dc=example,dc=com",
		},
	}

	for name, config := range cases {
		t.Run(name, func(t *testing.T) {
			diff := groupDiff(t, state, config)
			if diff == nil || !diff.RequiresNew() {
				t.Fatalf("expected a change of %s to replace the group, got %#v", name, diff)
			}
		})
	}
}

// Harbor stores LDAP DNs in lower case, so a DN written in another case in
// the configuration must not cause a diff.
func TestGroupLdapDnCaseDoesNotCauseADiff(t *testing.T) {
	state := map[string]string{
		"id":            "/usergroups/7",
		"group_name":    "devs",
		"group_type":    "1",
		"ldap_group_dn": "cn=devs,dc=example,dc=com",
	}
	config := map[string]interface{}{
		"group_name":    "devs",
		"group_type":    1,
		"ldap_group_dn": "CN=devs,DC=example,DC=com",
	}

	if diff := groupDiff(t, state, config); diff != nil && !diff.Empty() {
		t.Fatalf("expected no diff, got %#v", diff)
	}
}

func TestGroupReadSetsLdapGroupDn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":7,"group_name":"devs","group_type":1,"ldap_group_dn":"cn=devs,dc=example,dc=com"}`))
	}))
	t.Cleanup(server.Close)

	apiClient := client.NewClient(server.URL, "admin", "Harbor12345", "", "", true, "", nil)
	d := resourceGroup().TestResourceData()
	d.SetId("/usergroups/7")

	if err := resourceGroupRead(d, apiClient); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if got := d.Get("ldap_group_dn").(string); got != "cn=devs,dc=example,dc=com" {
		t.Fatalf("expected ldap_group_dn to be read back from Harbor, got %q", got)
	}
}
