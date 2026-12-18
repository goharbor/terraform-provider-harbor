---
page_title: "harbor_registry Data Source - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_registry (Data Source)


## Example Usage

```terraform
data "harbor_registry" "main" {
  name          = "test_docker_harbor"
}

output "harbor_registry_id" {
  value   = data.harbor_registry.main.id
}
```

## Schema

### Required

- `name` (String) The name of the register.

### Read-Only

- `description` (String) The description of the external container register.
- `id` (String) The ID of this resource.
- `insecure` (Boolean) If the certificate of the external container register can be verified.
- `registry_id` (Number) The ID of the register within harbor.
- `status` (String) The health status of the external container register
- `type` (String) The type of the provider type.
- `url` (String) The URL endpoint for the external container register
- `ca_certificate` (String) The PEM-encoded CA certificate trusting the registry
