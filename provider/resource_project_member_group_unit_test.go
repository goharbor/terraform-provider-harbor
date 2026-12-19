package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const (
	mgDN1 = "cn=team,cn=groups,dc=example,dc=com"
	mgDN2 = "cn=other,cn=groups,dc=example,dc=com"
)

var memberGroupDiffCases = []struct {
	name    string
	config  map[string]interface{}
	wantNil bool
	wantNew bool
}{
	{
		name:   "role change stays in place",
		config: map[string]interface{}{"project_id": "/projects/1", "type": "ldap", "role": "maintainer", "ldap_group_dn": mgDN1},
	},
	{
		name:    "ldap_group_dn swap forces replacement",
		config:  map[string]interface{}{"project_id": "/projects/1", "type": "ldap", "role": "guest", "ldap_group_dn": mgDN2},
		wantNew: true,
	},
	{
		name:    "group_name swap forces replacement",
		config:  map[string]interface{}{"project_id": "/projects/1", "type": "ldap", "role": "guest", "group_name": "other"},
		wantNew: true,
	},
	{
		// Back-compat: legacy DN-in-group_name plans clean despite ForceNew.
		name:    "legacy DN in group_name stays clean",
		config:  map[string]interface{}{"project_id": "/projects/1", "type": "ldap", "role": "guest", "group_name": mgDN1},
		wantNil: true,
	},
	{
		name:    "unchanged config stays clean",
		config:  map[string]interface{}{"project_id": "/projects/1", "type": "ldap", "role": "guest", "ldap_group_dn": mgDN1},
		wantNil: true,
	},
}

// The Harbor members API PUT only mutates the role, so every change that
// re-points the resource at a different backing usergroup must force
// replacement instead of a silent in-place update.
func TestMemberGroupIdentityChangesForceReplacement(t *testing.T) {
	state := &terraform.InstanceState{
		ID: "/projects/1/members/9",
		Attributes: map[string]string{
			"project_id": "/projects/1", "group_id": "7", "group_name": "team",
			"ldap_group_dn": mgDN1, "member_id": "9", "type": "ldap", "role": "guest",
		},
	}
	for _, tc := range memberGroupDiffCases {
		t.Run(tc.name, func(t *testing.T) {
			diff, err := resourceMembersGroup().Diff(context.Background(), state, terraform.NewResourceConfigRaw(tc.config), nil)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case tc.wantNil && diff != nil && len(diff.Attributes) > 0:
				t.Fatalf("expected clean plan, got diff %+v", diff.Attributes)
			case tc.wantNew && (diff == nil || !diff.RequiresNew()):
				t.Fatalf("expected forces replacement, got diff=%v", diff)
			case !tc.wantNew && diff != nil && diff.RequiresNew():
				t.Fatalf("expected in-place update, got forces replacement: %+v", diff.Attributes)
			}
		})
	}
}

func TestLdapGroupNameEquivalent(t *testing.T) {
	const dn = "cn=harbor_users,cn=groups,dc=example,dc=com"
	const short = "harbor_users"

	cases := []struct {
		name      string
		groupType string
		ldapDN    string
		old, new  string
		want      bool
	}{
		// The main back-compat case: state holds short name (written by the
		// new Read), config still has the DN from before the fix.
		{"ldap DN <-> short both directions (old=short)", "ldap", dn, short, dn, true},
		{"ldap DN <-> short both directions (old=DN)", "ldap", dn, dn, short, true},
		{"ldap identical DN on both sides", "ldap", dn, dn, dn, true},
		{"ldap identical short on both sides", "ldap", dn, short, short, true},

		// Real diffs must not be suppressed.
		{"ldap unrelated name", "ldap", dn, short, "someone_else", false},
		{"ldap DN vs unrelated", "ldap", dn, dn, "cn=other,dc=example,dc=com", false},

		// Non-ldap types must never be suppressed, even with matching values.
		{"internal never suppressed", "internal", "", short, short, false},
		{"oidc never suppressed even with DN", "oidc", dn, dn, short, false},

		// ldap without a DN in state: nothing to compare against.
		{"ldap without DN not suppressed", "ldap", "", short, short, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ldapGroupNameEquivalent(tc.groupType, tc.ldapDN, tc.old, tc.new); got != tc.want {
				t.Errorf("ldapGroupNameEquivalent(%q, %q, %q, %q) = %v, want %v",
					tc.groupType, tc.ldapDN, tc.old, tc.new, got, tc.want)
			}
		})
	}
}
