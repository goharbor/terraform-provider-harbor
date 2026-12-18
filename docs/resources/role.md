---
page_title: "harbor_role Resource - terraform-provider-harbor"
subcategory: ""
description: |-

---

# harbor_role (Resource)

This resource can only be used with Harbor version v2.16.0 and above. A system administrator account is required.


## Example Usage

```terraform
resource "harbor_role" "custom-role" {
  name        = "custom-developer"
  description = "A custom role for developers"

  permissions {
    kind      = "project-role"
    namespace = "*"

    access {
      resource = "repository"
      action   = "pull"
      effect   = "allow"
    }
  }
}
```

## Schema

### Required

- `name` (String) The name of the role.

### Optional

- `description` (String) Human-readable description of the role.
- `permissions` (Block List) Permissions for the role. (see [below for nested schema](#nested-schema-for-permissions))

### Read-Only

- `id` (String) The ID of this role.

### Nested Schema for `permissions`

Required:

- `kind` (String) The kind of the permission.
- `namespace` (String) The namespace of the permission.
- `access` (Block List) (see [below for nested schema](#nested-schema-for-permissionsaccess))

### Nested Schema for `permissions.access`

Required:

- `resource` (String) The resource of the access.
- `action` (String) The action of the access.
- `effect` (String) The effect of the access.

## Import

Import is supported using the following syntax with the `role` `id`:

```shell
terraform import harbor_role.custom-role /roles/6
```
