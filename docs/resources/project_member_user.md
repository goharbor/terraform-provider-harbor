---
page_title: "harbor_project_member_user Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_project_member_user (Resource)


## Example Usage

```terraform
resource "harbor_project" "main" {
    name = "main"
}

resource "harbor_project_member_user" "main" {
  project_id    = harbor_project.main.id
  user_name     = "testing1"
  role          = "projectadmin"
}
```

## Schema

### Required

- `project_id` (String) The project id of the project that the entity will have access to.
- `role` (String) The permissions that the entity will be granted.
- `user_name` (String) The name of the member entity.

### Read-Only

- `id` (String) The ID of this resource.
- `member_id` (Number) The member id of the member.

## Import
Import is supported using the following syntax with the `project` and `member` `id`'s:

```shell
terraform import harbor_project_member_user.main /projects/10/members/200
```
