---
page_title: "harbor_interrogation_services Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_interrogation_services (Resource)


## Example Usage

```terraform
resource "harbor_interrogation_services" "main" {
  default_scanner = "Clair"
  vulnerability_scan_policy = "Daily"
}
```

## Schema

### Required

- `vulnerability_scan_policy` (String) The frequency of the vulnerability scanning is done. This can be `Daily`, `Weekly`, `Monthly` or can be a custom cron string.

### Optional

- `default_scanner` (String) Sets the default interrogation service `"Clair"`

### Read-Only

- `id` (String) The ID of this resource.
