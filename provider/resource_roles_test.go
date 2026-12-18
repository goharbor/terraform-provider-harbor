package provider

import (
	"fmt"
	"testing"
	"time"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const resourceHarborRoleMain = "harbor_role.main"

func TestAccRoleBasic(t *testing.T) {
	name := fmt.Sprintf("terraform-acc-role-%d", time.Now().UnixNano())
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			harborVersion := getTestHarborVersion()
			if compareVersion(harborVersion, "2.16.0") < 0 {
				t.Skipf("custom roles require Harbor >= 2.16.0; HARBOR_APP_VERSION=%s", harborVersion)
			}
		},
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckRoleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRoleConfig(name, "initial", "pull"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(resourceHarborRoleMain),
					resource.TestCheckResourceAttr(resourceHarborRoleMain, "name", name),
					resource.TestCheckResourceAttr(resourceHarborRoleMain, "description", "initial"),
					resource.TestCheckResourceAttr(resourceHarborRoleMain, "permissions.0.kind", "project-role"),
					resource.TestCheckResourceAttr(resourceHarborRoleMain, "permissions.0.access.0.action", "pull"),
				),
			},
			{
				Config: testAccRoleConfig(name, "updated", "list"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceExists(resourceHarborRoleMain),
					resource.TestCheckResourceAttr(resourceHarborRoleMain, "description", "updated"),
					resource.TestCheckResourceAttr(resourceHarborRoleMain, "permissions.0.access.0.action", "list"),
				),
			},
			{
				ResourceName:      resourceHarborRoleMain,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckRoleDestroy(s *terraform.State) error {
	apiClient := testAccProvider.Meta().(*client.Client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "harbor_role" {
			continue
		}
		if _, _, _, err := apiClient.SendRequest("GET", rs.Primary.ID, nil, 404); err != nil {
			return fmt.Errorf("role %s was not deleted: %w", rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccRoleConfig(name, description, action string) string {
	return fmt.Sprintf(`
resource "harbor_role" "main" {
  name        = %q
  description = %q
  permissions {
    kind      = "project-role"
    namespace = "*"
    access {
      resource = "repository"
      action   = %q
      effect   = "allow"
    }
  }
}
`, name, description, action)
}
