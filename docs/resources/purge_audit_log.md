---
page_title: "harbor_purge_audit_log Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_purge_audit_log (Resource)


## Example Usage

```terraform
resource "harbor_purge_audit_log" "main" {
  schedule              = "Daily"
  audit_retention_hour  = 24
  include_operations    = "create,pull"
}
```

## Schema

### Required

- `audit_retention_hour` (Number) To configure how long audit logs should be kept. For example, if you set this to 24 Harbor will only purge audit logs that are 24 or more hours old.
- `include_operations` (String) Valid values are `create`, `delete`, `pull`, those values can be comma separated. When Create, Delete, or Pull is set, Harbor will include audit logs for those operations in the purge. (Harbor < 2.13, deprecated in favor of `include_event_types`)
- `include_event_types` (String) Valid values are `create`, `push`, `pull`, `delete`, `create_artifact`, `delete_artifact`, `pull_artifact`, `other`, those values can be comma separated. Harbor will include audit logs for those events in the purge (minimal version Harbor 2.13).
- `schedule` (String) Sets the schedule how often the Garbage Collection will run.  Can be to `"Hourly"`, `"Daily"`, `"Weekly"` or can be a custom cron string ie, `"5 4 * * *"` 

### Read-Only

- `id` (String) The ID of this resource.
