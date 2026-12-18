---
page_title: "harbor_config_system Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_config_system (Resource)


## Example Usage

```terraform
resource "harbor_config_system" "main" {
  project_creation_restriction     = "adminonly"
  session_timeout                  = 60
  token_expiration                 = 30
  robot_token_expiration           = 30
  robot_name_prefix                = "harbor@"
  storage_per_project              = 100
  notification_enable              = true
  disabled_audit_log_event_types   = "create_artifact,delete_artifact"
}
```

## Schema

### Optional

- `project_creation_restriction` (String) Who can create projects within Harbor. Can be `"adminonly"` or `"everyone"`
- `read_only` (Boolean) Whether or not the system is in read only mode.
- `robot_name_prefix` (String) Robot account prefix.
- `robot_token_expiration` (Number) The amount of time in days a robot account will expire.
- `session_timeout` (Number) The session timeout for Harbor UI, in minutes. Defaults to 60.
- `token_expiration` (Number) The expiration time of a token created by the token service, in minutes. Defaults to 30.
- `scanner_skip_update_pulltime` (Boolean) Whether or not to skip update pull time for scanner.
- `storage_per_project` (Number) Default quota space per project in GIB. Default is -1 (unlimited).
- `audit_log_forward_endpoint` (String) The endpoint to forward audit logs to.
- `skip_audit_log_database` (Boolean) Whether or not to skip audit log database.
- `notification_enable` (Boolean) Whether or not webhook/notification functionality is enabled globally. When `false`, all project-level webhook policies are silently ignored. Defaults to `true`.
- `disabled_audit_log_event_types` (String) Comma-separated list of audit event types to disable. When set, these events will not be logged. Example: `"create_artifact,delete_artifact,pull_artifact"`
- `banner_message` (Block Set) (see [below for nested schema](#nestedblock--banner_message))

<a id="nestedblock--banner_message"></a>

### Nested Schema for `banner_message`

### Required
- `message` (String) The message to display in the banner.

### Optional
- `closable` (Boolean) Whether or not the banner message is closable.
- `type` (String) The type of banner message. Can be `"info"`, `"warning"`, `"success"` or `"danger"`.
- `from_date` (String) The date the banner message will start displaying. (Format: `MM/DD/YYYY`)
- `to_date` (String) The date the banner message will stop displaying. (Format: `MM/DD/YYYY`)

#### Notes
`scanner_skip_update_pulltime` can only be used with harbor version v2.8.0 and above

`robot_token_expiration` if the time is set to high you will get a 500 internal server error message when creating robot accounts

### Read-Only

- `id` (String) The ID of this resource.
