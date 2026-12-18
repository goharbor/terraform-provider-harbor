---
page_title: "harbor_tasks Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_tasks (Resource)


## Example Usage

```terraform
resource "harbor_tasks" "main" {
  vulnerability_scan_policy = "daily"
}
```

## Schema

### Required

- `vulnerability_scan_policy` (String) The frequency of the vulnerability scanning is done. Can be to **"hourly"**, **"daily"** or **"weekly"**

### Read-Only

- `id` (String) The ID of this resource.
