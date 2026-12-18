---
page_title: "harbor_label Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_label (Resource)


## Example Usage

### Global

```terraform
resource "harbor_label" "main" {
  name      = "accTest"
  color     = "#FF0000"
  description   = "Description to for acceptance test"
}
```

### Project

```terraform
resource "harbor_project" "main" {
  name = "acctest"
}

resource "harbor_label" "main" {
  name      = "accTest"
  color     = "#FFFFFF"
  description = "Description for acceptance test"
  project_id  = harbor_project.main.id
}
```

## Schema

### Required

- `name` (String) The of name of the label within harbor.

### Optional

- `color` (String) The color of the label within harbor (Default: #FFFFF)
- `description` (String) The Description of the label within harbor
- `project_id` (String) The id of the project with harbor.

### Read-Only

- `id` (String) The ID of this resource.
- `scope` (String)

## Import
Import is supported using the following syntax with the `label` `id`:

```shell
terraform import harbor_label.main /labels/1
```
