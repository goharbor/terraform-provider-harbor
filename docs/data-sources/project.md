---
page_title: "harbor_project Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_project (Data Source)


## Example Usage

```terraform
data "harbor_project" "main" {
    name    = "library" 
}

output "project_id" {
    value = data.harbor_project.main.id
}
```

## Schema

### Required

- `name` (String) The name of the project.

### Read-Only

- `id` (String) The ID of this resource.
- `project_id` (Number) The id of the project within harbor.
- `public` (Boolean) If the project has public accessibility.
- `type` (String) The type of the project : Project or ProxyCache.
- `vulnerability_scanning` (Boolean) If the images is scanned for vulnerabilities when push to harbor.
- `vulnerability_scanner` (String) The name of the vulnerability scanner assigned to the project.
