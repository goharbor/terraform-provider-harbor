---
page_title: "harbor_scanner Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_scanner (Data Source)


## Example Usage

```terraform
data "harbor_scanner" "main" {
  name = "Trivy"
}

output "scanner_url" {
  value = data.harbor_scanner.main.url
}
```

The access credential of the scanner is not exposed.

## Schema

### Required

- `name` (String) The name of the scanner, it is case sensitive.

### Read-Only

- `auth` (String) The authentication used for the requests to the scanner adapter: `Basic`, `Bearer`, `APIKey` or empty.
- `description` (String) The description of the scanner.
- `disabled` (Boolean) If the scanner is disabled.
- `id` (String) The ID of this resource.
- `is_default` (Boolean) If the scanner is the system default scanner.
- `skip_certificate_verify` (Boolean) If the certificate verification of the requests to the scanner adapter is skipped.
- `url` (String) The base URL of the scanner adapter.
- `use_internal_addr` (Boolean) If the scanner adapter pulls the artifacts through the internal registry address of Harbor.
- `uuid` (String) The unique identifier of the scanner.
