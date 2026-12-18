---
page_title: "harbor_garbage_collection Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_garbage_collection (Resource)


## Example Usage

```terraform
resource "harbor_garbage_collection" "main" {
  schedule        = "Daily"
  delete_untagged = true
  delete_tag      = true
  workers         = 1
}
```

## Schema

### Required

- `schedule` (String) Sets the schedule how often the Garbage Collection will run.  Can be to `"hourly"`, `"daily"`, `"weekly"` or can be a custom cron string ie, `"0 5 4 * * *"` 

### Optional

- `delete_tag` (Boolean) Delete the manifests of removed artifacts through the registry API, so that their tags leave the storage backend. This is the "delete tags" option of the Harbor garbage collection page. Harbor stores `false` when it is not sent.
- `delete_untagged` (Boolean) Allow garbage collection on untagged artifacts.
- `workers` (Number) Number of workers to run the garbage collection, value must be greater than or equal to one. Harbor limits the number of concurrent workers internally, setting this value higher than what Harbor supports will result in an error.

### Read-Only

- `id` (String) The ID of this resource.
