---
page_title: "harbor_groups Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_groups (Data Source)


## Example Usage

```terraform
data "harbor_groups" "example" {
  group_name = "example-group"
}

output "group_ids" {
  value = [data.harbor_groups.example.*.id]
}
```

## Schema

### Optional

- `group_name` (String) The name of the group to filter by.
- `ldap_group_dn` (String) The LDAP group DN to filter by.

### Read-Only

- `groups` (List of Object) (see [below for nested schema](#nestedatt--groups))
- `id` (String) The ID of this resource.

<a id="nestedatt--groups"></a>

### Nested Schema for `groups`

A list of groups matching the previous arguments. Each `group` object provides the attributes documented below.

Read-Only:

- `group_name` (String) The name of the group.
- `group_type` (Number) The type of the group.
- `id` (Number) The ID of the group.
- `ldap_group_dn` (String) The LDAP group DN of the group.

This data source retrieves a list of Harbor groups and filters them based on the `group_name` and `ldap_group_dn` arguments. It returns a list of `group` objects, each containing the `id`, `group_name`, `group_type`, and `ldap_group_dn` attributes of a group that matches the filter criteria.
