---
page_title: "harbor_project Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_project (Resource)


## Example Usage

### Hosted

```terraform
resource "harbor_project" "main" {
  name                        = "main"
  public                      = false               # (Optional) Default value is false
  vulnerability_scanning      = true                # (Optional) Default value is true. Automatically scan images on push
  vulnerability_scanner       = "Trivy"             # (Optional) Override the global default scanner for this project
  enable_content_trust        = true                # (Optional) Default value is false. Deny unsigned images from being pulled (notary)
  enable_content_trust_cosign = false               # (Optional) Default value is false. Deny unsigned images from being pulled (cosign)
  auto_sbom_generation        = true                # (Optional) Default value is false. Automatically generate SBOMs for images
}
```

### Existing project

Harbor creates the `library` project at installation. With `adopt_existing`, Terraform takes it over at the first apply, without an `import` block.

```terraform
resource "harbor_project" "library" {
  name           = "library"
  public         = false
  adopt_existing = true
}
```

### Proxy

```terraform
resource "harbor_project" "main" {
  name        = "acctest"
  registry_id = harbor_registry.docker.registry_id
}

resource "harbor_registry" "docker" {
  provider_name = "docker-hub"
  name          = "test"
  endpoint_url  = "https://hub.docker.com"
}
```

### Proxy with Repository Filtering

Requires Harbor `v2.16.0` or above. These examples reference the `harbor_registry.docker` resource in the Proxy example above. Patterns match repository names; only matching repositories will be proxied.

#### Glob-style matching (`doublestar`)

Allow repositories under `library/`, including nested paths, using `**`:

```terraform
resource "harbor_project" "filtered_glob" {
  name                       = "filtered-glob"
  registry_id                = harbor_registry.docker.registry_id
  proxy_cache_filter_kind    = "doublestar"
  proxy_cache_filter_pattern = "library/**"
}
```

`doublestar` is the default, so `proxy_cache_filter_kind` can be omitted in this example.

#### Allow two repositories with `doublestar`

Use brace alternatives to allow only `library/nginx` and `library/redis`:

```terraform
resource "harbor_project" "filtered_glob_allowlist" {
  name                       = "filtered-glob-allowlist"
  registry_id                = harbor_registry.docker.registry_id
  proxy_cache_filter_kind    = "doublestar"
  proxy_cache_filter_pattern = "library/{nginx,redis}"
}
```

The `{nginx,redis}` alternatives match either repository name. No wildcard is needed, and the filter does not restrict tags within those repositories.

#### Regular expression matching (`regex`)

Allow only the repositories `library/nginx` and `library/redis`. The anchors ensure the expression matches the entire repository name:

```terraform
resource "harbor_project" "filtered_regex" {
  name                       = "filtered-regex"
  registry_id                = harbor_registry.docker.registry_id
  proxy_cache_filter_kind    = "regex"
  proxy_cache_filter_pattern = "^library/(nginx|redis)$"
}
```

An empty pattern (`""`) means allow all repositories in Harbor. This describes an empty value stored in Harbor; omitting a field from an update request is not necessarily equivalent to clearing an existing filter.

## Schema

### Required

- `name` (String) The name of the project that will be created in harbor.

### Optional

- `adopt_existing` (Boolean) When `true`, a project that already exists with this name is taken over and updated with the configuration, instead of failing the creation. Meant for the `library` project that Harbor creates at installation. (Default: `false`)
- `cve_allowlist` (List of String) Project allowlist allows vulnerabilities in this list to be ignored in this project when pushing and pulling images. Should be in the format or `["CVE-123", "CVE-145"]` or `["CVE-123"]`
- `cve_allowlist_expires_at` (Number) The time for expiration of the project CVE allowlist, in the form of seconds since epoch. This is an optional attribute, if it's not set the CVE allowlist does not expire. Only used when `cve_allowlist` is set.
- `deployment_security` (String) Prevent deployment of images with vulnerability severity equal or higher than the specified value. Images must be scanned before this takes effect. Possible values: `"critical"`, `"high"`, `"medium"`, `"low"`, `"none"`. (Default: null)
- `enable_content_trust` (Boolean) Enables Content Trust for project. When enabled it queries the embedded docker notary server. (Default: `false`).
- `enable_content_trust_cosign` (Boolean) Enables Content Trust Cosign for project. When enabled it queries Cosign. (Default: `false`)
- `force_destroy` (Boolean) A boolean that indicates all repositories should be deleted from the project so that the project can be destroyed without error. These repositories are *not* recoverable.
- `public` (Boolean) The project will be public accessibility.(Default: `false`)
- `storage_quota` (Number) The storage quota of the project in GB's.
- `vulnerability_scanning` (Boolean) Images will be scanned for vulnerabilities when push to harbor. (Default: `true`)
- `vulnerability_scanner` (String) The name of the vulnerability scanner to use for this project, overriding the global default scanner. If not set, the project uses the global default scanner configured via `harbor_interrogation_services`.
- `auto_sbom_generation` (Boolean) Automatically generate SBOM for images pushed to this project. (Default: `false`) can only be used with Harbor version v2.11.0 and above

### Specific for Proxy Project
- `registry_id` (Number) To enable project as Proxy Cache.
- `proxy_speed_kb` (Number) Proxy max speed KB (Default: `-1`)
- `proxy_cache_local_on_not_found` (Boolean) When enabled, serve images from the local cache when they have been removed from the upstream registry. (Default: `false`) Requires Harbor `v2.15.1` or above.
- `proxy_cache_filter_pattern` (String, Optional) Repository filter pattern for a proxy-cache project. Only repositories matching the pattern will be proxied. An empty pattern means allow all repositories. Interpreted using `proxy_cache_filter_kind`. Only applicable to proxy-cache projects configured with `registry_id`. Requires Harbor `v2.16.0` or above. (Default: `""`)
- `proxy_cache_filter_kind` (String, Optional) Matching mode for `proxy_cache_filter_pattern`. Allowed values: `"doublestar"` (glob-style matching with `**` support) or `"regex"` (regular expression matching). Only applicable to proxy-cache projects configured with `registry_id`. Requires Harbor `v2.16.0` or above. (Default: `"doublestar"`)

Use `proxy_cache_filter_pattern` to configure the repository allowlist and `proxy_cache_filter_kind` to select how Harbor interprets the pattern. If you omit `proxy_cache_filter_kind`, the provider uses `"doublestar"`.

These settings are separate from `cve_allowlist`, which specifies vulnerability exceptions rather than image filters.

### Read-Only

- `id` (String) The ID of this resource.
- `project_id` (Number) The project id of this resource.

## Import
Import is supported using the following syntax with the `project` `id`:

```shell
terraform import harbor_project.main /projects/1
```
