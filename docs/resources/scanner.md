---
page_title: "harbor_scanner Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_scanner (Resource)


## Example Usage

```terraform
resource "harbor_scanner" "main" {
  name        = "trivy-external"
  description = "Trivy scanner adapter running outside of Harbor"
  url         = "http://harbor-scanner-trivy:8080"
}
```

### Default Scanner with Authentication

```terraform
resource "harbor_scanner" "main" {
  name              = "trivy-external"
  url               = "https://harbor-scanner-trivy.example.com"
  auth              = "Bearer"
  access_credential = "my-token"
  is_default        = true
}
```

### Write-only Access Credential

```terraform
resource "harbor_scanner" "main" {
  name                         = "trivy-external"
  url                          = "https://harbor-scanner-trivy.example.com"
  auth                         = "APIKey"
  access_credential_wo         = "my-api-key"
  access_credential_wo_version = 1
}
```

~> Harbor connects to the scanner adapter when the scanner is created, so `url` has to point to a running scanner adapter that Harbor can reach. The name and the URL must be unique, and the name `Trivy` is reserved for the scanner that Harbor installs itself. That built-in scanner is immutable and can't be managed with this resource, use the `harbor_scanner` data source to read it.

### Authentication

`auth` defines how Harbor sends the `access_credential` with each request to the scanner adapter:

- `Basic`: the credential is `username:password`, Harbor sends it base64 encoded in the `Authorization: Basic` header.
- `Bearer`: the credential is a token, Harbor sends it in the `Authorization: Bearer` header.
- `APIKey`: the credential is an API key, Harbor sends it in the `X-ScannerAdapter-API-Key` header.

Harbor requires a credential when `auth` is set, and it never returns the credential. Changes of the credential made outside of Terraform / OpenTofu are therefore not detected. To keep the credential out of the state, use `access_credential_wo` as shown above.

### Default Scanner

`is_default = true` makes the scanner the system default scanner, Harbor unmarks the previous default scanner at the same time.

Harbor can't unset the default scanner, it only moves when another scanner becomes the default. To move it, set `is_default = true` on the new default scanner and remove `is_default` from the previous one: without `is_default` in the configuration, the attribute only reflects whether the scanner is the default one. `is_default = false` fails as long as the scanner is still the default one.

If no scanner is registered in Harbor yet, Harbor makes the first scanner the default one.

The default scanner can't be disabled. When it is destroyed, Harbor doesn't make another scanner the default, so move the default to another scanner first.

~> Don't combine `is_default` with `default_scanner` of `harbor_interrogation_services`, both set the system default scanner.

## Schema

### Required

- `name` (String) The name of the scanner.
- `url` (String) The base URL of the scanner adapter, e.g. `http://harbor-scanner-trivy:8080`. Must start with `http://` or `https://`, a trailing slash is ignored.

### Optional

- `access_credential` (String, Sensitive) The credential sent with each request to the scanner adapter, see `auth`. Conflicts with `access_credential_wo` and `access_credential_wo_version`.
- `access_credential_wo` (String, Write-only) Write-only alternative for `access_credential`. Must be used together with `access_credential_wo_version`.
- `access_credential_wo_version` (Number) Rotation trigger for write-only access credential updates. Must be used together with `access_credential_wo`.
- `auth` (String) The authentication used for the requests to the scanner adapter. Either `Basic`, `Bearer` or `APIKey`. Leave it empty if the scanner adapter requires no authentication. (Default: `""`)
- `description` (String) The description of the scanner. (Default: `""`)
- `disabled` (Boolean) Disables the scanner. The default scanner can't be disabled. (Default: `false`)
- `is_default` (Boolean) If the scanner is the system default scanner. If not set, the provider doesn't change it. See Default Scanner above.
- `skip_certificate_verify` (Boolean) Skips the certificate verification of the requests to the scanner adapter. (Default: `false`)
- `use_internal_addr` (Boolean) Lets the scanner adapter pull the artifacts through the internal registry address of Harbor. (Default: `false`)

### Read-Only

- `id` (String) The ID of this resource.
- `uuid` (String) The unique identifier of the scanner.

## Import

Import is supported using the following syntax with the `scanner` `uuid`:

```shell
terraform import harbor_scanner.main /scanners/0e5e0c1c-1f20-11f0-a0ab-0242ac120002
```

As Harbor doesn't return the access credential, the next apply after an import sends `access_credential` again, or updates `access_credential_wo_version` when the write-only argument is used.
