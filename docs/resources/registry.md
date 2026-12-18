---
page_title: "harbor_registry Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_registry (Resource)


## Example Usage

```terraform
resource "harbor_registry" "main" {
  provider_name  = "docker-hub"
  name           = "test_docker_harbor"
  endpoint_url   = "https://hub.docker.com"
}
```

### Write-only Access Secret

```terraform
resource "harbor_registry" "main" {
  provider_name            = "docker-hub"
  name                     = "test_docker_harbor"
  endpoint_url             = "https://hub.docker.com"
  access_id                = "dockerhub-user"
  access_secret_wo         = "dockerhub-token"
  access_secret_wo_version = 1
}
```

### Write-only Access Secret from an Ephemeral Variable

```terraform
variable "registry_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "harbor_registry" "main" {
  provider_name            = "github"
  name                     = "ghcr"
  endpoint_url             = "https://ghcr.io"
  access_id                = "github-user"
  access_secret_wo         = var.registry_token
  access_secret_wo_version = 1
}
```

Write-only arguments require Terraform 1.11 or later and are never stored in the state. To rotate the secret, change `access_secret_wo` and increment `access_secret_wo_version`.

## Schema

### Required

- `endpoint_url` (String) The URL endpoint for the external container register i.e. `"https://hub.docker.com"`
- `name` (String) The name of the register.
- `provider_name` (String) The name of the provider.

##### `provider_name` Options

- `alibaba`
- `artifact-hub`
- `aws`
- `azure`
- `docker-hub`
- `docker-registry`
- `gitlab`
- `github`
- `google`
- `harbor`
- `huawei`
- `jfrog`
- `quay`

### Optional

- `access_id` (String) The username / access ID for the external container register.
- `access_secret` (String, Sensitive) The password / access key / token for the external container register. Conflicts with `access_secret_wo` and `access_secret_wo_version`.
- `access_secret_wo` (String, Sensitive, Write-only) Write-only alternative for `access_secret`. Must be used together with `access_secret_wo_version`.
- `access_secret_wo_version` (Number) Rotation trigger for write-only access secret updates. Must be used together with `access_secret_wo`.
- `description` (String) The description of the external container register.
- `insecure` (Boolean) Verifies the certificate of the external container register. (Default: `false`)
- `ca_certificate` (String) PEM-encoded CA certificate trusting the registry custom-signed certificate.
(ignored in <2.15.0)

### Read-Only

- `id` (String) The ID of this resource.
- `registry_id` (Number)
- `status` (String)

## Import

Import is supported using the following syntax with the `registry` `id`:

```shell
terraform import harbor_registry.main /registries/7
```
