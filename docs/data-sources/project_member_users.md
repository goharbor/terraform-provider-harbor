---
page_title: "harbor_project_member_users Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_project_member_users (Data Source)


## Example Usage

```terraform
data "harbor_project_member_users" "example" {
  project_id = "1"
}

output "project_member_user_ids" {
  value = [data.harbor_project_member_users.example.project_member_users.*.id]
}
```

## Schema

### Required

- `project_id` (String) The id of the project within harbor.

### Read-Only

- `id` (String) The ID of this resource.
- `project_member_users` (List of Object) (see [below for nested schema](#nestedatt--project_member_users))

<a id="nestedatt--project_member_users"></a>

### Nested Schema for `project_member_users`

A list of project member user matching the previous arguments. Each `project_member_user` object provides the attributes documented below.

Read-Only:

- `id` (Number) The ID of this resource.
- `project_id` (String) The id of the project that the user has access to.
- `user_name` (String) The name of the user.
- `role` (String) The permissions that the user is granted.

This data source retrieves a list of Harbor project member users and filters them based on the `project_id` argument. It returns a list of `project_member_user` objects, each containing the `id`, `project_id`, `user_name` and `role` attributes of a project member user that matches the filter criteria.
