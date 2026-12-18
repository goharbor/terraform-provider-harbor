---
page_title: "harbor_immutable_tag_rule Resource - terraform-provider-harbor"
subcategory: ""
description: |-
  
---

# harbor_immutable_tag_rule (Resource)


## Example Usage

```terraform
resource "harbor_project" "main" {
  name = "acctest"
}

resource "harbor_immutable_tag_rule" "main" {
  disabled = true
  project_id = harbor_project.main.id
  repo_matching = "**"
  tag_matching = "v2.*"
  tag_excluding = "latest"
}
```

## Schema

### Required

- `project_id` (String) The project id of which you would like to apply this policy.

### Optional

- `disabled` (Boolean) Specify if the rule is disable or not. Defaults to `false`
- `repo_excluding` (String) For the repositories excluding.
- `repo_matching` (String) For the repositories matching.
- `tag_excluding` (String) For the tag excluding.
- `tag_matching` (String) For the tag matching.

### Read-Only

- `id` (String) The ID of this resource.

## Import
Import is supported using the following syntax with the `project` and `immutabletagrules` `id`'s:

```shell
terraform import harbor_immutable_tag_rule.main /projects/4/immutabletagrules/25
```
