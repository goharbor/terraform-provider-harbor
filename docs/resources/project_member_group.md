---
page_title: "harbor_project_member_group Resource - terraform-provider-harbor"
subcategory: ""
description: |-

---

# harbor_project_member_group (Resource)


## Example Usage

### OIDC / internal group

```terraform
resource "harbor_project" "main" {
    name = "main"
}

resource "harbor_project_member_group" "main" {
  project_id = harbor_project.main.id
  group_name = "testing1"
  role       = "projectadmin"
  type       = "oidc"
}
```

### LDAP group

For LDAP-backed members the recommended input is the group's distinguished
name via `ldap_group_dn`. The provider will resolve the DN to an existing
Harbor usergroup, or create one on the fly, and then attach the project
member by numeric id. This avoids a known Harbor server-side failure mode in
which passing `ldap_group_dn` directly to `POST /projects/{id}/members`
creates the backing usergroup as a side effect but returns HTTP 500.

```terraform
resource "harbor_project_member_group" "ldap_users" {
  project_id    = harbor_project.main.id
  role          = "developer"
  type          = "ldap"
  ldap_group_dn = "cn=harbor_users,cn=groups,dc=example,dc=com"
}
```

Older configurations that put the DN directly into `group_name` without an
`ldap_group_dn` field keep working: the provider detects a DN shape and
transparently routes it through the same resolver. A deprecation warning is
emitted in the log; new configurations should use `ldap_group_dn`.

If the LDAP group already exists in Harbor (for example, managed by
`harbor_group`), you can also supply its short `group_name` alone. The provider
looks up the existing LDAP usergroup by name and attaches it by numeric id.
This does not create a group; use `ldap_group_dn` to resolve or create by DN.
If several usergroups of the same type share the name, the provider returns an
error instead of picking one — disambiguate with `group_id` (or `ldap_group_dn`
for LDAP groups).
When creating the group in the same configuration, reference its `group_name`
attribute to ensure Terraform creates the group before the membership.

## Schema

### Required

- `project_id` (String) The project id of the project that the entity will have access to.
- `role` (String) The permissions that the entity will be granted.
- `type` (String) The group type. Can be set to `"ldap"`, `"internal"` or `"oidc"`. Changing this forces a new resource.

#### Notes
`type` can only be `oidc` when used with harbor version v1.10.1 and above.

### Optional

- `group_id` (Number) Numeric id of an existing Harbor usergroup. When set, the
  provider skips the name/DN lookup entirely and attaches the member by id.
  Changing this forces a new resource.
- `group_name` (String) Name of the group member. A name alone identifies an
  existing Harbor usergroup of the specified type, including `ldap`.
  For `ldap` it is populated from the
  backing usergroup after create/read and tracks whatever short name Harbor
  returns; a distinguished name supplied here is accepted for back-compat.
  Changing this forces a new resource.
- `ldap_group_dn` (String) Distinguished name of the LDAP group. Preferred
  input for `type = "ldap"`. The provider resolves the DN against
  `/usergroups`, adopts an existing entry when present, and creates one when
  absent. The backing usergroup is never deleted on resource destroy, since it
  may be shared across projects. Changing this forces a new resource.

Only `role` is mutable in place: Harbor's members API `PUT` updates the role
and nothing else, so changing which usergroup a member points at destroys and
recreates the membership.

### Read-Only

- `id` (String) The ID of this resource.
- `member_id` (Number) Numeric id of the project member.

## Import

Import is supported using the following syntax with the `project` and `member`
`id`'s:

```shell
terraform import harbor_project_member_group.main /projects/10/members/200
```

After import, the first `plan` is expected to be clean: `type`, `group_name`
and `ldap_group_dn` are all derived from the backing usergroup, so no
cosmetic drift is surfaced against a well-formed configuration.
