---
page_title: "harbor_users Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_users (Data Source)


## Example Usage

```terraform
data "harbor_users" "example" {
  username = "example-user"
}

output "users_ids" {
  value = [data.harbor_users.example.users.*.id]
}
```

## Schema

### Optional

- `username` (String) The name of the user to filter by.
- `email` (String) The email of the user to filter by.

### Read-Only

- `id` (String) The ID of this resource.
- `users` (List of Object) (see [below for nested schema](#nestedatt--users))

<a id="nestedatt--users"></a>

### Nested Schema for `users`

A list of users matching the previous arguments. Each `user` object provides the attributes documented below.

Read-Only:

- `id` (String) The ID of the user.
- `username` (String) The name of the user.
- `full_name` (String) The full name of the user.
- `email` (String) The email of the user.
- `admin` (Boolean) Indicates whether the user is an admin.
- `comment` (String) A comment about the user.

This data source retrieves a list of Harbor users and filters them based on the `username` and `email` arguments. It returns a list of `user` objects, each containing the `id`, `username`, `full_name`, `email`, `admin` and `comment` attributes of a user that matches the filter criteria.
