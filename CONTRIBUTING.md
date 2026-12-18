# Contributing to terraform-provider-harbor

## Types of Contributions

### Report bugs
Create a github [issue](https://github.com/goharbor/terraform-provider-harbor/issues) and label the issue with bug 

### Fix bugs or create new resources
Look through the Github issues for [bugs](https://github.com/goharbor/terraform-provider-harbor/labels/bugs), [new resource](https://github.com/goharbor/terraform-provider-harbor/labels/enhancement) or [help wanted](https://github.com/goharbor/terraform-provider-harbor/labels/help%20wanted)

### Suggest a new resource or data type
Create a github [issue](https://github.com/goharbor/terraform-provider-harbor/issues) and label the issue with enhancement.

### Write Documentation
Create / update documentation to help people understand how to use the data / resource types.

### Write terraform acceptance Tests
Write terraform acceptance tests so resources can be tested against a test instance of harbor to automatically validate the creation, update and deletion of terraform resources. For more information refer to terraform acceptance tests [here](https://www.terraform.io/docs/extend/testing/acceptance-tests/index.html). 

### Pull requests
Create meaningful Pull Request titles and link issues as we use these to create release notes.

### Sign your commits (DCO)

As a Harbor project, this repository requires the [DCO (Developer Certificate of Origin)](https://developercertificate.org/).
Every commit must include a `Signed-off-by` line.
It certifies that you wrote the change or have the right to submit it.
Use your real name and the email of your Git identity. Git adds the line automatically with the `-s` option:

```sh
git commit -s -m 'This is my commit message'
```

To sign off commits already in your branch, use `git rebase --signoff <base>` and force-push the branch.
DCO sign-off (`-s`) is different from cryptographic commit signing (`-S`).
