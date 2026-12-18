---
page_title: "harbor_projects Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_projects (Data Source)


## Example Usage

```terraform
data "harbor_projects" "proxycache" {
    type = "ProxyCache"
}

output "proxy_cache_projects" {
    value = data.harbor_projects.proxycache
}
```

## Schema

### Optional

- `name` (String) The name of the project.
- `public` (Boolean) If the project has public accessibility.
- `type` (String) The type of the project : Project or ProxyCache.
- `vulnerability_scanning` (Boolean) If the images will be scanned for vulnerabilities when push to harbor.

### Read-Only

- `id` (String) The ID of this resource.
- `projects` (List of Object) (see [below for nested schema](#nestedatt--projects))

<a id="nestedatt--projects"></a>

### Nested Schema for `projects`

Read-Only:

- `name` (String)
- `project_id` (Number)
- `public` (Boolean)
- `type` (String)
- `vulnerability_scanning` (Boolean)
