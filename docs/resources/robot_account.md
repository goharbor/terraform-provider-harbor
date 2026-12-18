---
page_title: "harbor_robot_account Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_robot_account (Resource)


## Example Usage

### System Level
Introduced in harbor 2.2.0, system level robot accounts can have basically [all available permissions](https://github.com/goharbor/harbor/blob/-/src/common/rbac/const.go) in harbor and are not dependent on a single project.

### Global

```terraform
resource "random_password" "password" {
  length  = 12
  special = false
}

resource "harbor_project" "main" {
    name = "main"
}

resource "harbor_robot_account" "system" {
  name        = "example-system"
  description = "system level robot account"
  level       = "system"
  secret      = resource.random_password.password.result
  permissions {
    access {
      action   = "create"
      resource = "label"
    }
    kind      = "system"
    namespace = "/"
  }
  permissions {
    access {
      action   = "push"
      resource = "repository"
    }
    kind      = "project"
    namespace = harbor_project.main.name
  }
  permissions {
    access {
      action   = "pull"
      resource = "repository"
    }
    kind      = "project"
    namespace = "*"
  }
}
```

The above example, creates a system level robot account with permissions to
- permission to create labels on system level
- pull repository across all projects
- push repository to project "my-project-name"

### Project

Other than system level robot accounts, project level robot accounts can interact on project level only.
The [available permissions](https://github.com/goharbor/harbor/blob/-/src/common/rbac/const.go) are mostly the same as for system level robots.

```terraform
resource "harbor_project" "main" {
    name = "main"
}

resource "harbor_robot_account" "project" {
  name        = "example-project"
  description = "project level robot account"
  level       = "project"
  permissions {
    access {
      action   = "pull"
      resource = "repository"
    }
    access {
      action   = "push"
      resource = "repository"
    }
    kind      = "project"
    namespace = harbor_project.main.name
  }
}
```

### Project with Write-only Secret

```terraform
resource "harbor_project" "main" {
    name = "main"
}

resource "harbor_robot_account" "project" {
  name              = "example-project"
  description       = "project level robot account"
  level             = "project"
  secret_wo         = "StrongSecret123!"
  secret_wo_version = 1
  permissions {
    access {
      action   = "pull"
      resource = "repository"
    }
    access {
      action   = "push"
      resource = "repository"
    }
    kind      = "project"
    namespace = harbor_project.main.name
  }
}
```

### Project with Write-only Secret from Ephemeral Random Secret

```terraform
ephemeral "random_password" "robot_secret" {
  length           = 16
  special          = true
  override_special = "!#$%&*()-_=+[]{}<>:?"
}

resource "harbor_project" "main" {
    name = "main"
}

resource "harbor_robot_account" "project" {
  name              = "example-project"
  description       = "project level robot account"
  level             = "project"
  secret_wo         = tostring(ephemeral.random_password.robot_secret.result)
  secret_wo_version = 1
  permissions {
    access {
      action   = "pull"
      resource = "repository"
    }
    access {
      action   = "push"
      resource = "repository"
    }
    kind      = "project"
    namespace = harbor_project.main.name
  }
}
```

The above example creates a project level robot account with permissions to
- pull repository on project "main"
- push repository on project "main"

### Reading the Generated Secret

If `secret` is not set, Harbor generates one and the provider stores it in the `secret` attribute. Because the attribute is sensitive, an output that exposes it has to be marked `sensitive = true`, and Terraform / OpenTofu prints `<sensitive>` instead of the value.

```terraform
output "robot_account_secret" {
  value     = harbor_robot_account.project.secret
  sensitive = true
}
```

To read the value, ask for the output explicitly:

```shell
terraform output -raw robot_account_secret
```

Sensitive values are still stored in plain text in the state, so protect the state accordingly. To keep the secret out of the state altogether, use `secret_wo` as shown above.

## Schema

### Required

- `level` (String) Level of the robot account, currently either `system` or `project`.
- `name` (String) The name of the robot account. Note that this is not the full robot account name : Harbor prefixes it with `robot$` (by default) and for project-level robots with the project name. See `full_name` for the complete name.
- `permissions` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--permissions))

### Optional

- `description` (String) The description of the robot account will be displayed in harbor.
- `disable` (Boolean) Disables the robot account when set to `true`.
- `duration` (Number) By default, the robot account will not expire. Set it to the amount of days until the account should expire.
- `secret` (String, Sensitive) The secret of the robot account used for authentication. Defaults to random generated string from Harbor.
- `secret_wo` (String, Write-only) Write-only alternative for `secret`. Must be used together with `secret_wo_version`.
- `secret_wo_version` (Number) Rotation trigger for write-only secret updates. Must be used together with `secret_wo`.

### Read-Only

- `full_name` (String) The full name of the robot account, this includes the appropriate prefix
- `id` (String) The ID of this resource.
- `robot_id` (String)

<a id="nestedblock--permissions"></a>

### Nested Schema for `permissions`

Required:

- `access` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--permissions--access))
- `kind` (String) Either `system` or `project`.
- `namespace` (String) namespace is the name of your project. For kind `system` permissions, always use `/` as namespace. Use `*` to match all projects. 

<a id="nestedblock--permissions--access"></a>

### Nested Schema for `permissions.access`

Required:

- `action` (String) Eg. `push`, `pull`, `read`, etc. Check [available actions](https://github.com/goharbor/harbor/blob/-/src/common/rbac/const.go).
- `resource` (String) Eg. `repository`, `labels`, etc. Check [available resources](https://github.com/goharbor/harbor/blob/-/src/common/rbac/const.go).

Optional:

- `effect` (String) Either `allow` or `deny`. Defaults to `allow`.

## Import
Import is supported using the following syntax with the `robot_account` `id`:

```shell
terraform import harbor_robot_account.system /robots/123
```
