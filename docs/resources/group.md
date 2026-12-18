---
page_title: "harbor_group Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_group (Resource)


## Example Usage

```terraform
resource "harbor_group" "storage-group" {
  group_name = "storage-group"
  group_type = 3
  ldap_group_dn = "storage-group"
}
```

## Schema

### Required

- `group_name` (String) The name of the group.
- `group_type` (Number) The numeric identifier of the group type. Valid values are `1`, `2`, or `3` :
  - `1` = `ldap`
  - `2` = `internal`
  - `3` = `oidc`

### Optional

- `ldap_group_dn` (String) The distinguished name of the group within AD/LDAP.

### Read-Only

- `id` (String) The ID of this resource.

## Import
Import is supported using the following syntax with the `group` `id`:

```shell
terraform import harbor_group.storage-group /usergroups/19
```
